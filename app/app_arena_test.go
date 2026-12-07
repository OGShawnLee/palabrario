package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"palabrario/pkg/models"
)

func TestConnectArenaRoom_404And403ErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		wantErr    string
	}{
		{
			name:       "404 room unavailable",
			statusCode: http.StatusNotFound,
			wantErr:    "Room not found or no longer available.",
		},
		{
			name:       "403 forbidden origin or access",
			statusCode: http.StatusForbidden,
			wantErr:    "Origin or access rejected for this arena room.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				writeJSON(t, w, tc.statusCode, map[string]string{"error": "rejected"})
			}))
			defer srv.Close()

			app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
			app.setTokens("access-arena", "refresh-arena")

			err := app.ConnectArenaRoom("MX8921")
			if err == nil {
				t.Fatalf("expected error for status %d, got nil", tc.statusCode)
			}
			if err.Error() != tc.wantErr {
				t.Fatalf("expected %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

func TestConnectArenaRoom_401RefreshAndRetrySuccess(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
	var wsAttempts atomic.Int32
	var refreshCalls atomic.Int32

	coreSrv := newArenaRefreshServer(t, &refreshCalls)
	defer coreSrv.Close()

	rtSrv := newArenaRetryWSServer(t, &wsAttempts)
	defer rtSrv.Close()

	app := newAppWithConfig(coreSrv.URL, rtSrv.URL, coreSrv.URL, sessionFile)
	app.setTokens("access-stale", "refresh-stale")

	if err := app.ConnectArenaRoom("MX8921"); err != nil {
		t.Fatalf("ConnectArenaRoom failed after refresh: %v", err)
	}
	defer func() { _ = app.LeaveArenaRoom() }()

	if refreshCalls.Load() != 1 {
		t.Fatalf("expected 1 refresh call, got %d", refreshCalls.Load())
	}
	if wsAttempts.Load() != 2 {
		t.Fatalf("expected 2 ws dial attempts, got %d", wsAttempts.Load())
	}
	if got := app.getAccessToken(); got != "access-fresh" {
		t.Fatalf("expected updated access token, got %q", got)
	}
}

func newArenaRefreshServer(t *testing.T, refreshCalls *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/refresh" {
			refreshCalls.Add(1)
			writeJSON(t, w, http.StatusOK, models.AuthResponse{
				Token:        "access-fresh",
				RefreshToken: "refresh-fresh",
				User:         testUserProfile(models.RoleLearner, "MX"),
			})
			return
		}
		t.Fatalf("unexpected core request: %s %s", r.Method, r.URL.Path)
	}))
}

func newArenaRetryWSServer(t *testing.T, wsAttempts *atomic.Int32) *httptest.Server {
	t.Helper()
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/arena/MX8921" {
			t.Fatalf("unexpected ws path: %s", r.URL.Path)
		}
		if wsAttempts.Add(1) == 1 {
			if got := r.Header.Get("Authorization"); got != "Bearer access-stale" {
				t.Fatalf("expected stale token on first attempt, got %q", got)
			}
			writeJSON(t, w, http.StatusUnauthorized, map[string]string{"code": "INVALID_TOKEN", "error": "expired"})
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer access-fresh" {
			t.Fatalf("expected refreshed token on retry, got %q", got)
		}
		serveWSDrainLoop(t, upgrader, w, r)
	}))
}

func serveWSDrainLoop(t *testing.T, upgrader websocket.Upgrader, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		t.Fatalf("upgrade failed: %v", err)
	}
	defer conn.Close()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func TestConnectArenaRoom_401EvictsSessionWhenRefreshSucceedsButRoomStillRejects(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")

	coreSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/refresh" {
			writeJSON(t, w, http.StatusOK, models.AuthResponse{
				Token:        "access-still-rejected",
				RefreshToken: "refresh-2",
				User:         testUserProfile(models.RoleLearner, "MX"),
			})
			return
		}
		t.Fatalf("unexpected core request: %s %s", r.Method, r.URL.Path)
	}))
	defer coreSrv.Close()

	rtSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}))
	defer rtSrv.Close()

	app := newAppWithConfig(coreSrv.URL, rtSrv.URL, coreSrv.URL, sessionFile)
	app.setTokens("access-1", "refresh-1")

	err := app.ConnectArenaRoom("MX8921")
	if err == nil {
		t.Fatalf("expected error when WS still returns 401 after refresh")
	}
	if app.getAccessToken() != "" || app.getRefreshToken() != "" {
		t.Fatalf("expected session tokens cleared on unrecoverable 401")
	}
}

func TestFindMatchRoom_ListMatchHistory_And_GetMatchReplay(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
	now := time.Date(2026, 3, 12, 18, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/arena/matches/code/MISSING":
			writeJSON(t, w, http.StatusNotFound, map[string]string{"error": "not found"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/arena/matches/code/MX8921":
			writeJSON(t, w, http.StatusOK, models.PublicMatchItem{
				IDMatch:          "match-1",
				RoomCode:         "MX8921",
				IDDeck:           3,
				DeckTitle:        "Modismos Chilenos Cotidianos",
				HostUserName:     "palabrario",
				TotalRounds:      8,
				RoundTimeSec:     15,
				CreatedAt:        now,
				ParticipantCount: 3,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/arena/matches/history":
			writeJSON(t, w, http.StatusOK, []models.MatchSummary{
				{
					IDMatch:      "hist-1",
					RoomCode:     "MX8921",
					IDDeck:       3,
					DeckTitle:    "Modismos Chilenos Cotidianos",
					Status:       models.MatchStatusFinished,
					TotalRounds:  8,
					RoundTimeSec: 15,
					FinishedAt:   now.Format(time.RFC3339),
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/arena/matches/hist-1":
			writeJSON(t, w, http.StatusOK, models.MatchReplayDetail{
				MatchSummary: models.MatchSummary{
					IDMatch:      "hist-1",
					RoomCode:     "MX8921",
					IDDeck:       3,
					DeckTitle:    "Modismos Chilenos Cotidianos",
					Status:       models.MatchStatusFinished,
					TotalRounds:  1,
					RoundTimeSec: 15,
					FinishedAt:   now.Format(time.RFC3339),
				},
				Rounds: []models.MatchRoundReplay{
					{
						RoundNumber:   1,
						IDSense:       201,
						Lemma:         "Guagua",
						Modality:      "WORD_TO_DEFINITION",
						Prompt:        "¿Cuál es la definición correcta de «Guagua» (Cuba)?",
						Options:       []string{"Autobús de transporte público", "B", "C", "D"},
						CorrectOption: "Autobús de transporte público",
						Explanation:   "En Cuba, «Guagua» (sustantivo femenino) significa: Ómnibus.",
					},
				},
			})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
	app.setTokens("access-arena", "refresh-arena")

	missing, err := app.FindMatchRoom("#missing")
	if err != nil {
		t.Fatalf("FindMatchRoom(MISSING) returned unexpected error: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil for 404 FindMatchRoom, got %+v", missing)
	}

	found, err := app.FindMatchRoom("#mx8921")
	if err != nil {
		t.Fatalf("FindMatchRoom(MX8921) failed: %v", err)
	}
	if found == nil || found.RoomCode != "MX8921" {
		t.Fatalf("unexpected FindMatchRoom result: %+v", found)
	}

	history, err := app.ListMatchHistory(20)
	if err != nil {
		t.Fatalf("ListMatchHistory failed: %v", err)
	}
	if len(history) != 1 || history[0].IDMatch != "hist-1" {
		t.Fatalf("unexpected ListMatchHistory result: %+v", history)
	}

	replay, err := app.GetMatchReplay("hist-1")
	if err != nil {
		t.Fatalf("GetMatchReplay failed: %v", err)
	}
	if replay == nil || len(replay.Rounds) != 1 || replay.Rounds[0].Lemma != "Guagua" {
		t.Fatalf("unexpected GetMatchReplay result: %+v", replay)
	}

	var apiErr *APIError
	_, _ = app.FindMatchRoom("")
	if errors.Is(err, apiErr) {
		t.Fatalf("unexpected apiErr match")
	}
}
