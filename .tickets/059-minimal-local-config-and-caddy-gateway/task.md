# 059 — Phase 1A: Minimal Local Config, Unified Dockerfile, Single .env, Caddy Gateway & Drop iOS Bloat

| Field | Value |
| :--- | :--- |
| **ID** | `059` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | DevOps & Build Maintainer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create, edit, or delete:
- Create: `Dockerfile`, `Caddyfile`, `.tickets/059-minimal-local-config-and-caddy-gateway/changelog.md`
- Edit: `docker-compose.yml`, `.env.example`, `.env` (gitignored local file — migrate `JWT_SECRET` before removing per-service `.env` files), `app/build/config.yml`, `app/Taskfile.yml`, `app/frontend/package.json`, `bun.lock` (via `bun install`), `image-service/internal/storage/storage_test.go`, `README.md` (remove deleted `README-IOS.md` link from Documentation table)
- Delete: `core-service/Dockerfile`, `realtime-service/Dockerfile`, `image-service/Dockerfile`, `core-service/.env`, `realtime-service/.env`, `image-service/.env`, `scripts/client.ps1`, `app/frontend/.env`, `app/frontend/ios/`, `app/frontend/README-IOS.md`, `.github/workflows/ios-ipa.yml`

Must not touch:
- `MOCK-ENTRY.md`, `app/frontend/src/`, `core-service/internal/`, `realtime-service/internal/`, `pkg/`, `app/*.go`, `.routing/`, `.agents/`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [go.mod](../../go.mod#L1-L5) (`go 1.25.0`)
- [docker-compose.yml](../../docker-compose.yml)
- [core-service/Dockerfile](../../core-service/Dockerfile)
- [image-service/Dockerfile](../../image-service/Dockerfile)
- [core-service/internal/config/config.go](../../core-service/internal/config/config.go)
- [realtime-service/internal/config/config.go](../../realtime-service/internal/config/config.go)
- [image-service/internal/config/config.go](../../image-service/internal/config/config.go)
- [image-service/internal/storage/storage.go](../../image-service/internal/storage/storage.go#L24-L55)
- [image-service/internal/storage/storage_test.go](../../image-service/internal/storage/storage_test.go)
- [app/build/config.yml](../../app/build/config.yml)
- [app/Taskfile.yml](../../app/Taskfile.yml)
- [app/frontend/package.json](../../app/frontend/package.json)

## Task

1. **Create Unified Root `Dockerfile` & Remove 3 Per-Service Dockerfiles:**
   - Create root `Dockerfile` using `FROM golang:1.25-alpine AS builder` and `ARG SERVICE` (supports `core-service`, `realtime-service`, `image-service`).
   - Copy `go.mod go.sum`, run `go mod download`, copy `pkg/` and `${SERVICE}/`, compile `CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/service ./${SERVICE}`.
   - Runtime stage `FROM alpine:3.21`: install `ca-certificates tzdata`, create non-root `appuser`, `mkdir -p /app/uploads && chown -R appuser:appuser /app/uploads`, `USER appuser`, copy `/bin/service` to `/app/service`, `ENTRYPOINT ["/app/service"]`.
   - Delete `core-service/Dockerfile`, `realtime-service/Dockerfile`, and `image-service/Dockerfile`.

2. **Create Minimal Root `Caddyfile`:**
   - Listen on `{$CADDY_SITE::80}` (`encode zstd gzip`):
     - `handle /api/* { reverse_proxy core-service:8000 }`
     - `handle /ws/* { reverse_proxy realtime-service:8001 }`
     - `handle /uploads/* { reverse_proxy image-service:8002 }`
     - `handle { root * /srv/frontend; try_files {path} /index.html; file_server }`

3. **Unify `docker-compose.yml` & Single Root `.env` / `.env.example`:**
   - Add `healthcheck` (`pg_isready -U ${PGUSER:-postgres} -d ${PGDATABASE:-palabrario}`) to `postgres` and `depends_on: { postgres: { condition: service_healthy } }` to `core-service`.
   - Point `core-service`, `realtime-service`, and `image-service` at root `Dockerfile` with `args: { SERVICE: ... }`.
   - Remove all `env_file: ./<service>/.env` blocks! Pass env vars explicitly from root `.env` with safe local dev defaults:
     - `core-service`: `PORT=8000`, `ENVIRONMENT=${ENVIRONMENT:-development}`, `DATABASE_URL=postgresql://${PGUSER:-postgres}:${PGPASSWORD:-postgres}@postgres:5432/${PGDATABASE:-palabrario}?sslmode=disable`, `JWT_SECRET=${JWT_SECRET:?set JWT_SECRET in root .env}`, `IMAGE_SERVICE_URL=http://image-service:8002`, `IMAGE_SERVICE_PUBLIC_URL=${PUBLIC_BASE_URL:-}`, `REALTIME_SERVICE_URL=http://realtime-service:8001`, `CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS:-}`.
     - `realtime-service`: `PORT=8001`, `ENVIRONMENT=${ENVIRONMENT:-development}`, `JWT_SECRET=${JWT_SECRET:?set JWT_SECRET in root .env}`, `CORE_SERVICE_URL=http://core-service:8000`, `CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS:-}`.
     - `image-service`: `PORT=8002`, `ENVIRONMENT=${ENVIRONMENT:-development}`, `JWT_SECRET=${JWT_SECRET:?set JWT_SECRET in root .env}`, `UPLOAD_DIR=/app/uploads`, `PUBLIC_BASE_URL=${PUBLIC_BASE_URL:-/}`, `MAX_FILE_SIZE_MB=${MAX_FILE_SIZE_MB:-5}`, `CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS:-}`.
   - Add `caddy` service (`image: caddy:2-alpine`, `restart: unless-stopped`, `ports: ["${CADDY_HTTP_PORT:-8080}:80", "${CADDY_HTTPS_PORT:-8443}:443"]`, `environment: [CADDY_SITE=${CADDY_SITE:-:80}]`, volumes `./Caddyfile:/etc/caddy/Caddyfile:ro`, `./app/frontend/dist:/srv/frontend:ro`, `caddy_data:/data`, `caddy_config:/config`, `depends_on: [core-service, realtime-service, image-service]`). Add `caddy_data:` and `caddy_config:` under top-level `volumes:`.
   - Rewrite `.env.example` into a concise (~20–30 lines) English single-file template covering all variables above (with clear comments for local dev vs Azure HTTPS production).
   - Migrate `JWT_SECRET` from existing local `core-service/.env` into root `.env` (gitignored) so local dev stays ready, then delete `core-service/.env`, `realtime-service/.env`, and `image-service/.env`.

4. **Remove Dead Scripts, Mock Trap & iOS Bloat:**
   - Delete `scripts/client.ps1`, `app/frontend/.env`, `app/frontend/ios/`, `app/frontend/README-IOS.md`, and `.github/workflows/ios-ipa.yml`.
   - Remove `"@capacitor/ios"` from `app/frontend/package.json` and run `bun install` at repo root to update `bun.lock`.
   - Remove the `app/frontend/README-IOS.md` row from `README.md`'s Documentation table (no broken links).

5. **Clean Desktop Config & Add Relative URL Storage Test:**
   - Clean `app/build/config.yml`: set real Palabrario metadata (`companyName: "Palabrario"`, `productName: "Palabrario"`, `productIdentifier: "app.palabrario.desktop"`, `description: "Pan-Hispanic Spanish dialectal dictionary, Studio, and Arena"`, `copyright: "(c) 2026 Palabrario"`, `version: "0.1.0"`) and remove unused commented `ios:` / `fileAssociations:` / `other:` template blocks while keeping `dev_mode:` intact.
   - Translate the Spanish `summary:` lines in `app/Taskfile.yml` to English.
   - Add a unit test in `image-service/internal/storage/storage_test.go` verifying `NewLocalDiskStorage(dir, "/").Save(...)` emits a relative `"/uploads/<category>/<uuid>.webp"` URL.

## Pitfalls & Non-Goals
- **Do not commit or leak `.env` contents** into `changelog.md` or any tracked file.
- **Do not delete `MOCK-ENTRY.md`** or `app/frontend/.npmrc`.
- **Verify `docker-compose.yml` syntax** (even if Docker daemon isn't running locally on Windows host, check YAML validity and ensure no `env_file:` references remain).
- **Do not modify Go application code** outside the single new unit test in `image-service/internal/storage/storage_test.go`.

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/059-minimal-local-config-and-caddy-gateway/changelog.md` (max 35 lines):
- **Files Changed / Removed:** concise list (never log secret values).
- **Verification:** exact commands + exit codes.
