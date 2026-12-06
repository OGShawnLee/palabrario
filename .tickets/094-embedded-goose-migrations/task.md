# 094 — Automatic Embedded `goose` SQL Migrations in `core-service`

| Field | Value |
| :--- | :--- |
| **ID** | 094 |
| **Status** | active |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Backend Infrastructure Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `go.mod`, `go.sum` (add `github.com/pressly/goose/v3` via `go get` + `go mod tidy`)
- `sql/migrations/embed.go` (create — exports `//go:embed *.sql` `FS`)
- `sql/migrations/002_add_proposed_review_state.sql` (add `-- +goose Up`, `-- +goose NO TRANSACTION`, and `-- +goose StatementBegin`/`-- +goose StatementEnd` around PL/pgSQL `$$` functions while keeping full standalone `psql` compatibility)
- `sql/migrations/003_deck_game_and_milestones.sql` (add `-- +goose Up` header while keeping full standalone `psql` compatibility)
- `core-service/internal/database/migrate.go` (create — runs `goose` embedded migrations using `pgx/v5/stdlib.OpenDBFromPool`)
- `core-service/internal/database/migrate_test.go` (create — validates embedded FS contains `002` & `003`, parses cleanly with `goose` SQL parser without syntax errors, and tests idempotent execution when `DATABASE_URL` / `:5433` is reachable)
- `core-service/main.go` (call `database.RunMigrations(ctx, db.Pool)` right after `database.Connect` and before `service.BootstrapProductionAdmin`)
- `Dockerfile` (add `COPY sql/migrations/ ./sql/migrations/` before `go build`)
- `.tickets/094-embedded-goose-migrations/changelog.md` (create)

Must not touch:
- `SCHEMA_FINAL.sql`, `sql/queries/`, `core-service/internal/db/`, `pkg/`, `app/`, `realtime-service/`, `image-service/`, `e2e/`
- `.routing/` (Router will sync `PROGRESS.md` on acceptance)
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [core-service/main.go](../../core-service/main.go)
- [core-service/internal/database/db.go](../../core-service/internal/database/db.go) (or existing files in `core-service/internal/database/`)
- [Dockerfile](../../Dockerfile)
- [sql/migrations/002_add_proposed_review_state.sql](../../sql/migrations/002_add_proposed_review_state.sql)
- [sql/migrations/003_deck_game_and_milestones.sql](../../sql/migrations/003_deck_game_and_milestones.sql)
- [go.mod](../../go.mod)

## Task

1. **Add `pressly/goose/v3` dependency:**
   - Run `go get github.com/pressly/goose/v3@latest` at the repo root and `go mod tidy`.

2. **Create `sql/migrations/embed.go` (`package migrations`):**
   - Export `//go:embed *.sql` as `var FS embed.FS`.

3. **Annotate existing SQL migrations for `goose` (keeping 100% standalone `psql` compatibility):**
   - In [002_add_proposed_review_state.sql](../../sql/migrations/002_add_proposed_review_state.sql):
     - Add `-- +goose Up` and `-- +goose NO TRANSACTION` (required by PostgreSQL because `ALTER TYPE review_state ADD VALUE` cannot share a transaction with statements referencing the new enum value!).
     - Wrap each `CREATE OR REPLACE FUNCTION ... $$ LANGUAGE plpgsql;` block in `-- +goose StatementBegin` and `-- +goose StatementEnd` so `goose` does not split on inner semicolons.
   - In [003_deck_game_and_milestones.sql](../../sql/migrations/003_deck_game_and_milestones.sql):
     - Add `-- +goose Up` at the top.

4. **Create `core-service/internal/database/migrate.go`:**
   - Implement `RunMigrations(ctx context.Context, pool *pgxpool.Pool) error`:
     - Uses `sqlDB := stdlib.OpenDBFromPool(pool)` (with `defer sqlDB.Close()` — note: verify whether `stdlib.OpenDBFromPool` closes the underlying `pgxpool.Pool` on `sqlDB.Close()`; in `pgx/v5/stdlib`, `OpenDBFromPool` does NOT close the underlying pool, which is safe, and document this clearly).
     - Uses `goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)` (the concurrency-safe v3 provider API, avoiding global `goose.SetBaseFS` state!) and calls `provider.Up(ctx)`.
     - Logs each applied migration cleanly (`Applied migration <version> (<duration>)`) or `"Database schema is up to date"` when 0 pending migrations remain.
     - Returns any error immediately so `core-service/main.go` fails fast on broken migrations.

5. **Wire `RunMigrations` into `core-service/main.go` & `Dockerfile`:**
   - In [core-service/main.go](../../core-service/main.go), call `if err := database.RunMigrations(ctx, db.Pool); err != nil { log.Fatalf(...) }` immediately after `database.Connect(...)` and BEFORE `service.BootstrapProductionAdmin(...)`.
   - In [Dockerfile](../../Dockerfile), add `COPY sql/migrations/ ./sql/migrations/` right alongside `COPY pkg/ ./pkg/` so Docker builds for `core-service` can embed `sql/migrations/*.sql`.

6. **Write Unit Tests (`core-service/internal/database/migrate_test.go`):**
   - Verify `migrations.FS` embeds both `002_add_proposed_review_state.sql` and `003_deck_game_and_milestones.sql`.
   - Verify `goose.NewProvider(goose.DialectPostgres, nil, migrations.FS)` (or `sqlparser.ParseSQLMigration` on every embedded `.sql` file) parses every migration with zero errors and confirms `002` has `useTx == false` (`NO TRANSACTION`) and `003` parses cleanly with `useTx == true`.
   - Run `go build ./...`, `go vet ./...`, and `go test -race -v ./internal/database/...` inside `core-service/`, plus `go build ./...` on `realtime-service` and `image-service` to ensure `go.mod` changes didn't affect sibling services.

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/094-embedded-goose-migrations/changelog.md` recording all files changed and exact command outputs.
