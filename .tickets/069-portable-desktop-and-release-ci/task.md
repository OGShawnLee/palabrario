# 069 — Portable Wails Windows `.exe` CI Release & Unified `PUBLIC_BASE_URL` Client Releases

| Field | Value |
| :--- | :--- |
| **ID** | `069` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking — fresh worker) |
| **Role** | Go BFF & Release CI Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `app/app.go` (add `var defaultServerURL = ""` build-time ldflags fallback before localhost defaults in `NewApp()`)
- `app/app_test.go` (add unit test verifying `defaultServerURL` fallback vs `PALABRARIO_SERVER_URL` env override)
- `.github/workflows/desktop-release.yml` (create — builds portable `Palabrario-windows-amd64.exe` with baked-in `defaultServerURL`, uploads artifact, and attaches to GitHub Release on `v*` tags)
- `.github/workflows/mobile-release.yml` (edit — add `environment: production`, resolve `VITE_SERVER_URL` from `inputs.server_url || vars.PUBLIC_BASE_URL`, fail fast if empty when `api_mode == 'http'`, and attach `Palabrario.apk` to GitHub Release on `v*` tags)
- `.tickets/069-portable-desktop-and-release-ci/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/frontend/`, `SCHEMA_FINAL.sql`, `docker-compose.yml`, `infra/`, `e2e/`, `.routing/`, `MOCK-ENTRY.md`.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [app/app.go](../../app/app.go#L55-L125)
- [app/app_test.go](../../app/app_test.go)
- [app/build/windows/Taskfile.yml](../../app/build/windows/Taskfile.yml#L50-L60)
- [.github/workflows/mobile-release.yml](../../.github/workflows/mobile-release.yml)

## Task
1. **Add Build-Time `defaultServerURL` Fallback in `app/app.go`:**
   - Declare `var defaultServerURL = ""` at package level in `app/app.go` (populated at build time via `-ldflags="-X main.defaultServerURL=https://..."`).
   - Add a small helper `effectiveServerURL(envVal, buildDefault string) string` (or inline in `NewApp()`): if `strings.TrimSpace(envVal) != ""` use `envVal`, else use `buildDefault`.
   - Pass that value as the first argument to `resolveBackendURLs(...)` in `NewApp()`.
2. **Add Unit Tests in `app/app_test.go`:**
   - Test that when `PALABRARIO_SERVER_URL` is empty and `defaultServerURL` is `"https://palabrario.example.com"`, `NewApp()` (or `effectiveServerURL` + `resolveBackendURLs`) derives `core = "https://palabrario.example.com"`, `realtime = "wss://palabrario.example.com"`, `image = "https://palabrario.example.com"`.
   - Test that `PALABRARIO_SERVER_URL` env var overrides `defaultServerURL`.
3. **Create `.github/workflows/desktop-release.yml`:**
   - Triggers: `workflow_dispatch` (optional `server_url` string input) and `push: tags: ["v*"]`.
   - `permissions: { contents: write }`.
   - Job `build-windows-exe` (`runs-on: ubuntu-latest`, `environment: production`):
     - Checkout, setup Bun (`oven-sh/setup-bun@v2`), setup Go `1.25` (`actions/setup-go@v5`).
     - `bun install --frozen-lockfile`.
     - Build frontend (`bun run --cwd app/frontend build` — embeds production `app/frontend/dist` into the Wails Go binary; `resolveAdapterKind()` auto-detects Wails inside the desktop runtime).
     - Resolve `SERVER_URL` via step `env:` (`INPUT_SERVER_URL: ${{ inputs.server_url }}`, `PUBLIC_BASE_URL: ${{ vars.PUBLIC_BASE_URL }}`), fail fast (`exit 1`) if both are empty, and cross-compile inside `app/`:
       ```bash
       CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
         -tags production -trimpath -buildvcs=false \
         -ldflags="-w -s -H windowsgui -X main.defaultServerURL=${SERVER_URL}" \
         -o Palabrario-windows-amd64.exe .
       ```
     - Upload `app/Palabrario-windows-amd64.exe` via `actions/upload-artifact@v4` (`name: Palabrario-windows-amd64`).
     - On `v*` tag (`if: startsWith(github.ref, 'refs/tags/v')`), attach `app/Palabrario-windows-amd64.exe` to the GitHub Release via `softprops/action-gh-release@v2`.
4. **Update `.github/workflows/mobile-release.yml`:**
   - Add `permissions: { contents: write }` and `environment: production` on `build-android-apk`.
   - Update `server_url` input description to `"Backend HTTPS/HTTP URL (defaults to production vars.PUBLIC_BASE_URL)"`.
   - Resolve `VITE_SERVER_URL` from `inputs.server_url || vars.PUBLIC_BASE_URL` (remove stale `secrets.APP_URL`), and validate it is non-empty when `api_mode == 'http'`.
   - On `v*` tag (`if: startsWith(github.ref, 'refs/tags/v')`), attach `app/frontend/Palabrario.apk` to the GitHub Release via `softprops/action-gh-release@v2`.
5. **Verify Locally:**
   - Run `go test -race -count=1 ./...` in `app/`.
   - Run a real portable Windows production cross-build smoke test in `app/` with `-ldflags="-w -s -H windowsgui -X main.defaultServerURL=https://example.palabrario.org"` to prove `-tags production` compiles cleanly (`exit 0`), then delete the temporary test `.exe` so no binary is left behind!
   - Run `wails3 task check` in `app/`.
   - Validate both workflow YAML files with `Bun.YAML.parse`.

## Pitfalls & Non-Goals
- Do NOT leave any built `.exe` binary behind in `app/` after local verification.
- Never interpolate `${{ inputs.* }}` or `${{ vars.* }}` directly inside `run:` shell commands; bind them via `env:` and reference `"$VAR"` in Bash.
- Keep `CGO_ENABLED=0` for the Windows production build (matches `app/build/windows/Taskfile.yml:31`).

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/069-portable-desktop-and-release-ci/changelog.md` (max ~35 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary.
