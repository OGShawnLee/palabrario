# 066 — Changelog

## Files Changed
- `SCHEMA_FINAL.sql` — Kept DDL, `regions`, `achievements`, and `setval` sync; removed demo accounts and sample lexical/deck rows.
- `sql/seed_dev.sql` — Created dev/test seed file with removed demo accounts, words, senses, examples, concepts, decks, and `setval` sync.
- `docker-compose.yml` — Mounted `01-schema.sql` (`SCHEMA_FINAL.sql`) and `02-seed_dev.sql` (`sql/seed_dev.sql`) on `postgres-test`; kept `postgres` clean.
- `.github/workflows/ci.yml` — Loaded both `SCHEMA_FINAL.sql` and `sql/seed_dev.sql` into `palabrario_test`.
- `.github/workflows/deploy.yml` — Guarded `BOOTSTRAP_ADMIN_*` output under `BOOTSTRAP_ADMIN_PASSWORD` check; added `rsync` excludes for repo/dev files.
- `core-service/internal/service/bootstrap.go` — Simplified `BootstrapProductionAdmin` to idempotent empty-DB initial `ADMIN` insert only.
- `core-service/internal/service/bootstrap_test.go` — Added empty-credentials production no-op case to `TestBootstrapProductionAdmin_NonProductionNoOp`.
- `scripts/smoke.sh` — Added purpose/usage header comment and switched `/api/v1/dictionary/word-of-the-day` check to `/api/v1/regions`.
- `.dockerignore` — Created root ignore allowlisting `go.mod`, `go.sum`, `pkg/`, `core-service/`, `realtime-service/`, and `image-service/`.
- `.gitignore` — Removed stale Python/FastAPI block and `/local-app-prototype`.
- `.gemini/` — Deleted obsolete legacy skills directory.
- `README.md` — Documented `scripts/smoke.sh` usage under Testing and Verification.
- `.routing/AZURE-DEPLOY.md` — Noted clean empty production DB and safe removal of `BOOTSTRAP_ADMIN_PASSWORD` after first boot.

## Verification
- `go test -race -count=1 -v -run TestBootstrapProductionAdmin ./internal/service/...` (in `core-service/`) -> exit `0` (`PASS`).
- `go build ./...` (in `core-service/`) -> exit `0`.
- `Bun.YAML.parse` on `.github/workflows/ci.yml` and `.github/workflows/deploy.yml` -> exit `0` (`yaml ok`).
- `"C:\Program Files\Git\bin\bash.exe" -n scripts/smoke.sh` -> exit `0`.
- `Select-String` hygiene checks on `SCHEMA_FINAL.sql`, `sql/seed_dev.sql`, `bootstrap.go`, `.gitignore`, `smoke.sh` -> all passed (`0` forbidden matches).
- `Test-Path .gemini` -> `False`; `(Get-Content .routing/AZURE-DEPLOY.md).Count` -> `46` (`<= 90` lines); `git log -n 1 --oneline` -> `f8a2ec0`.

## Proposals / Issues
- None.
