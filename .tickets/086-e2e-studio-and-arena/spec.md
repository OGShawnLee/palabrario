# Spec 086 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **New E2E files exist:**
   - `Test-Path e2e/studio_test.go` is `True`.
   - `Test-Path e2e/arena_test.go` is `True`.
2. **Full `e2e/` suite passes against mock build:**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All tests pass (`exit 0`).
3. **Scope check:**
   - `git status --short` shows only allowed `e2e/` files and `.tickets/086-*`.
