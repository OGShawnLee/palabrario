# 069 — Acceptance Spec

## Go BFF Build-Time Default URL
- [x] `app/app.go` defines `var defaultServerURL` and falls back to it in `NewApp()` when `PALABRARIO_SERVER_URL` is empty.
- [x] `go test -race -count=1 ./...` (in `app/`) exits `0`, including tests covering `defaultServerURL` fallback and `PALABRARIO_SERVER_URL` override.
- [x] `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui -X main.defaultServerURL=https://example.palabrario.org" -o test-portable.exe .` (in `app/`, after `bun run --cwd app/frontend build`, then removing `test-portable.exe`) exits `0`.
- [x] `wails3 task check` (in `app/`) exits `0`.

## Release CI Workflows
- [x] `.github/workflows/desktop-release.yml` exists, parses as valid YAML (`Bun.YAML.parse` exits `0`), targets `environment: production`, bakes `-X main.defaultServerURL=`, uploads `Palabrario-windows-amd64.exe`, and attaches it to GitHub Release on `v*` tags.
- [x] `.github/workflows/mobile-release.yml` parses as valid YAML (`Bun.YAML.parse` exits `0`), targets `environment: production`, uses `vars.PUBLIC_BASE_URL` (0 matches for `secrets.APP_URL`), and attaches `Palabrario.apk` to GitHub Release on `v*` tags.
- [x] Zero temporary `.exe` binaries left in `app/`, `git log -n 1 --oneline` HEAD is unchanged (`f34fc43`), and `.tickets/069-portable-desktop-and-release-ci/changelog.md` exists.
