package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"palabrario/image-service/internal/config"
	"palabrario/image-service/internal/processor"
	"palabrario/image-service/internal/safety"
	"palabrario/image-service/internal/storage"
	"palabrario/pkg/auth"
	"palabrario/pkg/models"
)

func TestDeleteImageFileEndpoint(t *testing.T) {
	uploadDir := t.TempDir()
	jwtSecret := "test-jwt-secret-key-palabrario-minimum-32-chars"
	cfg := &config.Config{
		UploadDir:          uploadDir,
		PublicBaseURL:      "http://localhost:8002",
		JWTSecret:          jwtSecret,
		AccessTokenTTL:     time.Hour,
		JWTExpirationHours: time.Hour,
		MaxFileSizeMB:      5,
	}

	store := storage.NewLocalDiskStorage(uploadDir, cfg.PublicBaseURL)
	router := NewRouterWithDependencies(
		cfg,
		processor.NewStandardProcessor(),
		safety.NewHeuristicSkinEntropyValidator(),
		store,
	).Setup()

	tokenService := auth.NewTokenService(jwtSecret, time.Hour)
	editorToken, err := tokenService.GenerateToken(&models.UserProfile{
		IDUser: "editor-1",
		Role:   models.RoleEditor,
	})
	if err != nil {
		t.Fatalf("failed generating editor token: %v", err)
	}
	userToken, err := tokenService.GenerateToken(&models.UserProfile{
		IDUser: "user-1",
		Role:   models.RoleLearner,
	})
	if err != nil {
		t.Fatalf("failed generating user token: %v", err)
	}

	savedURL, err := store.Save(context.Background(), "sense", "webp", []byte("fake-webp"))
	if err != nil {
		t.Fatalf("failed saving test image: %v", err)
	}
	filename := strings.TrimPrefix(savedURL, "http://localhost:8002/uploads/sense/")
	savedPath := filepath.Join(uploadDir, "sense", filename)

	t.Run("401 without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/images/file?url="+url.QueryEscape(savedURL), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
		if _, err := os.Stat(savedPath); err != nil {
			t.Fatalf("file must remain on disk after 401: %v", err)
		}
	})

	t.Run("403 for USER role", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/images/file?url="+url.QueryEscape(savedURL), nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})

	t.Run("400 on traversal path", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/images/file?url="+url.QueryEscape("/uploads/sense/../../etc/passwd"), nil)
		req.Header.Set("Authorization", "Bearer "+editorToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("204 on valid delete removes file from disk", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/images/file?url="+url.QueryEscape(savedURL), nil)
		req.Header.Set("Authorization", "Bearer "+editorToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d (body: %s)", rec.Code, rec.Body.String())
		}
		if _, err := os.Stat(savedPath); !os.IsNotExist(err) {
			t.Fatalf("expected file to be removed from disk, stat err: %v", err)
		}
	})
}
