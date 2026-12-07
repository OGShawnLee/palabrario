package config

import (
	"testing"
	"time"
)

const testJWTSecret = "test-jwt-secret-key-palabrario-minimum-32-chars"

func clearImageConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"PORT", "ENVIRONMENT", "NODE_ENV", "JWT_SECRET", "UPLOAD_DIR",
		"PUBLIC_BASE_URL", "MAX_FILE_SIZE_MB", "ACCESS_TOKEN_TTL_MINUTES",
		"JWT_EXPIRATION_HOURS", "CORS_ALLOWED_ORIGINS",
	} {
		t.Setenv(k, "")
	}
}

func TestConfigLoad(t *testing.T) {
	t.Run("missing jwt secret returns security error", func(t *testing.T) {
		clearImageConfigEnv(t)
		if _, err := Load(); err == nil {
			t.Fatal("expected error when JWT_SECRET is missing")
		}
	})

	t.Run("default values loaded cleanly when JWT_SECRET is set", func(t *testing.T) {
		clearImageConfigEnv(t)
		t.Setenv("JWT_SECRET", testJWTSecret)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error loading default config: %v", err)
		}
		assertDefaultImageConfig(t, cfg)
	})

	t.Run("invalid port returns format error", func(t *testing.T) {
		t.Setenv("JWT_SECRET", testJWTSecret)
		t.Setenv("PORT", "not-a-port")
		if _, err := Load(); err == nil {
			t.Error("expected error for non-numeric port")
		}
	})

	t.Run("short jwt secret returns security error", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "short-secret")
		if _, err := Load(); err == nil {
			t.Error("expected security error for JWT_SECRET shorter than 32 chars")
		}
	})

	t.Run("invalid max file size returns error", func(t *testing.T) {
		t.Setenv("JWT_SECRET", testJWTSecret)
		t.Setenv("PORT", "8002")
		t.Setenv("MAX_FILE_SIZE_MB", "invalid-size")
		if _, err := Load(); err == nil {
			t.Error("expected error for non-numeric MAX_FILE_SIZE_MB")
		}
	})

	t.Run("invalid access token ttl returns format error", func(t *testing.T) {
		assertInvalidEnvValues(t, "ACCESS_TOKEN_TTL_MINUTES", []string{"invalid", "0", "-10"})
	})

	t.Run("invalid jwt expiration hours returns format error", func(t *testing.T) {
		assertInvalidEnvValues(t, "JWT_EXPIRATION_HOURS", []string{"invalid", "0", "-3"})
	})

	t.Run("production requires explicit CORS_ALLOWED_ORIGINS", func(t *testing.T) {
		t.Setenv("JWT_SECRET", testJWTSecret)
		t.Setenv("ENVIRONMENT", "production")
		t.Setenv("CORS_ALLOWED_ORIGINS", "")
		if _, err := Load(); err == nil {
			t.Error("expected error when CORS_ALLOWED_ORIGINS is empty in production")
		}
	})

	t.Run("custom valid environment variables parsed successfully", func(t *testing.T) {
		t.Setenv("PORT", "9002")
		t.Setenv("ENVIRONMENT", "staging")
		t.Setenv("JWT_SECRET", "this-is-a-very-long-secret-key-for-testing-purposes-123")
		t.Setenv("UPLOAD_DIR", "/tmp/uploads")
		t.Setenv("PUBLIC_BASE_URL", "https://media.palabrario.org")
		t.Setenv("MAX_FILE_SIZE_MB", "10")
		t.Setenv("ACCESS_TOKEN_TTL_MINUTES", "20")
		t.Setenv("JWT_EXPIRATION_HOURS", "12")
		t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.palabrario.org")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error with valid env vars: %v", err)
		}
		assertCustomImageConfig(t, cfg)
	})
}

func assertDefaultImageConfig(t *testing.T, cfg *Config) {
	t.Helper()
	if cfg.Port != "8002" {
		t.Errorf("expected port 8002, got %s", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("expected environment development, got %s", cfg.Environment)
	}
	if cfg.MaxFileSizeMB != 5 {
		t.Errorf("expected maxFileSizeMB 5, got %d", cfg.MaxFileSizeMB)
	}
	if cfg.AccessTokenTTL != 15*time.Minute {
		t.Errorf("expected AccessTokenTTL 15m, got %v", cfg.AccessTokenTTL)
	}
	if cfg.JWTExpirationHours != 72*time.Hour {
		t.Errorf("expected JWTExpirationHours 72h, got %v", cfg.JWTExpirationHours)
	}
	if len(cfg.AllowedOrigins) == 0 {
		t.Error("expected default dev AllowedOrigins to be populated")
	}
}

func assertInvalidEnvValues(t *testing.T, key string, values []string) {
	t.Helper()
	t.Setenv("JWT_SECRET", testJWTSecret)
	for _, bad := range values {
		t.Setenv(key, bad)
		if _, err := Load(); err == nil {
			t.Errorf("expected error for %s=%q", key, bad)
		}
	}
}

func assertCustomImageConfig(t *testing.T, cfg *Config) {
	t.Helper()
	if cfg.Port != "9002" || cfg.Environment != "staging" || cfg.UploadDir != "/tmp/uploads" ||
		cfg.PublicBaseURL != "https://media.palabrario.org" || cfg.MaxFileSizeMB != 10 ||
		cfg.AccessTokenTTL != 20*time.Minute || cfg.JWTExpirationHours != 12*time.Hour ||
		len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "https://app.palabrario.org" {
		t.Errorf("custom env vars mismatch: %+v", cfg)
	}
}
