# 068 — Unify Dev/Mock Demo Accounts & Wire Full-Stack Docker E2E Integration Suite

| Field | Value |
| :--- | :--- |
| **ID** | `068` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking — warm reuse #3 from Ticket `067`) |
| **Role** | Full-Stack QA & CI Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `app/frontend/src/api/mock/fixtures/user.fixture.ts` (unify `MOCK_LEARNER_EMAIL` $\to$ `gael@palabrario.org`, `MOCK_EDITOR_EMAIL` $\to$ `silas@palabrario.org`, `MOCK_SUSPENDED_EMAIL` $\to$ `suspended@palabrario.org`)
- `app/frontend/src/api/mock/fixtures/governance.fixture.ts` (unify `MOCK_ADMIN_EMAIL` $\to$ `admin@palabrario.org` and `user_email: "silas@palabrario.org"`)
- `e2e/e2e_test.go` (use unified `gael@palabrario.org`, `silas@palabrario.org`, `admin@palabrario.org`, `password123` — with optional `E2E_LEARNER_EMAIL`/`E2E_EDITOR_EMAIL`/`E2E_ADMIN_EMAIL`/`E2E_PASSWORD` env overrides — and ensure all 6 journeys work against both `mock` preview and live Docker Compose Caddy `:8080`)
- `.github/workflows/ci.yml` (replace the build-only `docker-build` job with a `fullstack-e2e` job that builds `app/frontend` in `http` mode, boots `docker compose up -d --build`, seeds `sql/seed_dev.sql` into `postgres`, runs `scripts/smoke.sh http://127.0.0.1:8080`, runs `e2e/` against `http://127.0.0.1:8080`, dumps `docker compose logs` on failure, and tears down with `docker compose down -v`)
- `Taskfile.yml` (add `test:e2e:live` task running `e2e/` against `E2E_BASE_URL=http://127.0.0.1:8080`)
- `README.md` (remove separate `aprendiz@palabrario.app`/`editora@palabrario.app` note; state both local Postgres and `MockAdapter` share `admin@palabrario.org`, `silas@palabrario.org`, `gael@palabrario.org`)
- `.tickets/068-unify-demo-accounts-and-fullstack-e2e/changelog.md` (create)

Must not touch:
- Root `go.mod`, `go.sum`, `SCHEMA_FINAL.sql`, `docker-compose.yml`, `Caddyfile`, `infra/`, `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/frontend/uno.config.ts`, `MOCK-ENTRY.md`.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [app/frontend/src/api/mock/fixtures/user.fixture.ts](../../app/frontend/src/api/mock/fixtures/user.fixture.ts#L1-L35)
- [app/frontend/src/api/mock/fixtures/governance.fixture.ts](../../app/frontend/src/api/mock/fixtures/governance.fixture.ts#L1-L30)
- [e2e/e2e_test.go](../../e2e/e2e_test.go)
- [.github/workflows/ci.yml](../../.github/workflows/ci.yml#L80-L123)
- [Taskfile.yml](../../Taskfile.yml)
- [README.md](../../README.md#L99-L115)

## Task
1. **Unify Mock Accounts to Match `sql/seed_dev.sql`:**
   - In `app/frontend/src/api/mock/fixtures/user.fixture.ts`: set `MOCK_LEARNER_EMAIL = "gael@palabrario.org"`, `MOCK_EDITOR_EMAIL = "silas@palabrario.org"`, `MOCK_SUSPENDED_EMAIL = "suspended@palabrario.org"`.
   - In `app/frontend/src/api/mock/fixtures/governance.fixture.ts`: set `MOCK_ADMIN_EMAIL = "admin@palabrario.org"` and update line 286 `user_email` to `"silas@palabrario.org"`.
   - Update `README.md` lines 99–112 so it states that both local PostgreSQL (`sql/seed_dev.sql` via `task seed`) and offline `MockAdapter` (`task dev:mock`) use the exact same 3 demo accounts (`admin@palabrario.org`, `silas@palabrario.org`, `gael@palabrario.org`, password `password123`).
2. **Update `e2e/e2e_test.go` for Dual-Mode (Mock + Full-Stack Live):**
   - Replace hardcoded `aprendiz@palabrario.app`, `editora@palabrario.app`, `admin@palabrario.app` with `envOr("E2E_LEARNER_EMAIL", "gael@palabrario.org")`, `envOr("E2E_EDITOR_EMAIL", "silas@palabrario.org")`, `envOr("E2E_ADMIN_EMAIL", "admin@palabrario.org")`, and `envOr("E2E_PASSWORD", "password123")`.
   - Ensure `TestE2E_PublicDiscoveryAndSearch` handles case-insensitive lemma matching (`guagua` vs `Guagua` — in real PostgreSQL `words.lemma` is lowercase `guagua` while mock may capitalize `Guagua`; check `strings.Contains(strings.ToLower(bodyText), "guagua")` or a case-insensitive helper `waitForBodyTextFold` so the test passes on BOTH mock and real PostgreSQL!).
   - Verify `TestE2E_StudioCreateDeck` cleans up or uses a unique deck title (`fmt.Sprintf("E2E Cono Sur Deck %d", time.Now().Unix())`) so repeated runs against a live persistent DB never collide.
3. **Wire Full-Stack E2E Job in `.github/workflows/ci.yml`:**
   - Replace `docker-build` with `fullstack-e2e` (`ubuntu-latest`):
     - Checkout, setup Bun + Go `1.25`, `bun install --frozen-lockfile`.
     - Build frontend in HTTP mode (`VITE_API_MODE: http`, `bun run --cwd app/frontend build`).
     - Start full stack with `ENVIRONMENT=development`, `JWT_SECRET=ci-placeholder-secret-at-least-32-chars`, `PGUSER=postgres`, `PGPASSWORD=postgres`, `PGDATABASE=palabrario`, `PUBLIC_BASE_URL=/`, `CADDY_SITE=:80`, `CADDY_HTTP_PORT=8080`, `CADDY_HTTPS_PORT=8443`, `INTERNAL_BIND_HOST=0.0.0.0`: `docker compose up -d --build`.
     - Wait until `http://127.0.0.1:8080/api/v1/regions` returns `200` (up to 60s).
     - Seed dev fixtures: `docker compose exec -T postgres psql -U postgres -d palabrario < sql/seed_dev.sql`.
     - Run `bash scripts/smoke.sh http://127.0.0.1:8080`.
     - Run `go test -v -count=1 ./...` in `e2e/` with `E2E_BASE_URL=http://127.0.0.1:8080` and `GOWORK=off`.
     - Add an `if: failure()` step to print `docker compose logs --tail=100`, and an `if: always()` step to run `docker compose down -v`.
4. **Add `test:e2e:live` to `Taskfile.yml`:**
   - Add `test:e2e:live` (`dir: e2e`, `env: { GOWORK: 'off', E2E_BASE_URL: 'http://127.0.0.1:8080' }`, `cmds: ['go test -v -count=1 ./...']`).
5. **Run Verification:**
   - Run `bun test` (in `app/frontend/`), `wails3 task check` (in `app/`), and `e2e/` against mock preview (`http://127.0.0.1:9245`) to confirm all 6 journeys pass with the unified `@palabrario.org` accounts!

## Pitfalls & Non-Goals
- Do NOT touch `SCHEMA_FINAL.sql` or `docker-compose.yml`.
- Watch out for case sensitivity on `guagua` vs `Guagua` between `sql/seed_dev.sql` and `MockAdapter` — use case-insensitive matching in `e2e_test.go`.
- Ensure zero occurrences of `palabrario.app` remain anywhere in `app/frontend/src/api/mock/`, `e2e/`, or `README.md`.

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/068-unify-demo-accounts-and-fullstack-e2e/changelog.md` (max ~35 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary.
