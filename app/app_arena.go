package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/wailsapp/wails/v3/pkg/application"

	"palabrario/pkg/models"
)

// =============================================================================
// MÓDULO 7: Arena Multijugador y WebSockets (CU14–CU16)
// =============================================================================

// PrepareMatch prepares a competitive arena match.
func (a *App) PrepareMatch(req models.CreateMatchRequest) (*models.MatchPackage, error) {
	var pkg models.MatchPackage
	if err := a.doRequest(a.context(), http.MethodPost, a.coreURL+"/api/v1/arena/matches/prepare", req, &pkg); err != nil {
		return nil, err
	}
	return &pkg, nil
}

// JoinArenaMatch validates and initializes participation in a room by PIN code.
func (a *App) JoinArenaMatch(roomCode string) (*models.MatchPackage, error) {
	roomCode = strings.TrimSpace(roomCode)
	if roomCode == "" {
		return nil, errors.New("Room code is required.")
	}
	return &models.MatchPackage{RoomCode: roomCode}, nil
}

// FindMatchRoom queries a waiting match by its room PIN code.
// Returns (nil, nil) if not found so TypeScript receives `null`.
func (a *App) FindMatchRoom(roomCode string) (*models.PublicMatchItem, error) {
	roomCode = strings.TrimSpace(strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(roomCode), "#")))
	if roomCode == "" {
		return nil, nil
	}

	targetURL := a.coreURL + "/api/v1/arena/matches/code/" + url.PathEscape(roomCode)
	var item models.PublicMatchItem
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &item); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// ListMatchHistory lists the authenticated user's match history.
func (a *App) ListMatchHistory(limit int) ([]models.MatchSummary, error) {
	targetURL := a.coreURL + "/api/v1/arena/matches/history"
	if limit > 0 {
		targetURL += "?limit=" + strconv.Itoa(limit)
	}
	var list []models.MatchSummary
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.MatchSummary{}
	}
	return list, nil
}

// ListPublicWaitingMatches lists public waiting arena matches.
func (a *App) ListPublicWaitingMatches(limit int) ([]models.PublicMatchItem, error) {
	targetURL := a.coreURL + "/api/v1/arena/matches/public"
	if limit > 0 {
		targetURL += "?limit=" + strconv.Itoa(limit)
	}
	var list []models.PublicMatchItem
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.PublicMatchItem{}
	}
	return list, nil
}

// GetMatchReplay retrieves the 3NF round-by-round replay for a match.
func (a *App) GetMatchReplay(matchId string) (*models.MatchReplayDetail, error) {
	var rep models.MatchReplayDetail
	targetURL := a.coreURL + "/api/v1/arena/matches/" + url.PathEscape(matchId)
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &rep); err != nil {
		return nil, err
	}
	return &rep, nil
}

// ConnectArenaRoom establishes a WebSocket connection to realtime-service (:8001) using the Authorization Bearer header.
func (a *App) ConnectArenaRoom(roomCode string) error {
	roomCode = strings.TrimSpace(roomCode)
	if roomCode == "" {
		return errors.New("Room code is required.")
	}

	token := a.getAccessToken()
	if token == "" && a.getRefreshToken() != "" {
		if _, _, err := a.refreshSessionIfStale(a.context(), ""); err != nil {
			return err
		}
		token = a.getAccessToken()
	}
	if token == "" {
		return errors.New("An active session is required to enter the Arena.")
	}

	wsBase := a.realtimeURL
	if strings.HasPrefix(wsBase, "http://") {
		wsBase = "ws://" + strings.TrimPrefix(wsBase, "http://")
	} else if strings.HasPrefix(wsBase, "https://") {
		wsBase = "wss://" + strings.TrimPrefix(wsBase, "https://")
	}

	wsURL := fmt.Sprintf("%s/ws/arena/%s", wsBase, url.PathEscape(roomCode))

	a.wsMu.Lock()
	defer a.wsMu.Unlock()

	if a.wsConn != nil {
		if a.wsStop != nil {
			close(a.wsStop)
			a.wsStop = nil
		}
		_ = a.wsConn.Close()
		a.wsConn = nil
	}

	headers := http.Header{"Authorization": {"Bearer " + token}}
	conn, resp, err := websocket.DefaultDialer.DialContext(a.context(), wsURL, headers)
	if err != nil && resp != nil && resp.StatusCode == http.StatusUnauthorized && a.getRefreshToken() != "" {
		if resp.Body != nil {
			_ = resp.Body.Close()
		}
		if _, _, refreshErr := a.refreshSessionIfStale(a.context(), token); refreshErr == nil {
			newToken := a.getAccessToken()
			if newToken != "" {
				headers = http.Header{"Authorization": {"Bearer " + newToken}}
				conn, resp, err = websocket.DefaultDialer.DialContext(a.context(), wsURL, headers)
			}
		} else {
			return refreshErr
		}
	}
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		if resp != nil {
			switch resp.StatusCode {
			case http.StatusUnauthorized:
				a.clearSession()
				a.emitAuthExpired("UNAUTHORIZED", "Your session has expired. Please sign in again.")
			case http.StatusNotFound:
				return errors.New("Room not found or no longer available.")
			case http.StatusForbidden:
				return errors.New("Origin or access rejected for this arena room.")
			}
		}
		return fmt.Errorf("failed to connect to the arena room: %w", err)
	}

	a.wsConn = conn
	a.wsStop = make(chan struct{})

	go func(ws *websocket.Conn, stop <-chan struct{}) {
		defer func() {
			_ = ws.Close()
		}()

		for {
			var evt models.WSEvent
			err := ws.ReadJSON(&evt)
			if err != nil {
				select {
				case <-stop:
					return
				default:
					if app := application.Get(); app != nil && app.Event != nil {
						app.Event.Emit("arena:ws_closed", map[string]string{"error": err.Error()})
					}
					return
				}
			}

			if app := application.Get(); app != nil && app.Event != nil {
				app.Event.Emit("arena:ws_message", evt)
			}
		}
	}(conn, a.wsStop)

	return nil
}

// StartArenaMatch emits the event to start the match (Host).
func (a *App) StartArenaMatch() error {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()

	if a.wsConn == nil {
		return errors.New("No active connection to the arena room.")
	}

	evt := models.WSEvent{
		Type: "START_MATCH",
	}
	return a.wsConn.WriteJSON(evt)
}

// SubmitArenaAnswer submits the player's answer for the current round.
func (a *App) SubmitArenaAnswer(roundNumber int, selectedOption string) error {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()

	if a.wsConn == nil {
		return errors.New("No active connection to the arena room.")
	}

	evt := models.WSEvent{
		Type: "SUBMIT_ANSWER",
		Payload: models.SubmitAnswerPayload{
			RoundNumber:    roundNumber,
			SelectedOption: selectedOption,
		},
	}
	return a.wsConn.WriteJSON(evt)
}

// LeaveArenaRoom closes the active WebSocket connection to the room.
func (a *App) LeaveArenaRoom() error {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()

	if a.wsStop != nil {
		close(a.wsStop)
		a.wsStop = nil
	}
	if a.wsConn != nil {
		_ = a.wsConn.Close()
		a.wsConn = nil
	}
	return nil
}
