package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"palabrario/core-service/internal/config"
)

// BootstrapProductionAdmin creates the initial active ADMIN account on an empty
// production database when BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_PASSWORD
// are configured. Non-production environments and empty credentials are no-ops.
func BootstrapProductionAdmin(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) error {
	if cfg == nil || !strings.EqualFold(cfg.Environment, "production") {
		return nil
	}

	email := strings.TrimSpace(cfg.BootstrapAdminEmail)
	password := cfg.BootstrapAdminPassword
	if email == "" && password == "" {
		return nil
	}
	if err := validateBootstrapCredentials(email, password); err != nil {
		return err
	}
	if pool == nil {
		return errors.New("bootstrap error: database pool is nil")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("bootstrap error: failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var adminExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM accounts WHERE role = 'ADMIN' AND is_active = true)`).Scan(&adminExists); err != nil {
		return fmt.Errorf("bootstrap error: failed to check existing admin account: %w", err)
	}
	if adminExists {
		return tx.Commit(ctx)
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return fmt.Errorf("bootstrap error: failed to hash admin password: %w", err)
	}

	var accountID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO accounts (email, password_hash, role, is_active)
		VALUES ($1, $2, 'ADMIN', true)
		RETURNING id_account::text
	`, email, string(hashed)).Scan(&accountID); err != nil {
		return fmt.Errorf("bootstrap error: failed to insert production admin account: %w", err)
	}

	adminName := strings.TrimSpace(cfg.BootstrapAdminName)
	if adminName == "" {
		adminName = "Palabrario Admin"
	}
	username := "admin_" + strings.ReplaceAll(accountID, "-", "")[:12]

	if _, err := tx.Exec(ctx, `
		INSERT INTO users (id_user, name, user_name, anchor_dialect)
		VALUES ($1, $2, $3, 'MX')
	`, accountID, adminName, username); err != nil {
		return fmt.Errorf("bootstrap error: failed to insert production admin user profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("bootstrap error: failed to commit transaction: %w", err)
	}

	log.Println("Bootstrapped initial production admin account")
	return nil
}

func validateBootstrapCredentials(email, password string) error {
	if email == "" || password == "" {
		return errors.New("bootstrap configuration error: BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_PASSWORD must both be set")
	}
	if !strings.Contains(email, "@") {
		return errors.New("bootstrap configuration error: BOOTSTRAP_ADMIN_EMAIL must be a valid email address")
	}
	if len(password) < 12 || len(password) > 72 {
		return fmt.Errorf("bootstrap configuration error: BOOTSTRAP_ADMIN_PASSWORD must be between 12 and 72 bytes (got %d)", len(password))
	}
	return nil
}
