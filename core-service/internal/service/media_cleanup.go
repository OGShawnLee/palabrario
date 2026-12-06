package service

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"palabrario/pkg/auth"
	"palabrario/pkg/models"
)

// MediaCleaner performs best-effort deletion of orphaned image files on image-service.
type MediaCleaner struct {
	imageServiceURL string
	jwtSecret       string
	httpClient      *http.Client
}

// NewMediaCleaner creates a MediaCleaner configured for the target image-service base URL.
func NewMediaCleaner(imageServiceURL, jwtSecret string) *MediaCleaner {
	return &MediaCleaner{
		imageServiceURL: strings.TrimRight(strings.TrimSpace(imageServiceURL), "/"),
		jwtSecret:       jwtSecret,
		httpClient:      &http.Client{Timeout: 5 * time.Second},
	}
}

// DeleteImageBestEffort sends an authenticated DELETE to image-service for an orphaned upload URL.
// Failures are logged as warnings so committed DB updates are never rolled back.
func (m *MediaCleaner) DeleteImageBestEffort(_ context.Context, oldURL string) {
	if m == nil || m.imageServiceURL == "" || m.jwtSecret == "" {
		return
	}

	trimmed := strings.TrimSpace(oldURL)
	if trimmed == "" || !strings.Contains(trimmed, "/uploads/") {
		return
	}

	tokenSvc := auth.NewTokenService(m.jwtSecret, 1*time.Minute)
	token, err := tokenSvc.GenerateToken(&models.UserProfile{
		IDUser: "core-service-media-cleanup",
		Role:   models.RoleAdmin,
	})
	if err != nil {
		log.Printf("WARN media_cleanup: failed to mint internal token for %q: %v", trimmed, err)
		return
	}

	reqCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	endpoint := m.imageServiceURL + "/api/v1/images/file?url=" + url.QueryEscape(trimmed)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodDelete, endpoint, nil)
	if err != nil {
		log.Printf("WARN media_cleanup: failed to build delete request for %q: %v", trimmed, err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		log.Printf("WARN media_cleanup: failed to delete orphaned image %q: %v", trimmed, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		log.Printf("WARN media_cleanup: image-service returned HTTP %d deleting %q", resp.StatusCode, trimmed)
	}
}
