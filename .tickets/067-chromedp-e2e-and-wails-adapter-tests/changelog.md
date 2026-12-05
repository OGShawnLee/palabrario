# 067 — Change Log

## Files Changed
- `e2e/go.mod`: Created isolated Go module `palabrario/e2e` (`go 1.25.0`) depending on `github.com/chromedp/chromedp v0.13.6`.
- `e2e/go.sum`: Generated dependency checksums via `go mod tidy`.
- `e2e/e2e_test.go`: Added headless Chrome `chromedp` E2E suite covering 6 user journeys (`TestE2E_PublicDiscoveryAndSearch`, `TestE2E_AuthGuardsSignInAndProfile`, `TestE2E_StudioCreateDeck`, `TestE2E_ArenaLobbyAndHistory`, `TestE2E_EditorRoleAccess`, `TestE2E_AdminOrRoleGuard`) against `E2E_BASE_URL` (default `http://127.0.0.1:9245`).
- `app/frontend/src/api/live/wails/__tests__/wails.adapter.test.ts`: Added `bun test` parity suite for `WailsDictionaryAdapter` and `WailsStudioAdapter` (`null -> []`, `null -> null`, `404 -> null`, `403/500 -> throw`, `create*` null throw).
- `Taskfile.yml`: Added `test:e2e` task (`dir: e2e`, `GOWORK: 'off'`, `go test -v -count=1 ./...`).
- `.github/workflows/ci.yml`: Added `e2e` job building `app/frontend` in `mock` mode, serving `dist` on `127.0.0.1:9245`, and running `go test -v -count=1 ./...` in `e2e/` with `GOWORK: "off"`.

## Verification
- `bun test` (in `app/frontend/`): exit code `0` (`18 pass, 0 fail` across `http.adapter.spec.ts` and `wails.adapter.test.ts`).
- `go test -v -count=1 ./...` (in `e2e/` with `GOWORK=off` against `vite preview --host 127.0.0.1 --port 9245` mock build): exit code `0` (`6/6` `TestE2E_*` passed in `25.027s`).
- `wails3 task check` (in `app/`): exit code `0` (`bindings`, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`).
- `Bun.YAML.parse` on `Taskfile.yml` and `.github/workflows/ci.yml`: exit code `0` (`YAML OK`).
- `git grep -n "chromedp" -- go.mod`: `0` matches (root `go.mod` untouched).

## Proposals / Issues
- Running `go test` inside `e2e/` requires `GOWORK=off` because root `go.work` does not include `e2e/`; wired into both `Taskfile.yml` and `.github/workflows/ci.yml`.
- Same-hash navigation (`/#/auth/sign-in` -> `/#/auth/sign-in`) does not remount the Vue route component, so `signIn` clears `#email`/`#password` via `input` events for `v-model` sync.
