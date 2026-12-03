# 053 — Build `HTTPAdapter` Core, Token Storage & `HTTPAuthAdapter`

| Field | Value |
| :--- | :--- |
| **ID** | 053 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 1 of 4 for the Capacitor, LAN & iOS suite (`053`–`056`). Adds `HTTPAdapter` runtime selection in `api/config.ts` and `api/index.ts`, implements the shared `http.client.ts` (`fetch` transport, RAM access JWT, `@capacitor/preferences` + `localStorage` fallback refresh token storage, single-flight `401` refresh rotation, `auth:expired` eviction bus, and `{ code, error }` `APIError` mapping), and implements `HTTPAuthAdapter` (`auth.http.ts`).

## Scope

May create or edit:
- `app/frontend/src/api/config.ts` (add `"http"` to `APIMode`, `isCapacitorRuntime()`, and `"auto"` detection: Wails -> `"wails"`, Capacitor -> `"http"`, explicit `VITE_API_MODE` / `localStorage` override -> `"wails" | "http" | "mock"`, fallback `"mock"`)
- `app/frontend/src/api/index.ts` (wire `HTTPAdapter` alongside `WailsAdapter` and `MockAdapter`)
- `app/frontend/src/api/live/http/http.client.ts` (create: shared HTTP client, token store using `@capacitor/preferences` when Capacitor is native + `localStorage` fallback on browser/LAN, single-flight `401` refresh, `auth:expired` event listeners, `HTTPError` preserving `status` and `code`)
- `app/frontend/src/api/live/http/auth.http.ts` (create: `HTTPAuthAdapter` implementing `IAuthAPI`)
- `app/frontend/src/api/live/http/http.adapter.ts` (create: initial `HTTPAdapter` shell implementing `IPalabrarioAPI` with live `auth` and stub/placeholder or delegated sub-adapters completed in `054` — OR wait: to keep `vue-tsc` green after `053`, delegate unimplemented modules in `053` temporarily to minimal throwing stubs or `MockAdapter` ONLY until `054`? No! Cleanest approach: throw `new Error("HTTPAdapter module not yet implemented")` or check if `054` completes all 7 modules immediately next!)
- `.tickets/053-build-http-adapter-core-and-auth/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/src/views/`, `app/frontend/src/components/`
- `app/frontend/src/api/mock/`, `app/frontend/src/api/live/wails/`
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [app/frontend/src/api/config.ts](../../app/frontend/src/api/config.ts), [app/frontend/src/api/index.ts](../../app/frontend/src/api/index.ts), [app/frontend/src/api/contract/auth.contract.ts](../../app/frontend/src/api/contract/auth.contract.ts)
- [app/frontend/src/api/live/wails/auth.wails.ts](../../app/frontend/src/api/live/wails/auth.wails.ts)
- [app/app_auth.go](../../app/app_auth.go) (reference for single-flight `401` refresh, `403 ACCOUNT_SUSPENDED` eviction, and `SessionTokenStore` behavior)
- [core-service/internal/api/router.go](../../core-service/internal/api/router.go#L85-L109) (`/api/v1/auth/*`, `/api/v1/users/*`)
- [app/frontend/package.json](../../app/frontend/package.json) (`@capacitor/core`, `@capacitor/preferences`)

## Task

1. **Extend `api/config.ts` & `api/index.ts`:**
   - Support `APIMode = "auto" | "wails" | "http" | "mock"`.
   - Export `isCapacitorRuntime(): boolean` (`Capacitor.isNativePlatform()`).
   - `resolveAdapterKind()` returns `"wails" | "http" | "mock"`:
     - explicit `localStorage` (`palabrario_api_mode`) or `VITE_API_MODE` takes priority (`"wails" | "http" | "mock"`).
     - `"auto"`: `isWailsRuntime()` -> `"wails"`; `isCapacitorRuntime()` -> `"http"`; otherwise `"mock"` (preserving desktop/Playwright offline dev behavior unless `VITE_API_MODE=http` or `localStorage` selects `"http"` for LAN Safari testing!).
   - Wire `new HTTPAdapter()` in `api/index.ts`.

2. **Build `app/frontend/src/api/live/http/http.client.ts`:**
   - Resolve base URLs cleanly from `import.meta.env`:
     - `VITE_CORE_API_URL` (default `""` for same-origin Vite LAN proxy `/api/v1/...`, normalized without trailing slash).
     - `VITE_IMAGE_API_URL` (default `""` for same-origin proxy `/api/v1/images/upload` & `/uploads/...`).
     - `VITE_REALTIME_WS_URL` (default `""` so `arena.http.ts` can derive `ws://` / `wss://` from `window.location.host` when empty).
   - **Token Storage (`RefreshTokenStore`):**
     - Store `accessToken` in RAM only (never persisted to disk).
     - Store `refreshToken` using `@capacitor/preferences` (`key: "palabrario_refresh_token"`) when running in Capacitor (`Capacitor.isNativePlatform()`), falling back to `localStorage` in web/LAN browsers.
   - **Authenticated `requestJSON<T>(path, options)` + Single-Flight `401` Refresh:**
     - Attach `Authorization: Bearer <accessToken>` when present.
     - Parse `{ code, error }` JSON errors into `HTTPAPIError` (`name: "APIError"`, `status`, `code`, `message`) preserving `LAST_ADMIN_PROTECTED`, `RN02`, `RN07`, `ACCOUNT_SUSPENDED`, etc.
     - On `401` (for authenticated non-`/auth/refresh` endpoints when a refresh token exists), coalesce concurrent callers onto one `POST /api/v1/auth/refresh` `{ refresh_token }` promise, update RAM `accessToken` + stored `refreshToken`, and retry once.
     - On `403 ACCOUNT_SUSPENDED` or failed refresh rotation, clear RAM `accessToken` + stored `refreshToken` and notify all `onSessionExpired(reason)` subscribers.
     - Export `updateSessionTokens(access, refresh)`, `clearSessionTokens()`, `getAccessToken()`, `subscribeSessionExpired(cb)`, and `buildCoreUrl` / `buildImageUrl` / `buildRealtimeWsUrl` helpers.

3. **Build `app/frontend/src/api/live/http/auth.http.ts` & `http.adapter.ts`:**
   - Implement `HTTPAuthAdapter` (`signIn`, `signUp`, `signOut`, `getMe`, `getPublicProfileByUsername`, `updateProfile`, `changePassword`, `onSessionExpired`):
     - `signIn` (`POST /api/v1/auth/sign-in`) & `signUp` (`POST /api/v1/auth/sign-up`): save `access_token` + `refresh_token`, return `UserProfile`.
     - `signOut` (`POST /api/v1/auth/sign-out` best-effort with `{ refresh_token }`, always `clearSessionTokens()` in `finally`).
     - `getMe` (`GET /api/v1/auth/me`): if no `accessToken` and no stored `refreshToken`, return `null` cleanly; if `accessToken` is absent but `refreshToken` exists (app cold start / page reload!), refresh first via single-flight refresh, then fetch `/api/v1/auth/me`, returning `null` if unauthenticated or expired without throwing on cold start.
     - `getPublicProfileByUsername` (`GET /api/v1/users/u/${encodeURIComponent(username)}`): map `404` to `null`.
     - `updateProfile` (`PUT /api/v1/users/me`): note `core-service` rotates access token / returns `UserProfile` (handle both `{ user, access_token, refresh_token }` or direct `UserProfile` if returned). Let's check exact Go handler shape!
     - `changePassword` (`PUT /api/v1/users/me/password`).
   - Create `http.adapter.ts` exporting `HTTPAdapter` implementing `IPalabrarioAPI` (naming the class strictly `HTTPAdapter` with uppercase `HTTP`), temporarily throwing explicit `"Not implemented until Ticket 054"` methods for the remaining 7 sub-adapters so `vue-tsc` & `wails3 task check` exit `0`.

4. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created and started Ticket `053` for `HTTPAdapter` core transport, token storage, and `HTTPAuthAdapter`.
