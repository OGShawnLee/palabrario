package service

import (
	"context"
	"strings"
	"testing"

	"palabrario/core-service/internal/config"
)

func TestBootstrapProductionAdmin_NonProductionNoOp(t *testing.T) {
	envs := []string{"", "development", "staging", "test"}
	for _, env := range envs {
		cfg := &config.Config{
			Environment:            env,
			BootstrapAdminEmail:    "invalid-email",
			BootstrapAdminPassword: "short",
		}
		if err := BootstrapProductionAdmin(context.Background(), nil, cfg); err != nil {
			t.Fatalf("expected non-production env %q to be a no-op with nil pool, got error: %v", env, err)
		}
	}

	if err := BootstrapProductionAdmin(context.Background(), nil, nil); err != nil {
		t.Fatalf("expected nil config to be a no-op, got error: %v", err)
	}

	emptyProdCfg := &config.Config{
		Environment:            "production",
		BootstrapAdminEmail:    "   ",
		BootstrapAdminPassword: "",
	}
	if err := BootstrapProductionAdmin(context.Background(), nil, emptyProdCfg); err != nil {
		t.Fatalf("expected production with empty bootstrap credentials to be a no-op with nil pool, got error: %v", err)
	}
}

func TestBootstrapProductionAdmin_ValidationInProduction(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  string
	}{
		{
			name:     "invalid email without at sign",
			email:    "admin.palabrario.org",
			password: "valid-long-password-123",
			wantErr:  "BOOTSTRAP_ADMIN_EMAIL",
		},
		{
			name:     "password shorter than 12 bytes",
			email:    "admin@palabrario.org",
			password: "too-short11",
			wantErr:  "between 12 and 72 bytes",
		},
		{
			name:     "password longer than 72 bytes",
			email:    "admin@palabrario.org",
			password: strings.Repeat("a", 73),
			wantErr:  "between 12 and 72 bytes",
		},
		{
			name:     "email set without password",
			email:    "admin@palabrario.org",
			password: "",
			wantErr:  "must both be set",
		},
		{
			name:     "password set without email",
			email:    "",
			password: "valid-long-password-123",
			wantErr:  "must both be set",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{
				Environment:            "production",
				BootstrapAdminEmail:    tc.email,
				BootstrapAdminPassword: tc.password,
			}
			err := BootstrapProductionAdmin(context.Background(), nil, cfg)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}
