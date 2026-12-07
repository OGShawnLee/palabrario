package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	"palabrario/pkg/auth"
	"palabrario/pkg/models"
	"palabrario/pkg/response"
	"palabrario/realtime-service/internal/api/handlers"
	"palabrario/realtime-service/internal/config"
	"palabrario/realtime-service/internal/service"
)

func TestAPIRoutes(t *testing.T) {
	jwtSecret := "test-jwt-secret-key-palabrario-minimum-32-chars"
	cfg := &config.Config{
		Port:               "8001",
		Environment:        "test",
		JWTSecret:          jwtSecret,
		AccessTokenTTL:     15 * time.Minute,
		JWTExpirationHours: 1 * time.Hour,
		CoreServiceURL:     "http://localhost:8000",
		AllowedOrigins:     auth.ParseCORSAllowedOrigins(""),
	}

	tokenService := auth.NewTokenService(cfg.JWTSecret, cfg.AccessTokenTTL)
	coreClient := service.NewCoreClient(cfg.CoreServiceURL, nil, tokenService)
	hub := service.NewArenaHub(coreClient, tokenService)
	handler := NewRouter(cfg, hub, tokenService).Setup()

	t.Run("GET /health returns 200 and valid JSON", func(t *testing.T) {
		rec := serveTestRequest(handler, http.MethodGet, "/health", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		var resp handlers.HealthResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("error decoding HealthResponse: %v", err)
		}
		if resp.Status != "ok" || resp.Service != "realtime-service" || resp.ActiveRooms != 0 {
			t.Errorf("unexpected health response: %+v", resp)
		}
	})

	t.Run("GET / returns 200 and welcome message", func(t *testing.T) {
		rec := serveTestRequest(handler, http.MethodGet, "/", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		var resp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("error decoding root response: %v", err)
		}
		if resp["message"] != "Bienvenido a Palabrario Realtime Service (Golang)" {
			t.Errorf("unexpected welcome message: %s", resp["message"])
		}
	})

	t.Run("GET /ws/arena/{roomCode} without token returns 401 Unauthorized", func(t *testing.T) {
		assertRouteUnauthorized(t, handler, "/ws/arena/MX1234", "", "MISSING_TOKEN")
	})

	t.Run("GET /ws/arena/{roomCode} with invalid query token returns 401 Unauthorized", func(t *testing.T) {
		assertRouteUnauthorized(t, handler, "/ws/arena/MX1234?token=invalid.token.here", "", "INVALID_TOKEN")
	})

	t.Run("GET /ws/arena/{roomCode} with invalid Bearer header returns 401 Unauthorized", func(t *testing.T) {
		assertRouteUnauthorized(t, handler, "/ws/arena/MX1234", "Bearer invalid-bearer-token", "INVALID_TOKEN")
	})

	t.Run("GET /ws/arena/{roomCode} with empty Bearer header returns 401 even if query token is set", func(t *testing.T) {
		validTok := generateAPITestToken(t, tokenService)
		assertRouteUnauthorized(t, handler, "/ws/arena/MX1234?token="+validTok, "Bearer   ", "INVALID_TOKEN_FORMAT")
	})

	t.Run("GET /ws/arena/{roomCode} with expired JWT returns 401 Unauthorized", func(t *testing.T) {
		expiredTok := signExpiredAPITestJWT(t, jwtSecret)
		assertRouteUnauthorized(t, handler, "/ws/arena/MX1234", "Bearer "+expiredTok, "INVALID_TOKEN")
	})

	t.Run("GET /ws/arena/{roomCode} rejects S2S internal token with 401 Unauthorized", func(t *testing.T) {
		s2sTok, err := tokenService.GenerateInternalToken("core-service", "MX1234")
		if err != nil {
			t.Fatalf("GenerateInternalToken failed: %v", err)
		}
		assertRouteUnauthorized(t, handler, "/ws/arena/MX1234", "Bearer "+s2sTok, "")
	})

	t.Run("CORS sets AllowCredentials=false and restricts origins", func(t *testing.T) {
		assertCORSPreflight(t, handler, "http://localhost:5173", true)
		assertCORSPreflight(t, handler, "https://evil.example.com", false)
	})
}

func serveTestRequest(handler http.Handler, method, target, authHeader string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func assertRouteUnauthorized(t *testing.T, handler http.Handler, target, authHeader, wantCode string) {
	t.Helper()
	rec := serveTestRequest(handler, http.MethodGet, target, authHeader)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if wantCode == "" {
		return
	}
	var body response.ErrorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode ErrorBody: %v", err)
	}
	if body.Code != wantCode {
		t.Errorf("expected %s, got %q", wantCode, body.Code)
	}
}

func assertCORSPreflight(t *testing.T, handler http.Handler, origin string, wantAllowed bool) {
	t.Helper()
	req := httptest.NewRequest(http.MethodOptions, "/health", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	got := rec.Header().Get("Access-Control-Allow-Origin")
	if wantAllowed {
		if got != origin {
			t.Errorf("expected allowed origin echoed, got %q", got)
		}
		if creds := rec.Header().Get("Access-Control-Allow-Credentials"); creds == "true" {
			t.Errorf("AllowCredentials must be false, got %q", creds)
		}
		return
	}
	if got != "" {
		t.Errorf("expected disallowed origin not to be echoed, got %q", got)
	}
}

func generateAPITestToken(t *testing.T, tokenService *auth.TokenService) string {
	t.Helper()
	tok, err := tokenService.GenerateToken(&models.UserProfile{
		IDUser:        "u-1",
		Email:         "u1@palabrario.org",
		UserName:      "u1",
		Role:          models.RoleLearner,
		AnchorDialect: "MX",
	})
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	return tok
}

func signExpiredAPITestJWT(t *testing.T, jwtSecret string) string {
	t.Helper()
	past := time.Now().UTC().Add(-5 * time.Minute)
	expiredClaims := auth.Claims{
		UserID:        "u-1",
		Email:         "u1@palabrario.org",
		UserName:      "u1",
		Role:          models.RoleLearner,
		AnchorDialect: "MX",
		TokenVersion:  1,
		TokenType:     auth.TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(past.Add(time.Minute)),
			IssuedAt:  jwt.NewNumericDate(past),
			NotBefore: jwt.NewNumericDate(past),
			Issuer:    "palabrario-core-service",
		},
	}
	expiredTok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(jwtSecret))
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}
	return expiredTok
}

func TestWebSocketOriginAndLowercaseBearer(t *testing.T) {
	jwtSecret := "test-jwt-secret-key-palabrario-minimum-32-chars"
	tokenService := auth.NewTokenService(jwtSecret, 15*time.Minute)

	mockMatchPkg := &models.MatchPackage{
		IDMatch:      "match-api-1",
		RoomCode:     "MX4321",
		HostUserID:   "user-1",
		IDDeck:       1,
		DeckTitle:    "Origin Check Deck",
		TotalRounds:  1,
		RoundTimeSec: 10,
		Questions: []models.InternalArenaQuestion{
			{
				RoundNumber:   1,
				IDSense:       101,
				Prompt:        "Q1",
				Options:       []string{"A", "B", "C", "D"},
				CorrectOption: "A",
				TimeLimitSecs: 10,
			},
		},
	}

	mockCore := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/package") {
			response.JSON(w, http.StatusOK, mockMatchPkg)
			return
		}
		http.NotFound(w, r)
	}))
	defer mockCore.Close()

	cfg := &config.Config{
		Port:               "8001",
		Environment:        "production",
		JWTSecret:          jwtSecret,
		AccessTokenTTL:     15 * time.Minute,
		JWTExpirationHours: 1 * time.Hour,
		CoreServiceURL:     mockCore.URL,
		AllowedOrigins:     []string{"https://app.palabrario.org", "wails://wails.localhost"},
	}

	coreClient := service.NewCoreClient(cfg.CoreServiceURL, mockCore.Client(), tokenService)
	hub := service.NewArenaHub(coreClient, tokenService)
	server := httptest.NewServer(NewRouter(cfg, hub, tokenService).Setup())
	defer server.Close()

	userTok, err := tokenService.GenerateToken(&models.UserProfile{
		IDUser:        "user-1",
		Email:         "u1@palabrario.org",
		UserName:      "u1",
		Role:          models.RoleLearner,
		AnchorDialect: "MX",
	})
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/arena/MX4321"

	t.Run("disallowed Origin rejected with 403", func(t *testing.T) {
		headers := http.Header{
			"Authorization": {"Bearer " + userTok},
			"Origin":        {"https://evil.example.com"},
		}
		ws, resp, err := websocket.DefaultDialer.Dial(wsURL, headers)
		if err == nil {
			_ = ws.Close()
			t.Fatal("expected WebSocket dial from disallowed origin to fail")
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden on disallowed origin, got resp=%v err=%v", resp, err)
		}
	})

	t.Run("lowercase bearer with allowed Origin connects cleanly", func(t *testing.T) {
		headers := http.Header{
			"Authorization": {"bearer " + userTok},
			"Origin":        {"wails://wails.localhost"},
		}
		ws, resp, err := websocket.DefaultDialer.Dial(wsURL, headers)
		if err != nil {
			t.Fatalf("expected WebSocket dial with lowercase bearer and allowed origin to succeed, got resp=%v err=%v", resp, err)
		}
		_ = ws.Close()
	})

	t.Run("empty Origin allowed for native Go desktop clients", func(t *testing.T) {
		headers := http.Header{
			"Authorization": {"Bearer " + userTok},
		}
		ws, resp, err := websocket.DefaultDialer.Dial(wsURL, headers)
		if err != nil {
			t.Fatalf("expected WebSocket dial with empty origin to succeed, got resp=%v err=%v", resp, err)
		}
		_ = ws.Close()
	})
}
