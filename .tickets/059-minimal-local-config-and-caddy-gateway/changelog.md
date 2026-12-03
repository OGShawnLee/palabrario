# 059 — Changelog

## Files Changed / Removed
- **Created:** `Dockerfile` (unified Go 1.25 multi-stage build via `ARG SERVICE`), `Caddyfile` (gateway routing `/api/*`, `/ws/*`, `/uploads/*`, `/srv/frontend`).
- **Edited:**
  - `docker-compose.yml`: unified builds to root `Dockerfile`, removed `env_file:`, added `postgres` `healthcheck` and `caddy` service + `caddy_data`/`caddy_config` volumes.
  - `.env.example`: concise 28-line English template documenting unified env vars.
  - `.env` (gitignored): migrated `JWT_SECRET` from `core-service/.env`.
  - `app/frontend/package.json` & `bun.lock`: removed `@capacitor/ios` and ran `bun install`.
  - `README.md`: removed deleted `app/frontend/README-IOS.md` link.
  - `app/build/config.yml`: set Palabrario metadata and removed template boilerplate.
  - `app/Taskfile.yml`: translated `summary:` lines to English.
  - `image-service/internal/storage/storage_test.go`: added `TestLocalDiskStorageRelativeBaseURL`.
- **Deleted:** `core-service/Dockerfile`, `realtime-service/Dockerfile`, `image-service/Dockerfile`, `core-service/.env`, `realtime-service/.env`, `image-service/.env`, `scripts/client.ps1`, `app/frontend/.env`, `app/frontend/ios/`, `app/frontend/README-IOS.md`, `.github/workflows/ios-ipa.yml`.

## Verification
- `bun install --frozen-lockfile` -> exit `0`
- `go test -race -count=1 ./...` (in `image-service/`) -> exit `0` (all 6 packages passed)
- `bun test` (in `app/frontend/`) -> exit `0` (9 pass, 0 fail)
- `wails3 task check` (in `app/`) -> exit `0` (bindings, `vue-tsc`, `vite build`, `go build .`)
- `Bun.YAML.parse` on `docker-compose.yml` -> exit `0` (`docker` CLI unavailable on Windows host)
- `git log -n 1 --oneline` -> `834e878` (unchanged)
