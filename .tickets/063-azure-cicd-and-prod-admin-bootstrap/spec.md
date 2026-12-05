# 063 — Spec: Production Admin Bootstrap, GitHub Actions CI/CD & Azure VM Runbook

- [x] `go test -race -count=1 -v -run TestBootstrapProductionAdmin ./internal/service/...` (in `core-service/`) exits with code `0`.
- [x] `go build ./core-service/... ./realtime-service/... ./image-service/... ./pkg/...` exits with code `0`.
- [x] `.github/workflows/ci.yml` and `.github/workflows/deploy.yml` exist and parse cleanly as valid YAML (`Bun.YAML.parse`).
- [x] `.github/workflows/deploy.yml` contains `--exclude='.env'` (or `--exclude .env`) and invokes `scripts/smoke.sh`.
- [x] `docker-compose.yml` passes YAML parse, uses `${INTERNAL_BIND_HOST:-0.0.0.0}` on internal ports, and passes `BOOTSTRAP_ADMIN_EMAIL` / `BOOTSTRAP_ADMIN_PASSWORD` to `core-service`.
- [x] `scripts/smoke.sh` passes `bash -n scripts/smoke.sh` (`0`) and skips demo login on non-localhost URLs when `SMOKE_EMAIL` is unset.
- [x] `.routing/AZURE-DEPLOY.md` exists (<= 90 lines) with exact NSG ports (`22`, `80`, `443`), DNS label, `/opt/palabrario/.env` (`chmod 600`), and 4 GitHub Secrets.
- [x] `git log -n 1 --oneline` is unchanged (`c0c68ba`, no unauthorized commits) and `.tickets/063-azure-cicd-and-prod-admin-bootstrap/changelog.md` exists (<= 40 lines).
