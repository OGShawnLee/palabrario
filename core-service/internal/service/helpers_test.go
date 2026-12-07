package service_test

import (
	"errors"
	"testing"

	"palabrario/core-service/internal/service"
)

func TestValidateInternalMediaURL(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	tests := []struct {
		name      string
		rawURL    *string
		publicURL string
		internal  string
		wantErr   bool
	}{
		{
			name:    "nil pointer is optional",
			rawURL:  nil,
			wantErr: false,
		},
		{
			name:    "empty string is optional",
			rawURL:  strPtr(""),
			wantErr: false,
		},
		{
			name:    "whitespace-only string is optional",
			rawURL:  strPtr("   \t\n "),
			wantErr: false,
		},
		{
			name:    "relative credentials path",
			rawURL:  strPtr("/uploads/credentials/doc.webp"),
			wantErr: false,
		},
		{
			name:    "localhost 8002 credentials path",
			rawURL:  strPtr("http://localhost:8002/uploads/credentials/doc.png"),
			wantErr: false,
		},
		{
			name:    "loopback 8002 avatars path",
			rawURL:  strPtr("http://127.0.0.1:8002/uploads/avatars/a.webp"),
			wantErr: false,
		},
		{
			name:    "image-service 8002 word path",
			rawURL:  strPtr("http://image-service:8002/uploads/word/w.webp"),
			wantErr: false,
		},
		{
			name:      "custom IMAGE_SERVICE_PUBLIC_URL host",
			rawURL:    strPtr("https://img.palabrario.app/uploads/sense/s.webp"),
			publicURL: "https://img.palabrario.app",
			wantErr:   false,
		},
		{
			name:     "custom IMAGE_SERVICE_URL host",
			rawURL:   strPtr("http://media.internal:9000/uploads/avatar/a.webp"),
			internal: "http://media.internal:9000",
			wantErr:  false,
		},
		{
			name:    "external evil host bypass",
			rawURL:  strPtr("https://evil.com/uploads/credentials/nsfw.jpg"),
			wantErr: true,
		},
		{
			name:    "scheme-relative host bypass",
			rawURL:  strPtr("//evil.com/uploads/credentials/nsfw.jpg"),
			wantErr: true,
		},
		{
			name:    "external ORCID URL",
			rawURL:  strPtr("https://orcid.org/0000-0001-2345-6789"),
			wantErr: true,
		},
		{
			name:    "userinfo in URL",
			rawURL:  strPtr("http://user@localhost:8002/uploads/credentials/doc.png"),
			wantErr: true,
		},
		{
			name:    "path traversal",
			rawURL:  strPtr("http://localhost:8002/uploads/../secret.env"),
			wantErr: true,
		},
		{
			name:    "javascript scheme",
			rawURL:  strPtr("javascript:alert(1)"),
			wantErr: true,
		},
		{
			name:    "data scheme",
			rawURL:  strPtr("data:image/png;base64,AAAA"),
			wantErr: true,
		},
		{
			name:    "ftp scheme on allowed host",
			rawURL:  strPtr("ftp://localhost:8002/uploads/credentials/doc.png"),
			wantErr: true,
		},
		{
			name:    "whitespace inside URL",
			rawURL:  strPtr("http://localhost:8002/uploads/credentials/doc name.png"),
			wantErr: true,
		},
		{
			name:    "control char inside URL",
			rawURL:  strPtr("/uploads/credentials/doc\x00.png"),
			wantErr: true,
		},
		{
			name:    "unknown category",
			rawURL:  strPtr("/uploads/unknown/a.png"),
			wantErr: true,
		},
		{
			name:    "missing filename",
			rawURL:  strPtr("/uploads/credentials/"),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.publicURL != "" {
				t.Setenv("IMAGE_SERVICE_PUBLIC_URL", tc.publicURL)
			}
			if tc.internal != "" {
				t.Setenv("IMAGE_SERVICE_URL", tc.internal)
			}

			err := service.ValidateInternalMediaURL(tc.rawURL)
			assertMediaURLResult(t, tc.rawURL, tc.wantErr, err)
		})
	}
}

func assertMediaURLResult(t *testing.T, rawURL *string, wantErr bool, err error) {
	t.Helper()
	if !wantErr {
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected error for %v, got nil", rawURL)
	}
	if !errors.Is(err, service.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	var domErr *service.DomainError
	if !errors.As(err, &domErr) || domErr.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR DomainError, got %v", err)
	}
}
