# Infrastructure, Testing & Deployment (`INFRASTRUCTURE.md`)

Minimal, single-config development and deployment setup across **Windows (Host)**, **Vagrant / Docker Compose (Linux)**, **Caddy Gateway**, **Wails v3 (Desktop)**, and **Android Capacitor / Web PWA (Mobile)**.

## 1. Unified Container Stack & Exposed Ports

All three Go services build from the **single root [`Dockerfile`](../Dockerfile)** (`FROM golang:1.25-alpine`, `ARG SERVICE`, `CGO_ENABLED=0`, `alpine:3.21`) and share **one root `.env`** (see [`.env.example`](../.env.example)) in [`docker-compose.yml`](../docker-compose.yml).

| Service | Runtime | Port | Notes |
| :--- | :--- | :---: | :--- |
| **`caddy`** | Caddy 2 Alpine | `8080` (`80`/`443` prod) | Single-origin gateway ([`Caddyfile`](../Caddyfile)): `/api/*` $\to$ `core`, `/ws/*` $\to$ `realtime`, `/uploads/*` $\to$ `image`, `/*` $\to$ static `app/frontend/dist`. Automatic Let's Encrypt HTTPS when `CADDY_SITE` is a real domain. |
| **`postgres`** | PostgreSQL 17 Alpine | `5432` | Primary DB (`unaccent`, `pg_trgm`, GIN FTS, `RN06`/`RN07` triggers) with `pg_isready` healthcheck; auto-initialized from [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql). |
| **`postgres-test`** | PostgreSQL 17 (`tmpfs` RAM) | `5433` | `profiles: ["test"]` ephemeral RAM DB (`palabrario_test`). Cloned per test in ~10 ms via `CREATE DATABASE ... TEMPLATE` (`core-service/internal/testutil/db.go`). |
| **`core-service`** | Go 1.25 + Chi v5 + `sqlc` | `8000` | Modular SOA monolith (`< 5 MiB` RAM); waits for `postgres` `service_healthy`. |
| **`realtime-service`** | Go 1.25 + Chi v5 + Gorilla WS | `8001` | In-memory Arena WS rooms, round timers, and batch consolidation (`< 5 MiB` RAM). |
| **`image-service`** | Go 1.25 + Chi v5 | `8002` | Multipart upload validation, EXIF stripping, NSFW filter, WebP storage (`PUBLIC_BASE_URL=/` emits relative `/uploads/...` behind Caddy). |
| **Vite Dev / LAN** | Bun + Vite | `9245` | Wails hot-reload & LAN dev (`dev:lan` binds `0.0.0.0:9245`, proxies `/api`, `/uploads`, `/ws` to `127.0.0.1`). |

## 2. Database & Testing Architecture

- **SQL Schema-First:** [`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql) is canonical for production (tables, extensions, triggers, static `regions` & `achievements` reference catalog, `setval` sync — zero demo accounts/words). Dev/test fixtures live in [`sql/seed_dev.sql`](../sql/seed_dev.sql) (loaded only by `postgres-test` and `ci.yml`). Typed queries in `sql/queries/*.sql` compile to `core-service/internal/db/` via `sqlc generate` ([`sqlc.yaml`](../sqlc.yaml)).
- **Backend 80/20 Pyramid (`:5433`):** `SetupTestDB(t)` clones `palabrario_test` in RAM and drops it on `t.Cleanup()`. ~80% direct SOA/DAO tests (`internal/service/*_test.go`), ~20% Chi HTTP/middleware smoke tests (`internal/api/*_test.go`).
- **Desktop BFF, Frontend & Live Smoke Tests:**
  - `go test -race ./...` in `app/`, `pkg/`, `realtime-service/`, `image-service/`.
  - `wails3 task check` in `app/` (bindings $\to$ `vue-tsc --noEmit` $\to$ Vite build $\to$ `go build .`).
  - `bun test` in `app/frontend/` (`HTTPAdapter` unit tests, 12 tests).
  - `task smoke` ([`scripts/smoke.sh`](../scripts/smoke.sh)): end-to-end check against the live Caddy gateway (`/`, word-of-the-day, sign-in, `/auth/me`).

## 3. CI/CD, Azure Deployment & Mobile Releases

- **CI ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)):** Runs on `push`/`pull_request` to `main` (`ubuntu-latest`): Go `-race` tests against `postgres:17-alpine` (`SCHEMA_FINAL.sql`), `bun test`, `vue-tsc`, `vite build`, `app/` Go BFF `-race` tests, and `docker compose build`.
- **Azure VM IaC & CD ([`infra/terraform/`](../infra/terraform/), [`.github/workflows/deploy.yml`](../.github/workflows/deploy.yml)):** Terraform provisions the Azure Ubuntu 24.04 VM, Static IP + FQDN, NSG (`22/80/443`), Docker, and `/opt/palabrario` via `cloud-init.yaml`. On `workflow_dispatch` or `v*` tag, `deploy.yml` (`environment: production`) builds `app/frontend/dist`, rsyncs to `/opt/palabrario/` (excluding `infra`), atomically renders `/opt/palabrario/.env` (`chmod 600`) from GitHub `production` Environment Secrets/Variables over SSH stdin, runs `docker compose up -d --build --remove-orphans`, and verifies live HTTPS via `scripts/smoke.sh`. Full runbook: [AZURE-DEPLOY.md](AZURE-DEPLOY.md).
- **Mobile ([`.github/workflows/mobile-release.yml`](../.github/workflows/mobile-release.yml)):** On-demand `ubuntu-latest` Android `.apk` build (`Palabrario.apk`, zero committed `android/` boilerplate); iPhone installs directly as a standalone Home Screen PWA via `manifest.webmanifest`.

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
| **Run frontend `HTTPAdapter` tests** | `bun test` (in `app/frontend/`) |
| **Run desktop dev / LAN dev** | `task client:dev` / `bun run --cwd app/frontend dev:lan` |
| **Graceful shutdown** | `task down:all` + `task vm:down` (or `docker compose down`) |
