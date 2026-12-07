package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"palabrario/pkg/auth"
)

// Config centralizes and types all environment variables for image-service.
// Follows the 12-Factor App methodology with strict fail-fast validation.
type Config struct {
	Port               string
	Environment        string
	JWTSecret          string
	AccessTokenTTL     time.Duration
	JWTExpirationHours time.Duration
	UploadDir          string
	PublicBaseURL      string
	MaxFileSizeMB      int64
	AllowedOrigins     []string
}

// Load reads, strictly validates, and structures the environment variables for image-service.
func Load() (*Config, error) {
	port, err := loadPort("8002")
	if err != nil {
		return nil, err
	}

	env := loadEnvironment()

	jwtSecret, err := loadJWTSecret()
	if err != nil {
		return nil, err
	}

	uploadDir := envOrDefault("UPLOAD_DIR", "./uploads")
	publicBaseURL := envOrDefault("PUBLIC_BASE_URL", fmt.Sprintf("http://localhost:%s", port))

	maxFileSizeMB, err := loadPositiveInt64Env("MAX_FILE_SIZE_MB", 5)
	if err != nil {
		return nil, err
	}

	accessTTLMinutes, err := loadPositiveIntEnv("ACCESS_TOKEN_TTL_MINUTES", int(auth.DefaultAccessTokenTTL/time.Minute))
	if err != nil {
		return nil, err
	}

	expHours, err := loadPositiveIntEnv("JWT_EXPIRATION_HOURS", 72)
	if err != nil {
		return nil, err
	}

	allowedOrigins, err := loadAllowedOrigins(env)
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:               port,
		Environment:        env,
		JWTSecret:          jwtSecret,
		AccessTokenTTL:     time.Duration(accessTTLMinutes) * time.Minute,
		JWTExpirationHours: time.Duration(expHours) * time.Hour,
		UploadDir:          uploadDir,
		PublicBaseURL:      publicBaseURL,
		MaxFileSizeMB:      maxFileSizeMB,
		AllowedOrigins:     allowedOrigins,
	}, nil
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func loadPort(fallback string) (string, error) {
	port := envOrDefault("PORT", fallback)
	if _, err := strconv.Atoi(port); err != nil {
		return "", fmt.Errorf("configuration format error: PORT %q is not a valid TCP port", port)
	}
	return port, nil
}

func loadEnvironment() string {
	if env := strings.TrimSpace(os.Getenv("ENVIRONMENT")); env != "" {
		return env
	}
	return envOrDefault("NODE_ENV", "development")
}

func loadJWTSecret() (string, error) {
	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		return "", fmt.Errorf("security configuration error: JWT_SECRET is required")
	}
	if len(jwtSecret) < 32 {
		return "", fmt.Errorf("security configuration error: JWT_SECRET must be at least 32 characters long (got %d)", len(jwtSecret))
	}
	return jwtSecret, nil
}

func loadPositiveIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("configuration format error: %s %q must be a positive integer", key, raw)
	}
	return val, nil
}

func loadPositiveInt64Env(key string, fallback int64) (int64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("configuration format error: %s %q must be a positive integer", key, raw)
	}
	return val, nil
}

func loadAllowedOrigins(env string) ([]string, error) {
	corsRaw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if corsRaw == "" && strings.EqualFold(env, "production") {
		return nil, fmt.Errorf("security configuration error: CORS_ALLOWED_ORIGINS must be set in production")
	}
	return auth.ParseCORSAllowedOrigins(corsRaw), nil
}
