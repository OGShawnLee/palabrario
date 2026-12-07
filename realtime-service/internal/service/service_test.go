package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"

	"palabrario/pkg/auth"
	"palabrario/pkg/models"
	"palabrario/pkg/response"
)

func generateTestUserToken(ts *auth.TokenService, userID, userName, dialect string) string {
	user := &models.UserProfile{
		IDUser:        userID,
		UserName:      userName,
		Email:         userName + "@test.com",
		AnchorDialect: dialect,
		Role:          models.RoleLearner,
	}
	tok, _ := ts.GenerateToken(user)
	return tok
}

type wsReadResult struct {
	event models.WSEvent
	err   error
}

// wsReader owns a single dedicated reader goroutine per WebSocket connection so
// read timeouts never put gorilla/websocket into a permanently failed state.
type wsReader struct {
	conn *websocket.Conn
	ch   chan wsReadResult
}

func newWSReader(ws *websocket.Conn) *wsReader {
	r := &wsReader{
		conn: ws,
		ch:   make(chan wsReadResult, 64),
	}
	go func() {
		defer close(r.ch)
		for {
			var ev models.WSEvent
			err := ws.ReadJSON(&ev)
			r.ch <- wsReadResult{event: ev, err: err}
			if err != nil {
				return
			}
		}
	}()
	return r
}

func readNextEvent(t *testing.T, r *wsReader, timeout time.Duration) models.WSEvent {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case res, ok := <-r.ch:
		if !ok {
			t.Fatal("websocket reader channel closed unexpectedly")
		}
		if res.err != nil {
			t.Fatalf("error reading websocket event: %v", res.err)
		}
		return res.event
	case <-timer.C:
		t.Fatalf("timed out after %v waiting for next websocket event", timeout)
		return models.WSEvent{}
	}
}

func waitForEventType(t *testing.T, r *wsReader, targetType string, timeout time.Duration) models.WSEvent {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case res, ok := <-r.ch:
			if !ok {
				t.Fatalf("websocket reader closed while waiting for event %s", targetType)
			}
			if res.err != nil {
				t.Fatalf("websocket read error while waiting for event %s: %v", targetType, res.err)
			}
			if res.event.Type == targetType {
				return res.event
			}
		case <-timer.C:
			t.Fatalf("timed out after %v waiting for event type: %s", timeout, targetType)
			return models.WSEvent{}
		}
	}
}

func waitForRoomStateCondition(t *testing.T, r *wsReader, predicate func(state models.ArenaRoomState) bool, timeout time.Duration) models.ArenaRoomState {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case res, ok := <-r.ch:
			if !ok {
				t.Fatal("websocket reader closed while waiting for ROOM_STATE condition")
			}
			if res.err != nil {
				t.Fatalf("websocket read error while waiting for ROOM_STATE condition: %v", res.err)
			}
			if res.event.Type == "ROOM_STATE" {
				stateBytes, _ := json.Marshal(res.event.Payload)
				var state models.ArenaRoomState
				if err := json.Unmarshal(stateBytes, &state); err == nil {
					if predicate(state) {
						return state
					}
				}
			}
		case <-timer.C:
			t.Fatalf("timed out after %v waiting for ROOM_STATE condition", timeout)
			return models.ArenaRoomState{}
		}
	}
}

func eventually(t *testing.T, timeout, interval time.Duration, condition func() bool, failureMsg string) {
	t.Helper()
	if condition() {
		return
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if condition() {
				return
			}
		case <-deadline.C:
			t.Fatal(failureMsg)
			return
		}
	}
}

func newTestWSHandler(tokenService *auth.TokenService, hub *ArenaHub) http.Handler {
	r := chi.NewRouter()
	r.Get("/ws/arena/{roomCode}", func(w http.ResponseWriter, req *http.Request) {
		tokenStr, present, err := auth.ExtractBearerToken(req)
		if present {
			if err != nil {
				response.ErrorWithCode(w, http.StatusUnauthorized, "INVALID_TOKEN_FORMAT", "Invalid authorization header format")
				return
			}
		} else {
			tokenStr = strings.TrimSpace(req.URL.Query().Get("token"))
		}
		claims, err := tokenService.VerifyToken(tokenStr)
		if err != nil {
			response.ErrorWithCode(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired token")
			return
		}
		hub.HandleWS(w, req, chi.URLParam(req, "roomCode"), claims)
	})
	return r
}

// 1. TestCalculateRoundPoints_RN10
func TestCalculateRoundPoints_RN10(t *testing.T) {
	roundTime := 15 // 15000 ms

	// 0 ms => 1000 pts
	if pts := CalculateRoundPoints(true, 0, roundTime); pts != 1000 {
		t.Errorf("expected 1000 pts at 0ms, got %d", pts)
	}

	// negative ms => clamped to 0ms => 1000 pts
	if pts := CalculateRoundPoints(true, -100, roundTime); pts != 1000 {
		t.Errorf("expected 1000 pts with negative ms, got %d", pts)
	}

	// half time (7500 ms) => 750 pts
	if pts := CalculateRoundPoints(true, 7500, roundTime); pts != 750 {
		t.Errorf("expected 750 pts at half time, got %d", pts)
	}

	// exact deadline (15000 ms) => 500 pts
	if pts := CalculateRoundPoints(true, 15000, roundTime); pts != 500 {
		t.Errorf("expected 500 pts at time limit, got %d", pts)
	}

	// past limit (15001 ms) => 0 pts (timeout)
	if pts := CalculateRoundPoints(true, 15001, roundTime); pts != 0 {
		t.Errorf("expected 0 pts on timeout, got %d", pts)
	}

	// wrong answer => 0 pts
	if pts := CalculateRoundPoints(false, 500, roundTime); pts != 0 {
		t.Errorf("expected 0 pts for wrong answer, got %d", pts)
	}

	// invalid roundTimeSec <= 0 => 0 pts
	if pts := CalculateRoundPoints(true, 500, 0); pts != 0 {
		t.Errorf("expected 0 pts when roundTimeSec <= 0, got %d", pts)
	}
}

// 2. TestActiveRoom_Max8Participants
func TestActiveRoom_Max8Participants(t *testing.T) {
	jwtSecret := "test-jwt-secret-key-palabrario-minimum-32-chars"
	tokenService := auth.NewTokenService(jwtSecret, 1*time.Hour)

	mockMatchPkg := &models.MatchPackage{
		IDMatch:      "match-max-8",
		RoomCode:     "MX8888",
		HostUserID:   "user-1",
		IDDeck:       1,
		DeckTitle:    "Baraja Prueba 8",
		TotalRounds:  2,
		RoundTimeSec: 10,
		Questions: []models.InternalArenaQuestion{
			{
				RoundNumber:   1,
				IDSense:       101,
				Prompt:        "Pregunta 1",
				Options:       []string{"A", "B", "C", "D"},
				CorrectOption: "A",
				TimeLimitSecs: 10,
			},
		},
	}

	mockCore := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/package") {
			token, _, err := auth.ExtractBearerToken(r)
			if err != nil {
				http.Error(w, "Unauthorized S2S", http.StatusUnauthorized)
				return
			}
			if _, err := tokenService.VerifyInternalToken(token); err != nil {
				http.Error(w, "Unauthorized S2S", http.StatusUnauthorized)
				return
			}
			response.JSON(w, http.StatusOK, mockMatchPkg)
			return
		}
		http.NotFound(w, r)
	}))
	defer mockCore.Close()

	coreClient := NewCoreClient(mockCore.URL, mockCore.Client(), tokenService)
	hub := NewArenaHub(coreClient, tokenService)

	server := httptest.NewServer(newTestWSHandler(tokenService, hub))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/arena/MX8888"

	conns := make([]*websocket.Conn, 8)
	for i := 1; i <= 8; i++ {
		userID := "user-" + string(rune('0'+i))
		token := generateTestUserToken(tokenService, userID, "Player"+string(rune('0'+i)), "MX")
		ws, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": {"Bearer " + token}})
		if err != nil {
			t.Fatalf("error connecting player %d: %v", i, err)
		}
		conns[i-1] = ws
		r := newWSReader(ws)
		_ = readNextEvent(t, r, 2*time.Second) // initial ROOM_STATE
	}

	defer func() {
		for _, ws := range conns {
			if ws != nil {
				_ = ws.Close()
			}
		}
	}()

	// Attempt to connect the 9th player
	token9 := generateTestUserToken(tokenService, "user-9", "Player9", "MX")
	ws9, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": {"Bearer " + token9}})
	if err == nil {
		defer ws9.Close()
		r9 := newWSReader(ws9)
		ev := readNextEvent(t, r9, 2*time.Second)
		if ev.Type != "ERROR" {
			t.Fatalf("expected ERROR event for 9th player, got: %s", ev.Type)
		}
		payloadBytes, _ := json.Marshal(ev.Payload)
		if !strings.Contains(string(payloadBytes), "La sala está llena (máximo 8 jugadores)") {
			t.Fatalf("unexpected error payload: %s", string(payloadBytes))
		}
	}
}

// 3. TestActiveRoom_ReconnectWithinWindow_And_HostSuccession
func TestActiveRoom_ReconnectWithinWindow_And_HostSuccession(t *testing.T) {
	tokenService := auth.NewTokenService("test-jwt-secret-key-palabrario-minimum-32-chars", 1*time.Hour)
	mockMatchPkg := &models.MatchPackage{
		IDMatch:      "match-succession",
		RoomCode:     "MX7777",
		HostUserID:   "user-host",
		IDDeck:       1,
		DeckTitle:    "Baraja Sucesión",
		TotalRounds:  2,
		RoundTimeSec: 10,
		Questions: []models.InternalArenaQuestion{
			{
				RoundNumber:   1,
				IDSense:       101,
				Prompt:        "Pregunta 1",
				Options:       []string{"A", "B", "C", "D"},
				CorrectOption: "A",
				TimeLimitSecs: 10,
			},
		},
	}

	mockCore := newPackageOnlyCoreServer(mockMatchPkg)
	defer mockCore.Close()

	hub := NewArenaHub(NewCoreClient(mockCore.URL, mockCore.Client(), tokenService), tokenService)
	hub.ReconnectWindow = 250 * time.Millisecond
	hub.CountdownDuration = 20 * time.Millisecond

	server := httptest.NewServer(newTestWSHandler(tokenService, hub))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/arena/MX7777"
	wsHost, rHost := dialTestWSPlayer(t, wsURL, generateTestUserToken(tokenService, "user-host", "HostUser", "MX"))
	defer wsHost.Close()

	wsP2, _ := dialTestWSPlayer(t, wsURL, generateTestUserToken(tokenService, "user-p2", "Player2", "ES"))

	// Part A: Player 2 disconnects and reconnects within ReconnectWindow.
	_ = wsP2.Close()
	waitForParticipantPredicate(t, rHost, "user-p2", func(p models.ArenaParticipant) bool { return !p.IsReady })

	wsP2Reconnected, rP2Reconnected := dialTestWSPlayerWithoutInitialRead(t, wsURL, generateTestUserToken(tokenService, "user-p2", "Player2", "ES"))
	defer wsP2Reconnected.Close()

	reconnectState := waitForParticipantPredicate(t, rP2Reconnected, "user-p2", func(p models.ArenaParticipant) bool { return p.IsReady })
	if len(reconnectState.Participants) < 2 {
		t.Fatalf("expected at least 2 participants after reconnection, got %d", len(reconnectState.Participants))
	}

	// Part B: Host disconnects and ReconnectWindow expires -> Player 2 promoted to Host.
	_ = wsHost.Close()
	successionState := waitForParticipantPredicate(t, rP2Reconnected, "user-p2", func(p models.ArenaParticipant) bool { return p.IsHost })
	if hasParticipant(successionState, "user-host") {
		t.Fatalf("disconnected host should not remain in participants after ReconnectWindow expired")
	}

	if err := wsP2Reconnected.WriteJSON(models.WSEvent{Type: "START_MATCH"}); err != nil {
		t.Fatalf("error sending START_MATCH as new host: %v", err)
	}
	if evCountdown := waitForEventType(t, rP2Reconnected, "COUNTDOWN", 2*time.Second); evCountdown.Type != "COUNTDOWN" {
		t.Fatalf("expected COUNTDOWN event after START_MATCH, got: %s", evCountdown.Type)
	}
}

func newPackageOnlyCoreServer(pkg *models.MatchPackage) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/package") {
			response.JSON(w, http.StatusOK, pkg)
			return
		}
		http.NotFound(w, r)
	}))
}

func dialTestWSPlayer(t *testing.T, wsURL, token string) (*websocket.Conn, *wsReader) {
	t.Helper()
	ws, r := dialTestWSPlayerWithoutInitialRead(t, wsURL, token)
	_ = readNextEvent(t, r, 2*time.Second)
	return ws, r
}

func dialTestWSPlayerWithoutInitialRead(t *testing.T, wsURL, token string) (*websocket.Conn, *wsReader) {
	t.Helper()
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": {"Bearer " + token}})
	if err != nil {
		t.Fatalf("error connecting ws player: %v", err)
	}
	return ws, newWSReader(ws)
}

func waitForParticipantPredicate(
	t *testing.T,
	reader *wsReader,
	userID string,
	pred func(models.ArenaParticipant) bool,
) models.ArenaRoomState {
	t.Helper()
	return waitForRoomStateCondition(t, reader, func(state models.ArenaRoomState) bool {
		for _, p := range state.Participants {
			if p.IDUser == userID && pred(p) {
				return true
			}
		}
		return false
	}, 2*time.Second)
}

func hasParticipant(state models.ArenaRoomState, userID string) bool {
	for _, p := range state.Participants {
		if p.IDUser == userID {
			return true
		}
	}
	return false
}

// 4. TestActiveRoom_FullMatchFlow_And_BatchFlushS2S
func TestActiveRoom_FullMatchFlow_And_BatchFlushS2S(t *testing.T) {
	tokenService := auth.NewTokenService("test-jwt-secret-key-palabrario-minimum-32-chars", 1*time.Hour)
	mockMatchPkg := sampleFullFlowMatchPackage()

	var mu sync.Mutex
	var capturedConsolidateReq *models.ConsolidateMatchRequest
	var capturedS2SToken string

	mockCore := newFullFlowCoreServer(tokenService, mockMatchPkg, &mu, &capturedConsolidateReq, &capturedS2SToken)
	defer mockCore.Close()

	hub := NewArenaHub(NewCoreClient(mockCore.URL, mockCore.Client(), tokenService), tokenService)
	hub.CountdownDuration = 20 * time.Millisecond
	hub.InterRoundPause = 30 * time.Millisecond
	hub.ReconnectWindow = 250 * time.Millisecond

	server := httptest.NewServer(newTestWSHandler(tokenService, hub))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/arena/MX9999"
	wsHost, rHost := dialTestWSPlayer(t, wsURL, generateTestUserToken(tokenService, "user-host", "HostPlayer", "MX"))
	defer wsHost.Close()
	wsP2, rP2 := dialTestWSPlayer(t, wsURL, generateTestUserToken(tokenService, "user-p2", "PlayerDos", "CO"))
	defer wsP2.Close()

	if err := wsHost.WriteJSON(models.WSEvent{Type: "START_MATCH"}); err != nil {
		t.Fatalf("error sending START_MATCH: %v", err)
	}
	_ = waitForEventType(t, rHost, "COUNTDOWN", 2*time.Second)
	_ = waitForEventType(t, rP2, "COUNTDOWN", 2*time.Second)

	playVerifiedRound(t, verifiedRoundInput{
		wsHost: wsHost, rHost: rHost,
		wsP2: wsP2, rP2: rP2,
		round: 1, hostAnswer: "Pajilla", p2Answer: "Vaso", checkLeakAndResult: true,
	})
	playVerifiedRound(t, verifiedRoundInput{
		wsHost: wsHost, rHost: rHost,
		wsP2: wsP2, rP2: rP2,
		round: 2, hostAnswer: "Chaqueta", p2Answer: "Chaqueta", checkLeakAndResult: false,
	})

	podiumHost := waitForEventType(t, rHost, "PODIUM", 2*time.Second)
	_ = waitForEventType(t, rP2, "PODIUM", 2*time.Second)
	if podiumHost.Type != "PODIUM" {
		t.Fatal("expected PODIUM event at end of match")
	}

	mu.Lock()
	req, tok := capturedConsolidateReq, capturedS2SToken
	mu.Unlock()
	assertConsolidatedMatchPayload(t, req, tok, mockMatchPkg)

	eventually(t, 2*time.Second, 10*time.Millisecond, func() bool {
		return hub.ActiveRoomsCount() == 0
	}, "expected 0 active rooms in RAM after PODIUM")
}

func sampleFullFlowMatchPackage() *models.MatchPackage {
	return &models.MatchPackage{
		IDMatch:      "match-flow-123",
		RoomCode:     "MX9999",
		HostUserID:   "user-host",
		IDDeck:       1,
		DeckTitle:    "Baraja Flujo Completo",
		TotalRounds:  2,
		RoundTimeSec: 2,
		Questions: []models.InternalArenaQuestion{
			{
				RoundNumber:   1,
				IDSense:       101,
				Prompt:        "¿Qué es popote?",
				Options:       []string{"Pajilla", "Vaso", "Plato", "Cuchara"},
				CorrectOption: "Pajilla",
				Explanation:   "En México popote significa pajilla.",
				TimeLimitSecs: 2,
			},
			{
				RoundNumber:   2,
				IDSense:       102,
				Prompt:        "¿Qué es chamarra?",
				Options:       []string{"Chaqueta", "Pantalón", "Sombrero", "Zapato"},
				CorrectOption: "Chaqueta",
				Explanation:   "En México chamarra significa chaqueta.",
				TimeLimitSecs: 2,
			},
		},
	}
}

func newFullFlowCoreServer(
	tokenService *auth.TokenService,
	mockMatchPkg *models.MatchPackage,
	mu *sync.Mutex,
	capturedReq **models.ConsolidateMatchRequest,
	capturedToken *string,
) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/package") {
			if _, ok := verifyS2STokenHeader(w, r, tokenService); !ok {
				return
			}
			response.JSON(w, http.StatusOK, mockMatchPkg)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/consolidate") {
			handleMockConsolidate(w, r, tokenService, mu, capturedReq, capturedToken)
			return
		}
		http.NotFound(w, r)
	}))
}

func verifyS2STokenHeader(w http.ResponseWriter, r *http.Request, tokenService *auth.TokenService) (string, bool) {
	token, _, err := auth.ExtractBearerToken(r)
	if err != nil {
		http.Error(w, "Unauthorized S2S", http.StatusUnauthorized)
		return "", false
	}
	claims, err := tokenService.VerifyInternalToken(token)
	if err != nil {
		http.Error(w, "Unauthorized S2S", http.StatusUnauthorized)
		return "", false
	}
	return claims.ServiceName, true
}

func handleMockConsolidate(
	w http.ResponseWriter,
	r *http.Request,
	tokenService *auth.TokenService,
	mu *sync.Mutex,
	capturedReq **models.ConsolidateMatchRequest,
	capturedToken *string,
) {
	token, _, _ := auth.ExtractBearerToken(r)
	serviceName, ok := verifyS2STokenHeader(w, r, tokenService)
	if !ok {
		return
	}
	if serviceName != "realtime-service" {
		http.Error(w, "Invalid service name", http.StatusBadRequest)
		return
	}
	var req models.ConsolidateMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	*capturedToken = token
	*capturedReq = &req
	mu.Unlock()

	response.JSON(w, http.StatusOK, models.MatchSummary{
		IDMatch:      req.IDMatch,
		RoomCode:     req.RoomCode,
		IDDeck:       1,
		DeckTitle:    "Baraja Flujo Completo",
		Status:       models.MatchStatusFinished,
		TotalRounds:  2,
		RoundTimeSec: 2,
		FinishedAt:   time.Now().UTC().Format(time.RFC3339),
	})
}

type verifiedRoundInput struct {
	wsHost             *websocket.Conn
	rHost              *wsReader
	wsP2               *websocket.Conn
	rP2                *wsReader
	round              int
	hostAnswer         string
	p2Answer           string
	checkLeakAndResult bool
}

func playVerifiedRound(t *testing.T, in verifiedRoundInput) {
	t.Helper()
	qHost := waitForEventType(t, in.rHost, "QUESTION", 2*time.Second)
	_ = waitForEventType(t, in.rP2, "QUESTION", 2*time.Second)
	if in.checkLeakAndResult {
		qBytes, _ := json.Marshal(qHost.Payload)
		if strings.Contains(string(qBytes), "correct_option") {
			t.Fatalf("QUESTION event must not contain correct_option: %s", string(qBytes))
		}
	}

	submitTestAnswer(t, in.wsHost, "host", in.round, in.hostAnswer)
	submitTestAnswer(t, in.wsP2, "p2", in.round, in.p2Answer)

	rrHost := waitForEventType(t, in.rHost, "ROUND_RESULT", 2*time.Second)
	_ = waitForEventType(t, in.rP2, "ROUND_RESULT", 2*time.Second)
	if in.checkLeakAndResult {
		rrBytes, _ := json.Marshal(rrHost.Payload)
		if !strings.Contains(string(rrBytes), in.hostAnswer) {
			t.Fatalf("ROUND_RESULT must include correct option: %s", string(rrBytes))
		}
	}
}

func submitTestAnswer(t *testing.T, ws *websocket.Conn, label string, round int, option string) {
	t.Helper()
	if err := ws.WriteJSON(models.WSEvent{
		Type: "SUBMIT_ANSWER",
		Payload: models.SubmitAnswerPayload{
			RoundNumber:    round,
			SelectedOption: option,
		},
	}); err != nil {
		t.Fatalf("%s submit round %d failed: %v", label, round, err)
	}
}

func assertConsolidatedMatchPayload(t *testing.T, req *models.ConsolidateMatchRequest, tok string, pkg *models.MatchPackage) {
	t.Helper()
	if req == nil {
		t.Fatal("consolidation request was not received by mock core-service")
	}
	if tok == "" {
		t.Fatal("S2S token was not captured in consolidation request")
	}
	if req.RoomCode != "MX9999" || req.IDMatch != "match-flow-123" {
		t.Fatalf("invalid RoomCode or IDMatch in consolidation: %+v", req)
	}
	if len(req.Participants) != 2 {
		t.Fatalf("expected 2 participants in consolidation, got %d", len(req.Participants))
	}

	hostPart := findConsolidatedParticipant(req.Participants, "user-host")
	p2Part := findConsolidatedParticipant(req.Participants, "user-p2")
	if hostPart == nil || p2Part == nil {
		t.Fatal("participants missing from consolidation payload")
	}

	assertHostConsolidatedResult(t, hostPart, pkg)
	assertP2ConsolidatedResult(t, p2Part)
}

func findConsolidatedParticipant(participants []models.ParticipantFinalResult, userID string) *models.ParticipantFinalResult {
	for i := range participants {
		if participants[i].IDUser == userID {
			return &participants[i]
		}
	}
	return nil
}

func assertHostConsolidatedResult(t *testing.T, hostPart *models.ParticipantFinalResult, pkg *models.MatchPackage) {
	t.Helper()
	maxMatchMs := pkg.TotalRounds * pkg.RoundTimeSec * 1000
	maxRoundMs := pkg.RoundTimeSec * 1000

	if len(hostPart.CorrectSenseIDs) != 2 || len(hostPart.WrongSenseIDs) != 0 {
		t.Errorf("host expected 2 correct and 0 wrong, got correct=%v wrong=%v", hostPart.CorrectSenseIDs, hostPart.WrongSenseIDs)
	}
	if len(hostPart.RoundAttempts) != 2 {
		t.Errorf("host expected 2 RoundAttempts, got %d", len(hostPart.RoundAttempts))
	}
	for _, att := range hostPart.RoundAttempts {
		if att.TimeSpentMs < 0 || att.TimeSpentMs > maxRoundMs {
			t.Errorf("host round %d TimeSpentMs out of bounds [0, %d]: %d", att.RoundNumber, maxRoundMs, att.TimeSpentMs)
		}
		if att.PointsEarned < 500 || att.PointsEarned > 1000 {
			t.Errorf("host round %d PointsEarned out of bounds [500, 1000]: %d", att.RoundNumber, att.PointsEarned)
		}
	}
	if hostPart.TotalTimeSpentMs < 0 || hostPart.TotalTimeSpentMs > maxMatchMs {
		t.Errorf("host TotalTimeSpentMs out of bounds [0, %d]: %d", maxMatchMs, hostPart.TotalTimeSpentMs)
	}
	if hostPart.FinalScore < 1000 || hostPart.FinalScore > 2000 {
		t.Errorf("host FinalScore out of bounds [1000, 2000]: %d", hostPart.FinalScore)
	}
	if hostPart.FinalRank != 1 {
		t.Errorf("host expected FinalRank 1, got %d", hostPart.FinalRank)
	}
}

func assertP2ConsolidatedResult(t *testing.T, p2Part *models.ParticipantFinalResult) {
	t.Helper()
	if len(p2Part.CorrectSenseIDs) != 1 || len(p2Part.WrongSenseIDs) != 1 {
		t.Errorf("p2 expected 1 correct and 1 wrong, got correct=%v wrong=%v", p2Part.CorrectSenseIDs, p2Part.WrongSenseIDs)
	}
	if len(p2Part.RoundAttempts) != 2 {
		t.Errorf("p2 expected 2 RoundAttempts, got %d", len(p2Part.RoundAttempts))
	}
	if p2Part.FinalScore < 500 || p2Part.FinalScore > 1000 {
		t.Errorf("p2 FinalScore out of bounds [500, 1000]: %d", p2Part.FinalScore)
	}
	if p2Part.FinalRank != 2 {
		t.Errorf("p2 expected FinalRank 2, got %d", p2Part.FinalRank)
	}
}
