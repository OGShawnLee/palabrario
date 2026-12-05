# 069 Changelog — Portable Wails Windows `.exe` CI Release & Unified `PUBLIC_BASE_URL` Client Releases

## Files Changed
- `app/app.go`: Added `var defaultServerURL = ""` and `effectiveServerURL(envVal, buildDefault)` fallback in `NewApp()`.
- `app/app_test.go`: Added unit tests covering `effectiveServerURL`, `defaultServerURL` fallback, `PALABRARIO_SERVER_URL` override, and localhost defaults.
- `.github/workflows/desktop-release.yml`: Created workflow to build portable `Palabrario-windows-amd64.exe` with baked-in `defaultServerURL`, upload artifact, and attach to GitHub Releases on `v*` tags.
- `.github/workflows/mobile-release.yml`: Added `permissions: contents: write`, `environment: production`, `vars.PUBLIC_BASE_URL` fallback (removing `secrets.APP_URL`), empty-URL fail-fast check for `api_mode=http`, and `v*` GitHub Release attachment.

## Verification
- `go test -race -count=1 ./...` (in `app/`): exit `0` — `ok palabrario/app 5.496s`.
- `bun run --cwd app/frontend build`: exit `0` — Vite production bundle built cleanly.
- `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui -X main.defaultServerURL=https://example.palabrario.org" -o test-portable.exe .` (in `app/`, then removed `test-portable.exe`): exit `0` — portable Windows production binary compiled cleanly and temp `.exe` removed.
- `wails3 task check` (in `app/`): exit `0` — bindings generation, `vue-tsc`, `vite build`, and `go build .` passed.
- `Bun.YAML.parse` on `.github/workflows/desktop-release.yml` and `.github/workflows/mobile-release.yml`: exit `0` — both workflows parsed as valid YAML.
