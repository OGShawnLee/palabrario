# 060 — Phase 1B: Single SERVER_URL Clients, Android Local CORS, Self-Hosted Satoshi & Smoke Script

| Field | Value |
| :--- | :--- |
| **ID** | `060` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Full-Stack & Release Engineer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `pkg/auth/http.go` and `pkg/auth/auth_test.go` (add Android Capacitor origins `https://localhost`, `http://localhost` to `DefaultDevCORSOrigins`)
- `app/app.go` and `app/app_auth_test.go` (support single `PALABRARIO_SERVER_URL` env var with `http(s)` $\to$ `ws(s)` derivation + unit tests)
- `app/frontend/src/api/live/http/http.client.ts` and `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts` (support unified `VITE_SERVER_URL` + runtime `localStorage` `palabrario_server_url` override helpers + unit tests)
- `app/frontend/public/fonts/Satoshi-Variable.woff2` (create via download from Fontshare CDN)
- `app/frontend/src/assets/fonts.css` (create: `@font-face` for Satoshi Variable)
- `app/frontend/src/main.ts` (import `./assets/fonts.css`)
- `app/frontend/uno.config.ts` (explicitly authorized: replace `presetWebFonts` with `theme.fontFamily.sans` pointing to `'Satoshi'`)
- `scripts/smoke.sh` (create: ~35-line live stack smoke test against Caddy gateway)
- `Taskfile.yml` (add `smoke` task)
- `.tickets/060-single-url-clients-satoshi-and-smoke/changelog.md` (create)

Must not touch:
- Any Vue views/components, `core-service/`, `realtime-service/`, `image-service/`, `SCHEMA_FINAL.sql`, `.routing/`, `.agents/`, `MOCK-ENTRY.md`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [pkg/auth/http.go](../../pkg/auth/http.go#L36-L46) and [pkg/auth/auth_test.go](../../pkg/auth/auth_test.go#L405-L425)
- [app/app.go](../../app/app.go#L56-L85)
- [app/frontend/src/api/live/http/http.client.ts](../../app/frontend/src/api/live/http/http.client.ts#L1-L50)
- [app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts](../../app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts)
- [app/frontend/uno.config.ts](../../app/frontend/uno.config.ts)
- [app/frontend/src/main.ts](../../app/frontend/src/main.ts)
- [Taskfile.yml](../../Taskfile.yml)

## Task

1. **Android Local CORS Origins (`pkg/auth/http.go`, `pkg/auth/auth_test.go`):**
   - Add `"https://localhost"` and `"http://localhost"` to `DefaultDevCORSOrigins()`.
   - Add assertions in `pkg/auth/auth_test.go` confirming both origins are allowed by `DefaultDevCORSOrigins()`.

2. **Single `PALABRARIO_SERVER_URL` in Desktop BFF (`app/app.go`, `app/app_auth_test.go`):**
   - Add helper `resolveBackendURLs(serverURL, coreURL, realtimeURL, imageURL string) (core, realtime, image string)` used by `NewApp()` (reading `PALABRARIO_SERVER_URL`, `PALABRARIO_CORE_URL`, `PALABRARIO_REALTIME_URL`, `PALABRARIO_IMAGE_URL`).
   - When `serverURL` is non-empty (trim whitespace & trailing `/`):
     - `core` defaults to `serverURL`, `image` defaults to `serverURL`, and `realtime` derives `wss://...` (from `https://...`) or `ws://...` (from `http://...`).
     - Any explicitly provided `coreURL`, `realtimeURL`, or `imageURL` still overrides its corresponding derived URL.
   - When `serverURL` is empty, keep existing defaults (`http://localhost:8000`, `ws://localhost:8001`, `http://localhost:8002`).
   - Add `TestResolveBackendURLs` in `app/app_auth_test.go` covering defaults, `http://localhost:8080`, `https://palabrario.eastus.cloudapp.azure.com/`, and explicit overrides.

3. **Single `VITE_SERVER_URL` + Runtime Override in `HTTPAdapter` (`http.client.ts`, `http.adapter.spec.ts`):**
   - Add `export const SERVER_URL_STORAGE_KEY = "palabrario_server_url"` and exported helpers:
     - `getServerUrlOverride(): string` (reads & normalizes `localStorage.getItem(SERVER_URL_STORAGE_KEY)` safely)
     - `setServerUrlOverride(url: string): void` (writes normalized non-empty URL or removes key when blank)
     - `clearServerUrlOverride(): void`
   - Read `VITE_SERVER_URL` alongside `VITE_CORE_API_URL`, `VITE_IMAGE_API_URL`, `VITE_REALTIME_WS_URL`.
   - Inside `buildCoreUrl(path)` / `buildImageUrl(path)`: resolve base in order: `getServerUrlOverride()` $\to$ specific `VITE_*_API_URL` $\to$ `VITE_SERVER_URL` $\to$ `""` (same-origin).
   - Inside `buildRealtimeWsUrl(path)`: resolve base in order: `toWsBaseUrl(getServerUrlOverride())` $\to$ `VITE_REALTIME_WS_URL` $\to$ `toWsBaseUrl(VITE_SERVER_URL)` $\to$ `window.location` (`ws:` / `wss:`).
   - Add 3+ unit tests in `http.adapter.spec.ts` verifying `setServerUrlOverride` (`https://` $\to$ `wss://`, `http://` $\to$ `ws://`, trailing-slash trimming, `clearServerUrlOverride()`).

4. **Self-Host Satoshi Font (`app/frontend/`):**
   - Download the Satoshi Variable WOFF2 file from `https://cdn.fontshare.com/wf/NWBQYJIM7GCZ5XWD7D26ARB3VDY55ZRT/K63EV2KZIGKLE7RANQ2U42S6SVHU5RJ7/X6XYTKIVDUW7GZTZPZNN4EUM5KH54KHF.woff2` into `app/frontend/public/fonts/Satoshi-Variable.woff2` and verify the first 4 bytes are `wOF2` (`> 20 KB`).
   - Create `app/frontend/src/assets/fonts.css` with `@font-face` for `'Satoshi'` (`src: url('/fonts/Satoshi-Variable.woff2') format('woff2'); font-weight: 300 900; font-style: normal; font-display: swap;`).
   - Import `"./assets/fonts.css"` in `app/frontend/src/main.ts`.
   - Edit `app/frontend/uno.config.ts`: remove `presetWebFonts` import and call; add `fontFamily: { sans: "'Satoshi', ui-sans-serif, system-ui, sans-serif" }` inside `theme:` (preserve all existing `colors` and `shortcuts` verbatim).

5. **Add Live Stack Smoke Script (`scripts/smoke.sh` + `Taskfile.yml`):**
   - Create POSIX bash `scripts/smoke.sh` (`set -euo pipefail`, `BASE_URL="${1:-http://localhost:8080}"`, strip trailing `/`) that verifies with `curl -fsS --max-time 10`:
     1. `GET $BASE_URL/` returns HTTP `200`
     2. `GET $BASE_URL/api/v1/dictionary/word-of-the-day` returns HTTP `200`
     3. `POST $BASE_URL/api/v1/auth/sign-in` (`{"email":"gael@palabrario.org","password":"password123"}`) returns `access_token`
     4. `GET $BASE_URL/api/v1/auth/me` with `Authorization: Bearer <token>` returns HTTP `200`
     Prints concise PASS lines and exits `0`.
   - Add a `smoke` task in root `Taskfile.yml` running `bash ./scripts/smoke.sh {{.CLI_ARGS}}`.

## Pitfalls & Non-Goals
- **Do not alter any color or shortcut** in `app/frontend/uno.config.ts` — only replace `presetWebFonts` with `theme.fontFamily.sans`.
- **Keep `http.client.ts` SSR/Bun-test safe** (`typeof localStorage !== "undefined"` guards).
- **Do not leak tokens** in `scripts/smoke.sh` stdout (only print `PASS: ...`, never echo `access_token`).
- **Do not run `git commit`, `git push`, or `git merge`.**

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/060-single-url-clients-satoshi-and-smoke/changelog.md` (max 35 lines):
- **Files Changed:** concise list.
- **Verification:** exact commands + exit codes.
