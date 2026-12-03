# 059 — Spec: Minimal Local Config, Unified Dockerfile, Single .env, Caddy Gateway & Drop iOS Bloat

- [x] Root `Dockerfile` exists with `FROM golang:1.25-alpine` and `ARG SERVICE`, and none of `core-service/Dockerfile`, `realtime-service/Dockerfile`, or `image-service/Dockerfile` exist.
- [x] Root `Caddyfile` exists and routes `/api/*`, `/ws/*`, `/uploads/*`, and static `/srv/frontend` with `{$CADDY_SITE::80}`.
- [x] `docker-compose.yml` defines `caddy`, adds `postgres` `healthcheck`, contains `0` `env_file:` directives, and references root `Dockerfile`.
- [x] `.env.example` is <= 35 lines in English and documents `JWT_SECRET`, `PUBLIC_BASE_URL`, `CORS_ALLOWED_ORIGINS`, `CADDY_SITE`, `CADDY_HTTP_PORT`, `CADDY_HTTPS_PORT`.
- [x] None of `core-service/.env`, `realtime-service/.env`, `image-service/.env`, `scripts/client.ps1`, `app/frontend/.env`, `app/frontend/ios`, `app/frontend/README-IOS.md`, or `.github/workflows/ios-ipa.yml` exist on disk.
- [x] `app/frontend/package.json` does not contain `@capacitor/ios`, and `bun install --frozen-lockfile` exits with code `0`.
- [x] `app/build/config.yml` contains `0` occurrences of `My Company` or `A program that does X`, and `app/Taskfile.yml` `summary:` strings are in English.
- [x] `README.md` has `0` broken relative links (no `README-IOS.md` reference).
- [x] `go test -race -count=1 ./...` in `image-service/` exits with code `0` (including relative `PUBLIC_BASE_URL="/"` test).
- [x] `bun test` (in `app/frontend/`) and `wails3 task check` (in `app/`) both exit with code `0`.
- [x] `git log -n 1 --oneline` is unchanged (`834e878`, no unauthorized commits) and `.tickets/059-minimal-local-config-and-caddy-gateway/changelog.md` exists (<= 40 lines, zero secret values).
