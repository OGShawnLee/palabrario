package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"palabrario/pkg/auth"
	"palabrario/pkg/models"
	"palabrario/pkg/response"
)

func TestAuthMiddleware(t *testing.T) {
	jwtSecret := "test-jwt-secret-key-palabrario-minimum-32-chars"
	tokenService := auth.NewTokenService(jwtSecret, time.Hour)
	mw := NewAuthMiddleware(tokenService)

	var nextCalled bool
	dummyHandler := mw.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(auth.UserContextKey).(*auth.Claims)
		if !ok || claims == nil {
			t.Errorf("expected claims in request context")
		}
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("missing authorization header returns 401", func(t *testing.T) {
		assertAuthMiddlewareRejected(t, dummyHandler, &nextCalled, "", "MISSING_TOKEN")
	})

	t.Run("invalid token format returns 401", func(t *testing.T) {
		assertAuthMiddlewareRejected(t, dummyHandler, &nextCalled, "Basic user:pass", "INVALID_TOKEN_FORMAT")
	})

	t.Run("empty Bearer token returns 401", func(t *testing.T) {
		assertAuthMiddlewareRejected(t, dummyHandler, &nextCalled, "Bearer   ", "INVALID_TOKEN_FORMAT")
	})

	t.Run("expired JWT returns 401 without leaking internal error", func(t *testing.T) {
		expiredToken := signExpiredTestJWT(t, jwtSecret)
		rec := assertAuthMiddlewareRejected(t, dummyHandler, &nextCalled, "Bearer "+expiredToken, "INVALID_TOKEN")
		rawBody := rec.Body.String()
		if strings.Contains(rawBody, "token has invalid claims") || strings.Contains(rawBody, "token is expired") {
			t.Fatalf("401 body leaked internal jwt error: %s", rawBody)
		}
	})

	t.Run("S2S internal token rejected on user endpoint with 401", func(t *testing.T) {
		s2sTok, err := tokenService.GenerateInternalToken("realtime-service", "MX1234")
		if err != nil {
			t.Fatalf("failed to generate S2S token: %v", err)
		}
		assertAuthMiddlewareRejected(t, dummyHandler, &nextCalled, "Bearer "+s2sTok, "INVALID_TOKEN")
	})

	t.Run("lowercase bearer scheme accepted and calls next", func(t *testing.T) {
		token := generateMiddlewareTestToken(t, tokenService)
		assertAuthMiddlewareAllowed(t, dummyHandler, &nextCalled, "bearer "+token)
	})

	t.Run("valid token injects claims and calls next", func(t *testing.T) {
		token := generateMiddlewareTestToken(t, tokenService)
		assertAuthMiddlewareAllowed(t, dummyHandler, &nextCalled, "Bearer "+token)
	})
}

func assertAuthMiddlewareRejected(
	t *testing.T,
	handler http.Handler,
	nextCalled *bool,
	authHeader string,
	wantCode string,
) *httptest.ResponseRecorder {
	t.Helper()
	*nextCalled = false
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if *nextCalled {
		t.Fatal("next handler must not be called")
	}

	var body response.ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode ErrorBody: %v", err)
	}
	if body.Code != wantCode {
		t.Errorf("expected code %s, got %q", wantCode, body.Code)
	}
	return rec
}

func assertAuthMiddlewareAllowed(t *testing.T, handler http.Handler, nextCalled *bool, authHeader string) {
	t.Helper()
	*nextCalled = false
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", authHeader)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	if !*nextCalled {
		t.Fatal("next handler should have been called")
	}
}

func generateMiddlewareTestToken(t *testing.T, tokenService *auth.TokenService) string {
	t.Helper()
	token, err := tokenService.GenerateToken(&models.UserProfile{
		IDUser:        "user-uuid-xyz",
		Email:         "test@palabrario.org",
		UserName:      "tester",
		Role:          models.RoleLearner,
		AnchorDialect: "MX",
	})
	if err != nil {
		t.Fatalf("error generating token: %v", err)
	}
	return token
}

func signExpiredTestJWT(t *testing.T, jwtSecret string) string {
	t.Helper()
	past := time.Now().UTC().Add(-5 * time.Minute)
	expiredClaims := auth.Claims{
		UserID:        "user-uuid-xyz",
		Email:         "test@palabrario.org",
		UserName:      "tester",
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
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(jwtSecret))
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}
	return expiredToken
}
