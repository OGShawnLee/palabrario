# 063 — Changelog

## Files Changed
- Created `core-service/internal/service/bootstrap.go`: idempotent production admin bootstrap, demo account disabling, and default `password123` safety check.
- Created `core-service/internal/service/bootstrap_test.go`: unit tests for non-production no-op and production credential validation.
- Edited `core-service/internal/config/config.go` & `core-service/main.go`: added `BOOTSTRAP_ADMIN_*` config fields and wired `BootstrapProductionAdmin`.
- Edited `docker-compose.yml` & `.env.example`: added `${INTERNAL_BIND_HOST:-0.0.0.0}:` prefix on internal ports and `BOOTSTRAP_ADMIN_*` env pass-through.
- Edited `scripts/smoke.sh`: skipped demo auth smoke on non-localhost URLs unless `SMOKE_EMAIL`/`SMOKE_PASSWORD` are set.
- Created `.github/workflows/ci.yml` & `.github/workflows/deploy.yml`: CI (Go 1.25 + Postgres 17 + Bun + Docker build) and Azure VM rsync/compose deploy (excluding `.env`).
- Created `.routing/AZURE-DEPLOY.md`: Azure Student VM runbook (61 lines).

## Verification
- `cd core-service; go test -race -count=1 -v -run TestBootstrapProductionAdmin ./internal/service/...` -> exit `0` (`PASS`, 4.242s)
- `go build ./core-service/... ./realtime-service/... ./image-service/... ./pkg/...` -> exit `0`
- `bun -e "... Bun.YAML.parse ..."` on `ci.yml`, `deploy.yml`, `docker-compose.yml` -> exit `0` (`VALID YAML`)
- `& "C:\Program Files\Git\bin\bash.exe" -n scripts/smoke.sh` -> exit `0`
- `git log -n 1 --oneline` -> `c0c68ba` (unchanged)
