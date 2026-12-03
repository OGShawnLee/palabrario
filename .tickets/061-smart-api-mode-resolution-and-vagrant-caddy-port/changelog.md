# 061 — Changelog

## Files Changed
- `app/frontend/src/api/config.ts`: Added SSR/Bun-safe `?api=wails|http|mock|auto` query parameter handling (`auto` clears `localStorage` override, forced modes persist to `localStorage`), updated `resolveAdapterKind()` to default non-Wails environments to `"http"` instead of `"mock"`, and kept `isCapacitorRuntime()` exported.
- `app/frontend/.env.mock`: Created with `VITE_API_MODE=mock`.
- `app/frontend/.env.lan`: Deleted.
- `app/frontend/package.json`: Updated `dev:lan` to `vite --host 0.0.0.0` and added `dev:mock` (`vite --mode mock`).
- `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`: Updated browser default test to expect `"http"`, and added tests for `?api=mock` persistence and `?api=auto` clearing `localStorage`.
- `Vagrantfile`: Added forwarded port `8080 -> 8080` for the Caddy gateway.

## Verification
- `bun test` (in `app/frontend/`): exit `0` (`14 pass, 0 fail`).
- `wails3 task check` (in `app/`): exit `0` (bindings, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`).
- `git log -n 1 --oneline`: `834e878 docs(readme): rewrite README.md in plain technical prose (058)` (no unauthorized commits).
