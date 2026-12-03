# 061 — Spec: Smart API Mode Resolution & Vagrant Caddy Port

- [x] `app/frontend/src/api/config.ts` supports `?api=mock|http|wails|auto` query parameter override and defaults `"auto"` outside Wails to `"http"`.
- [x] `app/frontend/.env.mock` exists with `VITE_API_MODE=mock`, `app/frontend/.env.lan` does not exist, and `app/frontend/package.json` defines `"dev:mock": "vite --mode mock"` and `"dev:lan": "vite --host 0.0.0.0"`.
- [x] `Vagrantfile` forwards guest port `8080` to host port `8080`.
- [x] `bun test` (in `app/frontend/`) exits with code `0` (covering browser `"http"` default, `?api=mock`, and `?api=auto`).
- [x] `wails3 task check` (in `app/`) exits with code `0`.
- [x] `git log -n 1 --oneline` is unchanged (`834e878`, no unauthorized commits) and `.tickets/061-smart-api-mode-resolution-and-vagrant-caddy-port/changelog.md` exists (<= 35 lines).
