# 063 — Phase 2A: Production Admin Bootstrap, GitHub Actions CI/CD & Azure VM Runbook

| Field | Value |
| :--- | :--- |
| **ID** | `063` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Backend & DevOps Engineer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- Create: `core-service/internal/service/bootstrap.go`, `core-service/internal/service/bootstrap_test.go`, `.github/workflows/ci.yml`, `.github/workflows/deploy.yml`, `.routing/AZURE-DEPLOY.md`, `.tickets/063-azure-cicd-and-prod-admin-bootstrap/changelog.md`
- Edit: `core-service/internal/config/config.go`, `core-service/main.go`, `docker-compose.yml`, `.env.example`, `scripts/smoke.sh`

Must not touch:
- `SCHEMA_FINAL.sql`, `app/frontend/`, `realtime-service/`, `image-service/`, `pkg/`, `.agents/`, `MOCK-ENTRY.md`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [core-service/internal/config/config.go](../../core-service/internal/config/config.go)
- [core-service/main.go](../../core-service/main.go)
- [SCHEMA_FINAL.sql](../../SCHEMA_FINAL.sql#L599-L611) (seeded demo account UUIDs & emails)
- [docker-compose.yml](../../docker-compose.yml)
- [.env.example](../../.env.example)
- [scripts/smoke.sh](../../scripts/smoke.sh)
- [Dockerfile](../../Dockerfile)
- [Caddyfile](../../Caddyfile)

## Task

1. **Idempotent Production Admin Bootstrap (`core-service/`):**
   - In `core-service/internal/config/config.go`: add optional fields `BootstrapAdminEmail`, `BootstrapAdminPassword`, `BootstrapAdminName` read from `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`, `BOOTSTRAP_ADMIN_NAME` (default `"Palabrario Admin"`).
   - Create `core-service/internal/service/bootstrap.go` exporting `BootstrapProductionAdmin(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) error`:
     - If `!strings.EqualFold(cfg.Environment, "production")`: return `nil` immediately (local dev & `:5433` tests stay 100% untouched!).
     - Inside a transaction:
       1. Disable seeded demo non-admin accounts (`silas@palabrario.org`, `gael@palabrario.org`): `UPDATE accounts SET is_active = false, token_version = token_version + 1 WHERE LOWER(email) IN ('silas@palabrario.org', 'gael@palabrario.org') AND is_active = true`.
       2. If `cfg.BootstrapAdminEmail != ""` and `cfg.BootstrapAdminPassword != ""`:
          - Validate password length `>= 12` and `<= 72` bytes (bcrypt limit) and email contains `@`.
          - Check if an active `ADMIN` with `LOWER(email) = LOWER($1)` already exists and does NOT match `"password123"` $\to$ if so, commit and return `nil` (idempotent!).
          - Otherwise hash `cfg.BootstrapAdminPassword` with `bcrypt.GenerateFromPassword(..., 10)`:
            - If the seeded `admin@palabrario.org` row (`b1111111-0000-0000-0000-000000000001`) exists, update its `email`, `password_hash`, `is_active = true`, `token_version = token_version + 1` (preserving curated dictionary/deck FKs) and update its `users.name` if `BootstrapAdminName` is set.
            - Else insert a new `ADMIN` row in `accounts` + `users` (`anchor_dialect = 'MX'`).
          - Log `"Bootstrapped production admin account"` (NEVER log the password!).
       3. Safety check (runs even when bootstrap env vars are unset): query `password_hash` for active `admin@palabrario.org`; if it exists and `bcrypt.CompareHashAndPassword([]byte(hash), []byte("password123")) == nil`, return a fatal security error (`"security error: default demo admin@palabrario.org still uses password123 in production; set BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_PASSWORD"`).
   - Wire `service.BootstrapProductionAdmin(ctx, db.Pool, cfg)` in `core-service/main.go` right after `database.Connect`.
   - Add unit tests in `core-service/internal/service/bootstrap_test.go` covering:
     - Non-production environment is a no-op (`nil` pool safe!).
     - Password length validation (`< 12` or `> 72` bytes rejected) and invalid email rejected in production.

2. **Harden `docker-compose.yml`, `.env.example` & `scripts/smoke.sh`:**
   - In `docker-compose.yml`:
     - Prefix internal host port mappings (`postgres`, `core-service`, `realtime-service`, `image-service`) with `${INTERNAL_BIND_HOST:-0.0.0.0}:` (keeps Vagrant unchanged on `0.0.0.0`, while Azure sets `INTERNAL_BIND_HOST=127.0.0.1`).
     - Pass `BOOTSTRAP_ADMIN_EMAIL: ${BOOTSTRAP_ADMIN_EMAIL:-}`, `BOOTSTRAP_ADMIN_PASSWORD: ${BOOTSTRAP_ADMIN_PASSWORD:-}`, `BOOTSTRAP_ADMIN_NAME: ${BOOTSTRAP_ADMIN_NAME:-}` to `core-service`.
   - In `.env.example`: document `INTERNAL_BIND_HOST=0.0.0.0` (Azure: `127.0.0.1`) and optional `BOOTSTRAP_ADMIN_EMAIL` / `BOOTSTRAP_ADMIN_PASSWORD` (keep total `<= 40` lines).
   - In `scripts/smoke.sh`:
     - Always check `GET $BASE_URL/` (`200`) and `GET $BASE_URL/api/v1/dictionary/word-of-the-day` (`200`).
     - Run `POST /api/v1/auth/sign-in` + `GET /api/v1/auth/me` when `SMOKE_EMAIL` & `SMOKE_PASSWORD` are set, OR when `$BASE_URL` starts with `http://localhost` or `http://127.0.0.1` (using `gael@palabrario.org` / `password123` locally). On production URLs without `SMOKE_EMAIL`, skip the demo login cleanly with `SKIP: auth smoke (set SMOKE_EMAIL/SMOKE_PASSWORD to test)`.

3. **Create `.github/workflows/ci.yml` (`push` & `pull_request` on `ubuntu-latest`):**
   - **Job 1 (`backend`):** `services: postgres: image: postgres:17-alpine` (`POSTGRES_USER=postgres`, `POSTGRES_PASSWORD=postgres`, `POSTGRES_DB=postgres`, port `5433:5432`, `pg_isready` healthcheck). Install `postgresql-client`, run `createdb -h 127.0.0.1 -p 5433 -U postgres palabrario_test && psql -h 127.0.0.1 -p 5433 -U postgres -d palabrario_test -f SCHEMA_FINAL.sql`, then run `go vet ./pkg/... ./core-service/... ./realtime-service/... ./image-service/...` and `TEST_DATABASE_URL="postgresql://postgres:postgres@127.0.0.1:5433/postgres?sslmode=disable" go test -race -count=1 ./pkg/... ./core-service/... ./realtime-service/... ./image-service/...`.
   - **Job 2 (`frontend-and-bff`):** Setup Bun (`oven-sh/setup-bun@v2`) + Go `1.25` (`actions/setup-go@v5`), run `bun install --frozen-lockfile`, `bun test` (in `app/frontend`), `bun run --cwd app/frontend type-check`, `bun run --cwd app/frontend build`, and `go test -race -count=1 ./...` (in `app`).
   - **Job 3 (`docker-build`):** Run `JWT_SECRET=ci-placeholder-secret-at-least-32-chars docker compose build` to verify root `Dockerfile` builds all 3 Go services cleanly.

4. **Create `.github/workflows/deploy.yml` (`workflow_dispatch`, plus `push` on `v*` tags):**
   - Runs on `ubuntu-latest`:
     1. Setup Bun, `bun install --frozen-lockfile`, `VITE_API_MODE=http bun run --cwd app/frontend build`.
     2. Configure SSH key from `secrets.AZURE_SSH_KEY` (`chmod 600`), add host key via `ssh-keyscan` for `secrets.AZURE_HOST`.
     3. `rsync -az --delete --exclude='.git' --exclude='.env' --exclude='node_modules' --exclude='.tickets' --exclude='.LEARNING.md' --exclude='MOCK-ENTRY.md' ./ "${{ secrets.AZURE_USER }}@${{ secrets.AZURE_HOST }}:/opt/palabrario/"` (syncs code + built `app/frontend/dist`, never overwrites `/opt/palabrario/.env`!).
     4. SSH into VM: `cd /opt/palabrario && docker compose up -d --build --remove-orphans`.
     5. Wait 5s, then run `bash scripts/smoke.sh "${{ secrets.APP_URL }}"` to verify live HTTPS deployment.

5. **Create `.routing/AZURE-DEPLOY.md` (~60–80 lines):**
   - Concise step-by-step runbook: SSH keygen, Azure Student Ubuntu 24.04 VM (`Standard_B1ms` / `Standard_B2s`), NSG ports (`22`, `80`, `443`), Static Public IP + free Azure DNS label (`palabrario.<region>.cloudapp.azure.com`), Docker install, copy-paste `/opt/palabrario/.env` (`chmod 600`, `INTERNAL_BIND_HOST=127.0.0.1`, `BOOTSTRAP_ADMIN_*`), 4 GitHub Secrets (`AZURE_HOST`, `AZURE_USER`, `AZURE_SSH_KEY`, `APP_URL`), and removing `BOOTSTRAP_ADMIN_PASSWORD` after first boot.

## Pitfalls & Non-Goals
- **Never log `BOOTSTRAP_ADMIN_PASSWORD`** in Go logs or CI output.
- **Keep `ci.yml` Go version at `1.25`** matching `go.mod` (`1.25.0`).
- **Keep `deploy.yml` strictly excluding `.env`** in `rsync` so `/opt/palabrario/.env` on Azure is never deleted or overwritten.
- **Do not run `git commit`, `git push`, or `git merge`.**

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/063-azure-cicd-and-prod-admin-bootstrap/changelog.md` (max 35 lines):
- **Files Changed:** concise list.
- **Verification:** exact commands + exit codes.
