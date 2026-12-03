# 060 — Spec: Single SERVER_URL Clients, Android Local CORS, Self-Hosted Satoshi & Smoke Script

- [x] `go test -race -count=1 ./...` in `pkg/` exits with code `0` (including `https://localhost` and `http://localhost` CORS assertions).
- [x] `go test -race -count=1 ./...` in `app/` exits with code `0` (including `TestResolveBackendURLs`).
- [x] `bun test` in `app/frontend/` exits with code `0` (all existing 9 tests + new single-URL / runtime override tests passing).
- [x] `app/frontend/public/fonts/Satoshi-Variable.woff2` exists, is `> 20000` bytes, and begins with magic bytes `wOF2`.
- [x] `app/frontend/uno.config.ts` contains `0` occurrences of `presetWebFonts` or `fontshare`, defines `theme.fontFamily.sans` with `Satoshi`, and preserves all color aliases (`main`, `side`, `dull`, `ground`, `light`) and shortcuts intact.
- [x] `wails3 task check` (in `app/`) exits with code `0` with `0` Fontshare network fetch logs during Vite build.
- [x] `scripts/smoke.sh` exists, passes `bash -n scripts/smoke.sh` syntax check (`0`), and `Taskfile.yml` defines a `smoke` task.
- [x] `git log -n 1 --oneline` is unchanged (`834e878`, no unauthorized commits) and `.tickets/060-single-url-clients-satoshi-and-smoke/changelog.md` exists (<= 40 lines).
