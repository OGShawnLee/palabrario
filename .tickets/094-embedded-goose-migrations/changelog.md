# 094 — Changelog

## Summary of Changes

- **Added `github.com/pressly/goose/v3` (`v3.30.2`)** to [go.mod](../../go.mod) / [go.sum](../../go.sum) (and workspace [go.work.sum](../../go.work.sum)).
- **Created [sql/migrations/embed.go](../../sql/migrations/embed.go)** (`package migrations`): exports `//go:embed *.sql` as `var FS embed.FS`.
- **Annotated [sql/migrations/002_add_proposed_review_state.sql](../../sql/migrations/002_add_proposed_review_state.sql)**:
  - Added `-- +goose Up` and `-- +goose NO TRANSACTION` so `ALTER TYPE review_state ADD VALUE` executes outside a transaction block.
  - Wrapped `fn_prevent_self_approval` and `fn_check_sense_approvals` in `-- +goose StatementBegin` / `-- +goose StatementEnd` while preserving standalone `psql` compatibility.
- **Annotated [sql/migrations/003_deck_game_and_milestones.sql](../../sql/migrations/003_deck_game_and_milestones.sql)**:
  - Added `-- +goose Up` header while preserving standalone `psql` compatibility.
- **Created [core-service/internal/database/migrate.go](../../core-service/internal/database/migrate.go)**:
  - Implemented `RunMigrations(ctx context.Context, pool *pgxpool.Pool) error` using `stdlib.OpenDBFromPool(pool)` (documenting that `sqlDB.Close()` does not close the underlying `*pgxpool.Pool`) and `goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)`.
  - Logs each applied migration (`Applied migration <version> (<duration>)`) or `"Database schema is up to date"` when no pending migrations remain.
- **Created [core-service/internal/database/migrate_test.go](../../core-service/internal/database/migrate_test.go)**:
  - `TestEmbeddedMigrationsExist`: verifies `migrations.FS` embeds `002_add_proposed_review_state.sql` and `003_deck_game_and_milestones.sql`, and `goose.NewProvider` discovers versions `2` and `3`.
  - `TestEmbeddedMigrationsParseAndTxSemantics`: runs `provider.Up(ctx)` against an in-memory `database/sql/driver` stub to verify `goose` parses both files with zero errors, executes `002` outside a transaction with 3 intact statements (`ALTER TYPE` + 2 `StatementBegin`/`StatementEnd` PL/pgSQL functions), and executes `003` inside a single transaction.
  - `TestRunMigrationsIdempotentLiveDB`: optional live PostgreSQL idempotency check when `DATABASE_URL` is set (skipped when unset).
- **Wired [core-service/main.go](../../core-service/main.go)**:
  - Calls `database.RunMigrations(ctx, db.Pool)` immediately after `database.Connect` and before `service.BootstrapProductionAdmin`.
- **Updated [Dockerfile](../../Dockerfile)**:
  - Added `COPY sql/migrations/ ./sql/migrations/` alongside `COPY pkg/ ./pkg/` prior to `go build`.

## Verification Outputs

1. **`core-service/` (`go build ./...`, `go vet ./...`, `go test -race -v ./internal/database/...`)** — Exit code `0`:
```text
=== RUN   TestEmbeddedMigrationsExist
--- PASS: TestEmbeddedMigrationsExist (0.00s)
=== RUN   TestEmbeddedMigrationsParseAndTxSemantics
--- PASS: TestEmbeddedMigrationsParseAndTxSemantics (0.00s)
=== RUN   TestRunMigrationsIdempotentLiveDB
    migrate_test.go:172: DATABASE_URL not set; skipping live PostgreSQL migration idempotency test
--- SKIP: TestRunMigrationsIdempotentLiveDB (0.00s)
PASS
ok  	palabrario/core-service/internal/database	4.024s
```

2. **`realtime-service/` and `image-service/` (`go build ./...`)** — Exit code `0` (no errors).

3. **Scope Integrity (`git status --short`)**:
   - No edits in `SCHEMA_FINAL.sql`, `sql/queries/`, `core-service/internal/db/`, `pkg/`, `app/`, `realtime-service/`, `image-service/`, `e2e/`, or `.routing/`.
