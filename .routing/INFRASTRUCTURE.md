# Infrastructure, Testing & Deployment (`INFRASTRUCTURE.md`)

Hybrid development and deployment setup across **Windows (Host)**, **Vagrant / Docker Compose (Linux)**, **Wails v3 (Desktop)**, and **Capacitor / GitHub Actions (iOS)**.

## 1. Services & Exposed Ports

All backend containers build from repo root (`context: .`) in [`docker-compose.yml`](../docker-compose.yml) so Go multi-stage builds (`CGO_ENABLED=0`, `alpine:3.21`) share `go.mod` and `./pkg`.

| Service | Runtime | Port | Notes |
| :--- | :--- | :---: | :--- |
| **`postgres`** | PostgreSQL 17 Alpine | `5432` | Primary DB (`unaccent`, `pg_trgm`, GIN FTS, `RN06`/`RN07` triggers). Auto-initialized from [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql); persisted in `postgres_data`. |
| **`postgres-test`** | PostgreSQL 17 (`tmpfs` RAM) | `5433` | `profiles: ["test"]` ephemeral RAM DB (`palabrario_test`). Cloned per test in ~10 ms via `CREATE DATABASE ... TEMPLATE` (`core-service/internal/testutil/db.go`). |
| **`core-service`** | Go 1.24 + Chi v5 + `sqlc` | `8000` | Modular SOA monolith (`< 5 MiB` RAM). |
| **`realtime-service`** | Go 1.24 + Chi v5 + Gorilla WS | `8001` | In-memory Arena WS rooms, round timers, and batch consolidation (`< 5 MiB` RAM). |
| **`image-service`** | Go 1.24 + Chi v5 | `8002` | Multipart upload validation, EXIF stripping, NSFW filter, WebP storage (`< 5 MiB` RAM). |
| **Vite Dev / LAN** | Bun + Vite | `9245` | Wails hot-reload & LAN mobile dev (`dev:lan` binds `0.0.0.0:9245`, proxies `/api`, `/uploads`, `/ws` to `127.0.0.1`). |

## 2. Database & Testing Architecture

- **SQL Schema-First:** [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql) is canonical (tables, extensions, triggers, seed data, `setval` sync). Typed queries live in `sql/queries/*.sql` and compile to `core-service/internal/db/` via `sqlc generate` ([`sqlc.yaml`](../sqlc.yaml)).
- **Backend 80/20 Pyramid (`:5433`):** `SetupTestDB(t)` clones `palabrario_test` in RAM and drops it on `t.Cleanup()` — schema-agnostic and isolated. ~80% direct SOA/DAO tests (`internal/service/*_test.go`), ~20% Chi HTTP/middleware smoke tests (`internal/api/*_test.go`).
- **Desktop BFF & Frontend Tests:**
  - `go test -race ./...` in `app/`, `pkg/`, `realtime-service/`, `image-service/`.
  - `wails3 task check` in `app/` (regenerates Wails TS bindings $\to$ `vue-tsc --noEmit` $\to$ Vite build $\to$ `go build .`).
  - `bun test` in `app/frontend/` (runs `HTTPAdapter` unit tests in `src/api/live/http/__tests__/`).

## 3. Mobile / iOS Workflow

- **Fast LAN Testing on iPhone Safari:** Boot backend services (`:8000`–`:8002`), then run `bun run --cwd app/frontend dev:lan` (`.env.lan` sets `VITE_API_MODE=http`) and open `http://<LAN-IP>:9245`. See [`app/frontend/README-IOS.md`](../app/frontend/README-IOS.md).
- **Unsigned `Palabrario.ipa` CI:** [`.github/workflows/ios-ipa.yml`](../.github/workflows/ios-ipa.yml) builds an unsigned `.ipa` on `macos-latest` via `workflow_dispatch` (with optional `core_api_url`, `realtime_ws_url`, `image_api_url` inputs) for sideloading via Sideloadly / SideStore / AltStore.

## 4. Common Commands

| Action | Command |
| :--- | :--- |
| **Start Vagrant VM & all backend containers** | `task vm:up` then `task up:all` (or `docker compose up -d --build` locally) |
| **Rebuild `core-service` in Vagrant** | `task rebuild:core` (or `task rebuild:all`) |
| **Verify health of all 3 services** | `curl http://localhost:8000/health` (`:8001`, `:8002`) |
| **Regenerate `sqlc` Go code** | `task sqlc` (`sqlc generate`) |
| **Run full backend test cycle (RAM `:5433`)** | `task test` (`.\scripts\test.ps1`; `-KeepAlive` / `task test:up` for fast loops, `task test:down` to destroy) |
| **Run fast Go tests against live `:5433`** | `go test -race -count=1 ./core-service/...` (or `task test:fast`) |
| **Full desktop/frontend verification gate** | `task client:check` (`wails3 task check` in `app/`) |
| **Run frontend `HTTPAdapter` tests** | `bun test` (in `app/frontend/`) |
| **Run desktop dev / LAN mobile dev** | `task client:dev` / `bun run --cwd app/frontend dev:lan` |
| **Graceful shutdown** | `task down:all` + `task vm:down` (or `docker compose down`) |
