# 066 — Acceptance Spec

## Clean Production DB Split
- [x] `SCHEMA_FINAL.sql` contains `INSERT INTO regions` and `INSERT INTO achievements`, and has **0 matches** for `palabrario\.org|password123|popote|Mexicanismos Indispensables`.
- [x] `sql/seed_dev.sql` exists and contains `admin@palabrario.org`, `silas@palabrario.org`, `gael@palabrario.org`, `INSERT INTO words`, `INSERT INTO decks`, and the dynamic `setval` sequence sync block.
- [x] `docker-compose.yml` mounts only `SCHEMA_FINAL.sql` on `postgres`, and mounts both `01-schema.sql` (`SCHEMA_FINAL.sql`) and `02-seed_dev.sql` (`sql/seed_dev.sql`) on `postgres-test`.
- [x] `.github/workflows/ci.yml` loads both `SCHEMA_FINAL.sql` and `sql/seed_dev.sql` into `palabrario_test`, and parses as valid YAML (`Bun.YAML.parse` exits `0`).

## Minimal Admin Bootstrap & Tests
- [x] `core-service/internal/service/bootstrap.go` has **0 matches** for `silas@palabrario.org|gael@palabrario.org|password123|seededAdminAccountID`.
- [x] `go test -race -count=1 -v -run TestBootstrapProductionAdmin ./internal/service/...` (in `core-service/`) exits `0`.
- [x] `go build ./...` (in `core-service/`) exits `0`.

## Smoke Script, Deploy Hygiene & Trash Removal
- [x] `scripts/smoke.sh` passes `bash -n scripts/smoke.sh` (exit `0`), has a header comment explaining purpose/usage, and queries `/api/v1/regions` (0 matches for `/api/v1/dictionary/word-of-the-day`).
- [x] `.github/workflows/deploy.yml` parses as valid YAML (`Bun.YAML.parse` exits `0`), guards all `BOOTSTRAP_ADMIN_*` output lines inside `if [ -n "${BOOTSTRAP_ADMIN_PASSWORD:-}" ]`, and excludes `.vagrant`, `.agents`, `.gemini`, `.routing`, `.github`, `Vagrantfile`, `Taskfile.yml`, and `scripts/loc.ps1` in `rsync`.
- [x] `.dockerignore` exists at repo root and allows `go.mod`, `go.sum`, `pkg/`, `core-service/`, `realtime-service/`, and `image-service/`.
- [x] `.gemini/` does not exist; `.gitignore` has 0 matches for `FastAPI|local-app-prototype`.
- [x] `README.md` mentions `scripts/smoke.sh` and `.routing/AZURE-DEPLOY.md` is `<= 90` lines.
- [x] `git log -n 1 --oneline` HEAD is unchanged (`f8a2ec0`), and `.tickets/066-clean-prod-db-bootstrap-and-deploy-hygiene/changelog.md` exists.
