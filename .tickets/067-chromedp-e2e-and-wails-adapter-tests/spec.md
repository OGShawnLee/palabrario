# 067 — Acceptance Spec

## Isolation & Build Gates
- [x] `e2e/go.mod` exists with `module palabrario/e2e` and `github.com/chromedp/chromedp`; root `go.mod` has `0` occurrences of `chromedp`.
- [x] `bun test` (in `app/frontend/`) exits `0` and executes `wails.adapter.test.ts` (testing `null -> []`, `404 -> null`, `403 -> throw`).
- [x] `wails3 task check` (in `app/`) exits `0`.

## Live `chromedp` E2E Execution
- [x] `go test -v -count=1 ./...` (in `e2e/`, running against `app/frontend` mock preview on `http://127.0.0.1:9245`) exits `0` with all 6 `TestE2E_*` journeys passing in headless Chrome.

## CI & Taskfile Wiring
- [x] `Taskfile.yml` contains `test:e2e` and parses as valid YAML (`Bun.YAML.parse` exits `0`).
- [x] `.github/workflows/ci.yml` contains an `e2e` job running `e2e/` against the mock preview server and parses as valid YAML (`Bun.YAML.parse` exits `0`).
- [x] `git log -n 1 --oneline` HEAD is unchanged and `.tickets/067-chromedp-e2e-and-wails-adapter-tests/changelog.md` exists.
