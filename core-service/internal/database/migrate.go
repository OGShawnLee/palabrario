package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"palabrario/sql/migrations"
)

// RunMigrations applies all pending embedded SQL migrations using pressly/goose/v3.
//
// stdlib.OpenDBFromPool wraps the existing *pgxpool.Pool without taking ownership of
// its lifecycle; calling sqlDB.Close() releases only the database/sql wrapper and
// leaves the underlying pgxpool.Pool open for the rest of the service.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("cannot run migrations: nil pgxpool.Pool")
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		return fmt.Errorf("failed to initialize goose migration provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("failed to apply database migrations: %w", err)
	}

	if len(results) == 0 {
		log.Println("Database schema is up to date")
		return nil
	}

	for _, res := range results {
		log.Printf("Applied migration %d (%s)", res.Source.Version, res.Duration)
	}
	return nil
}
