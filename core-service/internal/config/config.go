package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"palabrario/pkg/auth"
)

// Config centralizes and types all environment variables for core-service.
// Follows the 12-Factor App methodology with strict fail-fast validation.
type Config struct {
	Port               string
	Environment        string
	DatabaseURL        string
	JWTSecret          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	JWTExpirationHours time.Duration
	ImageServiceURL        string
	RealtimeServiceURL     string
	AllowedOrigins         []string
	BootstrapAdminEmail    string
	BootstrapAdminPassword string
	BootstrapAdminName     string
}

// Load reads, strictly validates, and structures environment variables.
// Fails fast with explicit details instead of falling back to insecure defaults.
func Load() (*Config, error) {
	port, dbURL, jwtSecret, env, err := loadRequiredEnvVars()
	if err != nil {
		return nil, err
	}

	accessTTL, err := parsePositiveEnvDuration("ACCESS_TOKEN_TTL_MINUTES", auth.DefaultAccessTokenTTL, time.Minute)
	if err != nil {
		return nil, err
	}

	refreshTTL, err := loadRefreshTokenTTL()
	if err != nil {
		return nil, err
	}

	corsRaw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if corsRaw == "" && strings.EqualFold(env, "production") {
		return nil, fmt.Errorf("security configuration error: CORS_ALLOWED_ORIGINS must be set in production")
	}
	allowedOrigins := auth.ParseCORSAllowedOrigins(corsRaw)

	bootstrapAdminName := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_NAME"))
	if bootstrapAdminName == "" {
		bootstrapAdminName = "Palabrario Admin"
	}

	return &Config{
		Port:                   port,
		Environment:            env,
		DatabaseURL:            dbURL,
		JWTSecret:              jwtSecret,
		AccessTokenTTL:         accessTTL,
		RefreshTokenTTL:        refreshTTL,
		JWTExpirationHours:     refreshTTL,
		ImageServiceURL:        strings.TrimSpace(os.Getenv("IMAGE_SERVICE_URL")),
		RealtimeServiceURL:     strings.TrimSpace(os.Getenv("REALTIME_SERVICE_URL")),
		AllowedOrigins:         allowedOrigins,
		BootstrapAdminEmail:    strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL")),
		BootstrapAdminPassword: os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"),
		BootstrapAdminName:     bootstrapAdminName,
	}, nil
}

func loadRequiredEnvVars() (port, dbURL, jwtSecret, env string, err error) {
	var missingVars []string

	requireEnv := func(name string) string {
		val := strings.TrimSpace(os.Getenv(name))
		if val == "" {
			missingVars = append(missingVars, name)
		}
		return val
	}

	port = requireEnv("PORT")
	dbURL = requireEnv("DATABASE_URL")
	jwtSecret = requireEnv("JWT_SECRET")

	env = strings.TrimSpace(os.Getenv("ENVIRONMENT"))
	if env == "" {
		env = strings.TrimSpace(os.Getenv("NODE_ENV"))
	}
	if env == "" {
		missingVars = append(missingVars, "ENVIRONMENT")
	}

	if len(missingVars) > 0 {
		return "", "", "", "", fmt.Errorf("fatal configuration error: missing required environment variables: [%s]", strings.Join(missingVars, ", "))
	}

	if len(jwtSecret) < 32 {
		return "", "", "", "", fmt.Errorf("security configuration error: JWT_SECRET must be at least 32 characters long (got %d)", len(jwtSecret))
	}

	if _, err := strconv.Atoi(port); err != nil {
		return "", "", "", "", fmt.Errorf("configuration format error: PORT %q is not a valid TCP port", port)
	}

	return port, dbURL, jwtSecret, env, nil
}

func parsePositiveEnvDuration(name string, defaultVal, unit time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return defaultVal, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("configuration format error: %s %q must be a positive integer", name, raw)
	}
	return time.Duration(val) * unit, nil
}

func loadRefreshTokenTTL() (time.Duration, error) {
	const defaultRefreshTTL = 168 * time.Hour
	if strings.TrimSpace(os.Getenv("REFRESH_TOKEN_TTL_HOURS")) != "" {
		return parsePositiveEnvDuration("REFRESH_TOKEN_TTL_HOURS", defaultRefreshTTL, time.Hour)
	}
	if strings.TrimSpace(os.Getenv("JWT_EXPIRATION_HOURS")) != "" {
		return parsePositiveEnvDuration("JWT_EXPIRATION_HOURS", defaultRefreshTTL, time.Hour)
	}
	return defaultRefreshTTL, nil
}
