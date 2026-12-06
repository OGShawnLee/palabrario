# 094 — Verification Spec

Every check below must pass with exit code `0` before the Router accepts Ticket `094`.

1. **Go Module & Multi-Service Build:**
   - `go build ./...` and `go vet ./...` exit `0` inside `core-service/`.
   - `go build ./...` exits `0` inside `realtime-service/` and `image-service/`.

2. **Embedded Migration Parser & Unit Tests:**
   - `go test -race -v ./internal/database/...` inside `core-service/` exits `0` and proves:
     - `sql/migrations/embed.go` embeds `002_add_proposed_review_state.sql` and `003_deck_game_and_milestones.sql`.
     - `goose` parses every embedded SQL file with zero errors (`002` with `NO TRANSACTION` + `StatementBegin`/`StatementEnd`, `003` transactional).

3. **Startup Wiring & Docker Context:**
   - `core-service/main.go` invokes `database.RunMigrations(ctx, db.Pool)` after `database.Connect` and before `service.BootstrapProductionAdmin`.
   - `Dockerfile` includes `COPY sql/migrations/ ./sql/migrations/` before `go build`.

4. **Scope Integrity:**
   - No edits in `SCHEMA_FINAL.sql`, `sql/queries/`, `core-service/internal/db/`, `pkg/`, `app/`, `realtime-service/`, `image-service/`, `e2e/`, or `.routing/`.
   - `.tickets/094-embedded-goose-migrations/changelog.md` exists and documents all changes and verification outputs.
