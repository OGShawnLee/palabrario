# Infrastructure, Testing & Deployment (`INFRASTRUCTURE.md`)

Minimal, single-config development and deployment setup across **Windows (Host)**, **Vagrant / Docker Compose (Linux)**, **Caddy Gateway**, **Wails v3 (Desktop)**, and **Android Capacitor / Web PWA (Mobile)**.

## 1. Unified Container Stack & Exposed Ports

All three Go services build from the **single root [`Dockerfile`](../Dockerfile)** (`FROM golang:1.25-alpine`, `ARG SERVICE`, `CGO_ENABLED=0`, `alpine:3.21`) and share **one root `.env`** (see [`.env.example`](../.env.example)) in [`docker-compose.yml`](../docker-compose.yml).

| Service | Runtime | Port | Notes |
| :--- | :--- | :---: | :--- |
| **`caddy`** | Caddy 2 Alpine | `8080` (`80`/`443` prod) | Single-origin gateway ([`Caddyfile`](../Caddyfile)): `/api/*` $\to$ `core`, `/ws/*` $\to$ `realtime`, `/uploads/*` $\to$ `image`, `/*` $\to$ static `app/frontend/dist`. Automatic Let's Encrypt HTTPS when `CADDY_SITE` is a real domain. |
| **`postgres`** | PostgreSQL 17 Alpine | `5432` | Primary DB (`unaccent`, `pg_trgm`, GIN FTS, `RN06`/`RN07` triggers) with `pg_isready` healthcheck; auto-initialized from [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql). |
| **`postgres-test`** | PostgreSQL 17 (`tmpfs` RAM) | `5433` | `profiles: ["test"]` ephemeral RAM DB (`palabrario_test`). Cloned per test in ~10 ms via `CREATE DATABASE ... TEMPLATE` (`core-service/internal/testutil/db.go`). |
| **`core-service`** | Go 1.25 + Chi v5 + `sqlc` + `goose` | `8000` | Modular SOA monolith (`< 5 MiB` RAM); waits for `postgres` `service_healthy` and runs idempotent embedded `pressly/goose/v3` SQL migrations (`sql/migrations/embed.go`) on startup before admin bootstrap. |
| **`realtime-service`** | Go 1.25 + Chi v5 + Gorilla WS | `8001` | In-memory Arena WS rooms, round timers, and batch consolidation (`< 5 MiB` RAM). |
| **`image-service`** | Go 1.25 + Chi v5 | `8002` | Multipart upload validation, EXIF stripping, NSFW filter, WebP storage (`PUBLIC_BASE_URL=/` emits relative `/uploads/...` behind Caddy). |
| **Vite Dev / LAN** | Bun + Vite | `9245` | Wails hot-reload & LAN dev (`dev:lan` binds `0.0.0.0:9245`, proxies `/api`, `/uploads`, `/ws` to `127.0.0.1`). |

## 2. Database & Testing Architecture

- **SQL Schema-First + Embedded Migrations:** [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql) is canonical for fresh production DB initialization (31 tables, 16 enums, extensions, triggers, static `regions` & 12 canonical `achievements` reference catalog, `setval` sync — zero demo accounts/words). Incremental idempotent upgrades live in [`sql/migrations/`](../sql/migrations/) (`embed.go` + `002_*`, `003_*`) and run automatically via `pressly/goose/v3` (`core-service/internal/database/migrate.go`, tracked in `goose_db_version`) on every `core-service` startup. Dev/test fixtures live in [`sql/seed_dev.sql`](../sql/seed_dev.sql) (loaded only by `postgres-test` and `ci.yml`). Typed queries in `sql/queries/*.sql` compile to `core-service/internal/db/` via `sqlc generate` ([`sqlc.yaml`](../sqlc.yaml)).
- **Backend 80/20 Pyramid (`:5433`):** `SetupTestDB(t)` clones `palabrario_test` in RAM and drops it on `t.Cleanup()`. ~80% direct SOA/DAO tests (`internal/service/*_test.go`), ~20% Chi HTTP/middleware smoke tests (`internal/api/*_test.go`).
- **Desktop BFF, Frontend & Live Smoke Tests:**
  - `go test -race ./...` in `app/`, `pkg/`, `realtime-service/`, `image-service/`.
  - `wails3 task check` in `app/` (bindings $\to$ `vue-tsc --noEmit` $\to$ Vite build $\to$ `go build .`).
  - `bun test` in `app/frontend/` (73 unit tests across 10 files: `HTTPAdapter`, `WailsAdapter`, `MockAdapter` domain suites, `useAsyncResource`, and pure finite state machines).
  - `task test:e2e` (`e2e/` isolated Go `chromedp` module): 19 headless Chrome full-flow UI tests across 6 modular suites covering all 21 routes against `E2E_BASE_URL` (default `http://127.0.0.1:9245` mock preview; also runs automatically against live Caddy `:8080` in `ci.yml`).
  - `task smoke` ([`scripts/smoke.sh`](../scripts/smoke.sh)): end-to-end check against the live Caddy gateway (`/`, `/api/v1/regions`, optional auth).

## 3. CI/CD, Cloud Deployment & Mobile Releases

- Full topology, Terraform IaC (`infra/terraform/`), GitHub Actions (`ci.yml`, `deploy.yml`, `mobile-release.yml`), secrets contract, and operator runbook live in **[DEPLOYMENT.md](DEPLOYMENT.md)**.

## 4. Common Commands

| Action | Command |
| :--- | :--- |
| **Start Vagrant VM & all backend containers** | `task vm:up` then `task up:all` (or `docker compose up -d --build` locally) |
| **Rebuild services in Vagrant** | `task rebuild:core` (or `task rebuild:all`) |
| **Run live stack smoke check** | `task smoke` (default `http://localhost:8080`, or `task smoke -- https://<domain>`) |
| **Regenerate `sqlc` Go code** | `task sqlc` (`sqlc generate`) |
| **Run full backend test cycle (RAM `:5433`)** | `task test` (`.\scripts\test.ps1`; `task test:up` / `task test:down` for fast loops) |
| **Run fast Go tests against live `:5433`** | `go test -race -count=1 ./core-service/...` (or `task test:fast`) |
| **Full desktop/frontend verification gate** | `task client:check` (`wails3 task check` in `app/`) |
| **Run frontend adapter unit tests** | `task client:test` (`bun test` in `app/frontend/`) |
| **Run headless Chrome E2E (mock / live stack)** | `task test:e2e` / `task test:e2e:live` (`e2e/` against `:9245` or `:8080`) |
| **Run client (Wails / HTTP / Mock)** | `task dev:wails` / `task dev:http` / `task dev:mock` |
| **Load dev seed data into Vagrant DB** | `task seed` (`sql/seed_dev.sql`) |
| **Graceful shutdown** | `task down:all` + `task vm:down` (or `docker compose down`) |
