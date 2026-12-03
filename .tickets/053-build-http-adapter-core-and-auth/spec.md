# 053 — Spec: Build `HTTPAdapter` Core, Token Storage & `HTTPAuthAdapter`

- [x] `app/frontend/src/api/config.ts` supports `"http"` `APIMode`, exports `isCapacitorRuntime()`, and auto-detects Wails / Capacitor / Mock cleanly.
- [x] `app/frontend/src/api/index.ts` wires `HTTPAdapter` (exact uppercase `HTTPAdapter` class name).
- [x] `app/frontend/src/api/live/http/http.client.ts` stores `accessToken` in RAM only, persists `refreshToken` via `@capacitor/preferences` (native) + `localStorage` fallback, performs single-flight `401` refresh, emits `onSessionExpired` on `403 ACCOUNT_SUSPENDED` / failed refresh, and preserves backend `{ code, error }` messages.
- [x] `app/frontend/src/api/live/http/auth.http.ts` implements all `IAuthAPI` methods including cold-start `getMe()` refresh recovery and `404 -> null` public profile lookup.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/053-build-http-adapter-core-and-auth/changelog.md` exists and is populated.
