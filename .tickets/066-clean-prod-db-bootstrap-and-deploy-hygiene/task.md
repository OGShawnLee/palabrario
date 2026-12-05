# 066 — Clean empty production DB, minimal admin bootstrap, smoke.sh fix & repo deploy hygiene

| Field | Value |
| :--- | :--- |
| **ID** | `066` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking — warm reuse from Ticket `065`) |
| **Role** | Backend & DevOps Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create, edit, or delete:
- `SCHEMA_FINAL.sql` (edit — keep DDL + `regions` + `achievements` + sequence sync; remove demo accounts, users, words, senses, examples, semantic_concepts, concept_mappings, decks, deck_items)
- `sql/seed_dev.sql` (create — move the removed dev/test seed rows + sequence sync block here verbatim)
- `docker-compose.yml` (edit — mount `SCHEMA_FINAL.sql` as `01-schema.sql:ro` and `sql/seed_dev.sql` as `02-seed_dev.sql:ro` on `postgres-test`; keep `postgres` mounting only `SCHEMA_FINAL.sql`)
- `.github/workflows/ci.yml` (edit — load both `SCHEMA_FINAL.sql` and `sql/seed_dev.sql` into `palabrario_test`)
- `.github/workflows/deploy.yml` (edit — only emit `BOOTSTRAP_ADMIN_*` lines when `BOOTSTRAP_ADMIN_PASSWORD` is non-empty; tighten `rsync` excludes)
- `core-service/internal/service/bootstrap.go` (edit — simplify to clean empty-DB first-admin insert only)
- `core-service/internal/service/bootstrap_test.go` (edit — match simplified `BootstrapProductionAdmin`)
- `scripts/smoke.sh` (edit — add concise purpose/usage header comment; replace broken `/api/v1/dictionary/word-of-the-day` with `/api/v1/regions` so empty prod DB passes `200`)
- `.dockerignore` (create — minimal root Docker ignore for Go services)
- `.gitignore` (edit — remove stale Python/FastAPI section and `/local-app-prototype`)
- `.gemini/` (delete — obsolete legacy skills folder)
- `README.md` (edit — briefly document `scripts/smoke.sh` under Verification / Deployment)
- `.routing/AZURE-DEPLOY.md` (edit — note clean empty prod DB on first boot and that removing `BOOTSTRAP_ADMIN_PASSWORD` is safe even if `BOOTSTRAP_ADMIN_EMAIL` remains in Variables)
- `.tickets/066-clean-prod-db-bootstrap-and-deploy-hygiene/changelog.md` (create)

Must not touch:
- `infra/terraform/*`, `app/`, `realtime-service/`, `image-service/`, `pkg/`, `Caddyfile`, `Vagrantfile`, `Taskfile.yml`, `scripts/loc.ps1`, `MOCK-ENTRY.md`.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [SCHEMA_FINAL.sql](../../SCHEMA_FINAL.sql#L583-L794)
- [docker-compose.yml](../../docker-compose.yml#L1-L38)
- [.github/workflows/ci.yml](../../.github/workflows/ci.yml#L37-L51)
- [.github/workflows/deploy.yml](../../.github/workflows/deploy.yml#L37-L110)
- [core-service/internal/service/bootstrap.go](../../core-service/internal/service/bootstrap.go)
- [core-service/internal/service/bootstrap_test.go](../../core-service/internal/service/bootstrap_test.go)
- [scripts/smoke.sh](../../scripts/smoke.sh)
- [.gitignore](../../.gitignore#L36-L99)
- [README.md](../../README.md)
- [.routing/AZURE-DEPLOY.md](../../.routing/AZURE-DEPLOY.md)

## Task
1. Split `SCHEMA_FINAL.sql` cleanly for a zero-demo-data production DB:
   - Keep lines 1–597 (all DDL + `regions` reference rows), lines 761–766 (`achievements` reference catalog), and lines 768–794 (dynamic `setval` sequence sync) in `SCHEMA_FINAL.sql`.
   - Move lines 599–759 (`accounts`, `users`, `words`, `senses`, `examples`, `semantic_concepts`, `concept_mappings`, `decks`, `deck_items`) plus a copy of the dynamic `setval` sequence sync block (lines 768–794) into a new file `sql/seed_dev.sql`.
2. Update `docker-compose.yml`:
   - Leave `postgres` mounting only `./SCHEMA_FINAL.sql:/docker-entrypoint-initdb.d/init.sql:ro` (production starts empty with only reference `regions` + `achievements`).
   - Update `postgres-test` volumes to:
     - `./SCHEMA_FINAL.sql:/docker-entrypoint-initdb.d/01-schema.sql:ro`
     - `./sql/seed_dev.sql:/docker-entrypoint-initdb.d/02-seed_dev.sql:ro`
3. Update `.github/workflows/ci.yml`:
   - In `Initialize test database`, run `psql -h 127.0.0.1 -p 5433 -U postgres -d palabrario_test -f SCHEMA_FINAL.sql` followed by `psql -h 127.0.0.1 -p 5433 -U postgres -d palabrario_test -f sql/seed_dev.sql`.
4. Simplify `core-service/internal/service/bootstrap.go` (target ~60–85 lines, zero demo-account logic):
   - Keep function signature `BootstrapProductionAdmin(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) error`.
   - If `cfg == nil || !strings.EqualFold(cfg.Environment, "production")`, return `nil`.
   - If both `BootstrapAdminEmail` (trimmed) and `BootstrapAdminPassword` are empty, return `nil` (no-op).
   - If either is set, validate both (`email` contains `@`, `len(password) >= 12 && len(password) <= 72`, and both must be non-empty).
   - Check `pool != nil`.
   - Inside a transaction, query `SELECT EXISTS(SELECT 1 FROM accounts WHERE role = 'ADMIN' AND is_active = true)`. If `true`, commit/return `nil` (idempotent no-op — never overwrite an existing admin).
   - Otherwise, hash `cfg.BootstrapAdminPassword` with `bcrypt.GenerateFromPassword(..., 10)`, insert into `accounts (email, password_hash, role, is_active)` returning `id_account::text`, insert matching `users (id_user, name, user_name, anchor_dialect)` (`name` defaults to `"Palabrario Admin"`, `user_name` = `"admin_" + first 12 hex chars of UUID without hyphens`, `anchor_dialect = 'MX'`), commit, and log `"Bootstrapped initial production admin account"` (never log password).
5. Update `core-service/internal/service/bootstrap_test.go`:
   - Keep `TestBootstrapProductionAdmin_NonProductionNoOp` and `TestBootstrapProductionAdmin_ValidationInProduction`, plus add a subtest/case verifying that in `production` with both `BootstrapAdminEmail` and `BootstrapAdminPassword` empty, `BootstrapProductionAdmin(ctx, nil, cfg)` returns `nil` (no-op without touching DB).
6. Update `scripts/smoke.sh`:
   - Add a concise 6–10 line header comment explaining its purpose (post-deploy HTTP smoke test for Caddy + `core-service` + PostgreSQL + optional JWT auth), default `BASE_URL`, and optional `SMOKE_EMAIL` / `SMOKE_PASSWORD` env vars.
   - Replace `GET $BASE_URL/api/v1/dictionary/word-of-the-day` with `GET $BASE_URL/api/v1/regions` (valid route in `router.go:141` that returns `200` even on an empty production DB).
7. Update `.github/workflows/deploy.yml`:
   - In `Sync repository and dist to Azure VM`, add `--exclude='.vagrant'`, `--exclude='.agents'`, `--exclude='.gemini'`, `--exclude='.routing'`, `--exclude='.github'`, `--exclude='Vagrantfile'`, `--exclude='Taskfile.yml'`, and `--exclude='scripts/loc.ps1'`.
   - In `Render production .env on Azure VM`, only emit `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`, and `BOOTSTRAP_ADMIN_NAME` inside a single `if [ -n "${BOOTSTRAP_ADMIN_PASSWORD:-}" ]; then ... fi` block so deleting `BOOTSTRAP_ADMIN_PASSWORD` in GitHub Secrets never triggers a partial-credential boot error.
8. Create root `.dockerignore`:
   - Ignore everything (`*`) and allowlist only what `Dockerfile` needs: `!go.mod`, `!go.sum`, `!pkg/`, `!pkg/**`, `!core-service/`, `!core-service/**`, `!realtime-service/`, `!realtime-service/**`, `!image-service/`, `!image-service/**` (excluding `**/*_test.go` is optional; keeping `_test.go` or excluding them is fine, just ensure `docker compose build` / `go build` succeeds cleanly).
9. Clean up repo trash:
   - Delete `.gemini/` directory completely.
   - Remove the `# Python & FastAPI (image-service)` block (lines 36–49) and `/local-app-prototype` from `.gitignore`.
10. Update `README.md` (add 1–2 concise lines mentioning `scripts/smoke.sh` / `task smoke` in plain technical prose, no emojis/slop) and `.routing/AZURE-DEPLOY.md` (note that production DB starts empty with reference `regions` + `achievements`, and that deleting `BOOTSTRAP_ADMIN_PASSWORD` after first boot is sufficient).

## Pitfalls & Non-Goals
- Do NOT remove `regions` or `achievements` from `SCHEMA_FINAL.sql` — those are static reference tables required by the application even in a clean production DB.
- Verify `SCHEMA_FINAL.sql` has zero occurrences of `palabrario.org`, `password123`, `popote`, or `Mexicanismos Indispensables`, while `sql/seed_dev.sql` preserves them all verbatim.
- Do NOT break `go test -race -count=1 ./core-service/internal/service/...` or `go build ./...`.

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/066-clean-prod-db-bootstrap-and-deploy-hygiene/changelog.md` (max ~40 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary.
- **Proposals / Issues:** any blockers or notes.
