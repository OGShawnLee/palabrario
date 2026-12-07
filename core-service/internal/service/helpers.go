package service

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// StringToText convierte un string a pgtype.Text aplicando TrimSpace.
// Si la cadena resultante está vacía, retorna Valid: false.
func StringToText(s string) pgtype.Text {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: trimmed, Valid: true}
}

// PtrToText convierte un *string anulable a pgtype.Text saneando espacios en blanco.
func PtrToText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{Valid: false}
	}
	return StringToText(*s)
}

// TextToPtr convierte un pgtype.Text anulable a *string para los DTOs de pkg/models.
func TextToPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// UUIDToPgtype convierte un uuid.UUID a pgtype.UUID válido.
func UUIDToPgtype(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

// ParseDomainUUID valida y parsea un string UUID o retorna un DomainError(ErrInvalidInput, errMsg).
func ParseDomainUUID(raw, errMsg string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, NewDomainError(ErrInvalidInput, errMsg)
	}
	return parsed, nil
}

// InterfaceToString convierte valores dinámicos de columnas SQL/JSONB a string.
func InterfaceToString(val any, defaultVal string) string {
	if val == nil {
		return defaultVal
	}
	switch v := val.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func allowedMediaHosts() map[string]bool {
	hosts := map[string]bool{
		"localhost:8002":     true,
		"127.0.0.1:8002":     true,
		"image-service:8002": true,
	}
	for _, envKey := range []string{"IMAGE_SERVICE_PUBLIC_URL", "IMAGE_SERVICE_URL"} {
		if raw := strings.TrimSpace(os.Getenv(envKey)); raw != "" {
			if parsed, err := url.Parse(raw); err == nil && parsed.Host != "" {
				hosts[strings.ToLower(parsed.Host)] = true
			}
		}
	}
	return hosts
}

// ValidateInternalMediaURL validates per business rule RN12 that the supplied
// media URL belongs to the safe domain managed by image-service (/uploads/).
// If rawURL is nil or whitespace-only, it is considered valid (optional field).
// Rejects malicious schemes (javascript:, data:), traversals (..), control characters,
// internal whitespace, scheme-relative prefixes (//), userinfo, and unauthorized hosts.
func ValidateInternalMediaURL(rawURL *string) error {
	if rawURL == nil {
		return nil
	}
	u := strings.TrimSpace(*rawURL)
	if u == "" {
		return nil
	}
	if err := validateMediaURLCharsAndScheme(u); err != nil {
		return err
	}

	parsed, err := url.Parse(u)
	if err != nil {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: invalid media URL format.")
	}
	if err := validateMediaURLHost(parsed); err != nil {
		return err
	}
	return validateMediaURLPath(parsed.Path)
}

func validateMediaURLCharsAndScheme(u string) error {
	for _, r := range u {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: media URL contains invalid whitespace or control characters.")
		}
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(u, "//") || strings.Contains(lower, "javascript:") || strings.Contains(lower, "data:") || strings.Contains(lower, "..") {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: only media URLs processed by image-service are allowed.")
	}
	return nil
}

func validateMediaURLHost(parsed *url.URL) error {
	if parsed.Scheme == "" && parsed.Host == "" {
		return nil
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: unsupported media URL scheme.")
	}
	if parsed.User != nil {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: media URL must not contain user credentials.")
	}
	if !allowedMediaHosts()[strings.ToLower(parsed.Host)] {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: media URL host is not authorized.")
	}
	return nil
}

func validateMediaURLPath(rawPath string) error {
	cleanPath := path.Clean(rawPath)
	if !strings.HasPrefix(cleanPath, "/uploads/") {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: only media URLs processed by image-service are allowed.")
	}

	parts := strings.Split(strings.TrimPrefix(cleanPath, "/uploads/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: media path must include category and filename.")
	}

	validCategories := map[string]bool{
		"avatar":      true,
		"avatars":     true,
		"credentials": true,
		"word":        true,
		"sense":       true,
	}
	if !validCategories[parts[0]] {
		return NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", "RN12: media storage category is not allowed.")
	}
	return nil
}
