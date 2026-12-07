package main

import (
	"testing"
)

func TestEffectiveServerURL(t *testing.T) {
	tests := []struct {
		name         string
		envVal       string
		buildDefault string
		want         string
	}{
		{
			name:         "uses build default when env is empty",
			envVal:       "",
			buildDefault: "https://palabrario.example.com",
			want:         "https://palabrario.example.com",
		},
		{
			name:         "uses build default when env is whitespace",
			envVal:       "   \t\n ",
			buildDefault: "https://palabrario.example.com",
			want:         "https://palabrario.example.com",
		},
		{
			name:         "env overrides build default",
			envVal:       "https://override.example.com",
			buildDefault: "https://palabrario.example.com",
			want:         "https://override.example.com",
		},
		{
			name:         "both empty returns empty",
			envVal:       "",
			buildDefault: "",
			want:         "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveServerURL(tc.envVal, tc.buildDefault); got != tc.want {
				t.Fatalf("effectiveServerURL(%q, %q) = %q, want %q", tc.envVal, tc.buildDefault, got, tc.want)
			}
		})
	}
}

func TestNewAppDefaultServerURLFallbackAndOverride(t *testing.T) {
	tests := []struct {
		name           string
		envServerURL   string
		buildDefault   string
		wantCore       string
		wantRealtime   string
		wantImage      string
	}{
		{
			name:         "falls back to defaultServerURL when PALABRARIO_SERVER_URL is empty",
			envServerURL: "",
			buildDefault: "https://palabrario.example.com",
			wantCore:     "https://palabrario.example.com",
			wantRealtime: "wss://palabrario.example.com",
			wantImage:    "https://palabrario.example.com",
		},
		{
			name:         "PALABRARIO_SERVER_URL overrides defaultServerURL",
			envServerURL: "http://127.0.0.1:8080/",
			buildDefault: "https://palabrario.example.com",
			wantCore:     "http://127.0.0.1:8080",
			wantRealtime: "ws://127.0.0.1:8080",
			wantImage:    "http://127.0.0.1:8080",
		},
		{
			name:         "falls back to localhost defaults when both are empty",
			envServerURL: "",
			buildDefault: "",
			wantCore:     "http://localhost:8000",
			wantRealtime: "ws://localhost:8001",
			wantImage:    "http://localhost:8002",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			isolateNewAppEnv(t, tc.envServerURL, tc.buildDefault)
			a := NewApp()
			assertBackendURLs(t, a, tc.wantCore, tc.wantRealtime, tc.wantImage)
		})
	}
}

func isolateNewAppEnv(t *testing.T, serverURL, buildDefault string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)
	t.Setenv("PALABRARIO_CORE_URL", "")
	t.Setenv("PALABRARIO_REALTIME_URL", "")
	t.Setenv("PALABRARIO_IMAGE_URL", "")
	t.Setenv("PALABRARIO_SERVER_URL", serverURL)

	prev := defaultServerURL
	defaultServerURL = buildDefault
	t.Cleanup(func() { defaultServerURL = prev })
}

func assertBackendURLs(t *testing.T, a *App, wantCore, wantRealtime, wantImage string) {
	t.Helper()
	if a.coreURL != wantCore {
		t.Fatalf("coreURL = %q, want %q", a.coreURL, wantCore)
	}
	if a.realtimeURL != wantRealtime {
		t.Fatalf("realtimeURL = %q, want %q", a.realtimeURL, wantRealtime)
	}
	if a.imageURL != wantImage {
		t.Fatalf("imageURL = %q, want %q", a.imageURL, wantImage)
	}
}
