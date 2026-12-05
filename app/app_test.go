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
	isolateConfigDir := func(t *testing.T) {
		t.Helper()
		tmp := t.TempDir()
		t.Setenv("APPDATA", tmp)
		t.Setenv("XDG_CONFIG_HOME", tmp)
		t.Setenv("HOME", tmp)
		t.Setenv("PALABRARIO_CORE_URL", "")
		t.Setenv("PALABRARIO_REALTIME_URL", "")
		t.Setenv("PALABRARIO_IMAGE_URL", "")
	}

	t.Run("falls back to defaultServerURL when PALABRARIO_SERVER_URL is empty", func(t *testing.T) {
		isolateConfigDir(t)
		t.Setenv("PALABRARIO_SERVER_URL", "")

		prev := defaultServerURL
		defaultServerURL = "https://palabrario.example.com"
		t.Cleanup(func() { defaultServerURL = prev })

		a := NewApp()
		if a.coreURL != "https://palabrario.example.com" {
			t.Fatalf("coreURL = %q, want %q", a.coreURL, "https://palabrario.example.com")
		}
		if a.realtimeURL != "wss://palabrario.example.com" {
			t.Fatalf("realtimeURL = %q, want %q", a.realtimeURL, "wss://palabrario.example.com")
		}
		if a.imageURL != "https://palabrario.example.com" {
			t.Fatalf("imageURL = %q, want %q", a.imageURL, "https://palabrario.example.com")
		}
	})

	t.Run("PALABRARIO_SERVER_URL overrides defaultServerURL", func(t *testing.T) {
		isolateConfigDir(t)
		t.Setenv("PALABRARIO_SERVER_URL", "http://127.0.0.1:8080/")

		prev := defaultServerURL
		defaultServerURL = "https://palabrario.example.com"
		t.Cleanup(func() { defaultServerURL = prev })

		a := NewApp()
		if a.coreURL != "http://127.0.0.1:8080" {
			t.Fatalf("coreURL = %q, want %q", a.coreURL, "http://127.0.0.1:8080")
		}
		if a.realtimeURL != "ws://127.0.0.1:8080" {
			t.Fatalf("realtimeURL = %q, want %q", a.realtimeURL, "ws://127.0.0.1:8080")
		}
		if a.imageURL != "http://127.0.0.1:8080" {
			t.Fatalf("imageURL = %q, want %q", a.imageURL, "http://127.0.0.1:8080")
		}
	})

	t.Run("falls back to localhost defaults when both are empty", func(t *testing.T) {
		isolateConfigDir(t)
		t.Setenv("PALABRARIO_SERVER_URL", "")

		prev := defaultServerURL
		defaultServerURL = ""
		t.Cleanup(func() { defaultServerURL = prev })

		a := NewApp()
		if a.coreURL != "http://localhost:8000" {
			t.Fatalf("coreURL = %q, want %q", a.coreURL, "http://localhost:8000")
		}
		if a.realtimeURL != "ws://localhost:8001" {
			t.Fatalf("realtimeURL = %q, want %q", a.realtimeURL, "ws://localhost:8001")
		}
		if a.imageURL != "http://localhost:8002" {
			t.Fatalf("imageURL = %q, want %q", a.imageURL, "http://localhost:8002")
		}
	})
}
