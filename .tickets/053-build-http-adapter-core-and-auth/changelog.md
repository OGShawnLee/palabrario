# Changelog — Ticket 053: Build `HTTPAdapter` Core, Token Storage & `HTTPAuthAdapter`

## Summary

Implemented the core HTTP transport, token storage, runtime mode selection, and `HTTPAuthAdapter` (`IAuthAPI`) for Capacitor/LAN web clients, wired `HTTPAdapter` into the API factory, and added Ticket `054` stubs for the remaining 7 sub-adapters.

## Files Created / Modified

- Modified [app/frontend/src/api/config.ts](../../app/frontend/src/api/config.ts):
  - Extended `APIMode` to `"auto" | "wails" | "http" | "mock"` and `isForcedMode` to accept `"http"`.
  - Added `isCapacitorRuntime()` using `Capacitor.isNativePlatform()`.
  - Updated `resolveAdapterKind()` to return `"wails" | "http" | "mock"` (`"auto"` resolves Wails -> `"wails"`, Capacitor -> `"http"`, else `"mock"`).
- Modified [app/frontend/src/api/index.ts](../../app/frontend/src/api/index.ts):
  - Wired `HTTPAdapter` in `createAPIInstance()` when `resolveAdapterKind() === "http"`.
- Created [app/frontend/src/api/live/http/http.client.ts](../../app/frontend/src/api/live/http/http.client.ts):
  - Configured `VITE_CORE_API_URL`, `VITE_IMAGE_API_URL`, and `VITE_REALTIME_WS_URL` (defaulting to `""` for same-origin LAN proxy `/api/v1/...`, `/uploads/...`, `/ws/...`) and exported `buildCoreUrl`, `buildImageUrl`, and `buildRealtimeWsUrl`.
  - Stored `accessToken` in RAM only; persisted `refreshToken` via `@capacitor/preferences` (`palabrario_refresh_token`) when `isCapacitorRuntime()` is true, falling back to `localStorage` on web/LAN browsers.
  - Implemented `HTTPAPIError` (`name: "APIError"`, `status`, `code`, `message`) preserving `{ code, error }` payloads, `requestJSON<T>` with `Authorization: Bearer <accessToken>`, single-flight `401` refresh via `POST /api/v1/auth/refresh`, and `auth:expired` eviction via `subscribeSessionExpired` on `403 ACCOUNT_SUSPENDED` or failed refresh rotation.
- Created [app/frontend/src/api/live/http/auth.http.ts](../../app/frontend/src/api/live/http/auth.http.ts):
  - Implemented `HTTPAuthAdapter` (`signIn`, `signUp`, `signOut`, `getMe`, `getPublicProfileByUsername`, `updateProfile`, `changePassword`, `onSessionExpired`) matching `core-service` payloads, including cold-start `getMe()` refresh recovery, `updateProfile` token rotation, and `404 -> null` mapping for `getPublicProfileByUsername`.
- Created [app/frontend/src/api/live/http/http.adapter.ts](../../app/frontend/src/api/live/http/http.adapter.ts):
  - Exported `HTTPAdapter` implementing `IPalabrarioAPI` with live `HTTPAuthAdapter` and explicit Ticket `054` stubs for `arena`, `curation`, `dictionary`, `governance`, `mastery`, `media`, and `studio`.

## Verification

Executed `wails3 task check` from `app/` (exited with code `0`):

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 28.0897277s.
 INFO  Output directory: C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario\app\frontend\bindings
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
vite v8.3.5 building client environment for production...
transforming...
✓ 2570 modules transformed.
rendering chunks...
[unocss] Fetching web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
[unocss] Web fonts fetched.
computing gzip size...
dist/index.html                                       0.84 kB │ gzip:  0.43 kB
dist/assets/SettingsView-Ba_LO7lA.css                 0.05 kB │ gzip:  0.07 kB
dist/assets/WordOfTheDayCard-sDzvyLIB.css             0.05 kB │ gzip:  0.07 kB
dist/assets/EditorView-C1_qcWsz.css                   0.09 kB │ gzip:  0.09 kB
dist/assets/ArenaView-7b34CdqZ.css                    0.31 kB │ gzip:  0.18 kB
dist/assets/index-DWKor7FN.css                       31.88 kB │ gzip:  6.74 kB
dist/assets/check-B98sUchr.js                         0.12 kB │ gzip:  0.14 kB
dist/assets/plus-CEcUlXi3.js                          0.15 kB │ gzip:  0.15 kB
dist/assets/lock-DfB-BNYn.js                          0.20 kB │ gzip:  0.19 kB
dist/assets/bookmark-CV_tZau9.js                      0.23 kB │ gzip:  0.19 kB
dist/assets/upload-DLulYnCH.js                        0.23 kB │ gzip:  0.19 kB
dist/assets/copy-Bq8HxPqV.js                          0.23 kB │ gzip:  0.21 kB
dist/assets/regions-D_2zLcSX.js                       0.24 kB │ gzip:  0.15 kB
dist/assets/external-link-DJ41NRNw.js                 0.25 kB │ gzip:  0.19 kB
dist/assets/pencil-CEt7evcm.js                        0.27 kB │ gzip:  0.22 kB
dist/assets/trash-2-U5u3Tw-2.js                       0.32 kB │ gzip:  0.21 kB
dist/assets/AuthHeader-CFo52OQS.js                    0.37 kB │ gzip:  0.27 kB
dist/assets/FormField-z2tb6XCT.js                     0.50 kB │ gzip:  0.34 kB
dist/assets/web-CY2tRhqg.js                           1.19 kB │ gzip:  0.54 kB
dist/assets/createLucideIcon-CFVLyPfk.js              1.19 kB │ gzip:  0.70 kB
dist/assets/WordDetailView-CKppQ3WV.js                1.34 kB │ gzip:  0.79 kB
dist/assets/DeleteConfirmDialog-az6VbH3d.js           1.41 kB │ gzip:  0.73 kB
dist/assets/AppDialog-C39RFvkJ.js                     1.45 kB │ gzip:  0.80 kB
dist/assets/CollectionDeckItem-CE0P49k2.js            1.92 kB │ gzip:  0.93 kB
dist/assets/CollectionGridItem-CAokoRxR.js            2.11 kB │ gzip:  1.03 kB
dist/assets/DeckGridItem-U72P50xl.js                  2.14 kB │ gzip:  1.07 kB
dist/assets/SignInView-BsIIiq-2.js                    2.41 kB │ gzip:  1.26 kB
dist/assets/CollectionsView-sAxDOrx2.js               2.96 kB │ gzip:  1.33 kB
dist/assets/ArenaHistoryView-CjIvlglv.js              3.81 kB │ gzip:  1.76 kB
dist/assets/SignUpView-C7lmIH1A.js                    4.67 kB │ gzip:  2.01 kB
dist/assets/DeckFormDialog-B8S8qtIZ.js                4.76 kB │ gzip:  2.02 kB
dist/assets/CollectionFormDialog-BUxK8zCf.js          5.77 kB │ gzip:  2.18 kB
dist/assets/DecksView-D9vbvyjw.js                     6.38 kB │ gzip:  2.57 kB
dist/assets/dist-CpWaZwbA.js                          7.28 kB │ gzip:  2.95 kB
dist/assets/DictionaryView-0s6n6MHS.js                8.33 kB │ gzip:  3.00 kB
dist/assets/MatchReplayDialog-iZKrr23X.js             8.64 kB │ gzip:  3.15 kB
dist/assets/CollectionDetailView-gkFwP1AP.js          8.82 kB │ gzip:  3.54 kB
dist/assets/StudioView-SsVhyXs8.js                    9.58 kB │ gzip:  2.99 kB
dist/assets/DeckDetailView-DbJn14zN.js               10.13 kB │ gzip:  3.83 kB
dist/assets/ArenaView-CD2gub2z.js                    12.82 kB │ gzip:  4.58 kB
dist/assets/ProfileView-COjEBLCr.js                  15.05 kB │ gzip:  4.77 kB
dist/assets/StudioCollectionDetailView-BvsQKnS3.js   15.80 kB │ gzip:  5.43 kB
dist/assets/WordOfTheDayCard-BVwG1VSt.js             17.43 kB │ gzip:  5.97 kB
dist/assets/StudioDeckDetailView-BELgovDp.js         20.07 kB │ gzip:  6.53 kB
dist/assets/ArenaRoomView-T4UmDgjo.js                22.14 kB │ gzip:  6.56 kB
dist/assets/SettingsView-Cn3uYmTM.js                 22.28 kB │ gzip:  6.55 kB
dist/assets/vue-router-Dsz84mhJ.js                   23.34 kB │ gzip:  9.27 kB
dist/assets/AdminView-C4zD76jF.js                    30.19 kB │ gzip:  7.65 kB
dist/assets/EditorView-CIHYVx8X.js                   41.13 kB │ gzip: 10.61 kB
dist/assets/index-DBBeIuWG.js                       131.67 kB │ gzip: 42.13 kB
dist/assets/api-mU7r9PHj.js                         272.55 kB │ gzip: 82.44 kB

✓ built in 8.52s
[PLUGIN_TIMINGS] JavaScript callbacks ran for 5.4s of this 8.5s build (64%).
The slowest callbacks, timed inside each callback (the wait before a callback starts is excluded, the time it awaits is included):
  - plugin unocss:global:build:generate renderChunk (23%, 2.0s, 45 calls)
  - plugin vite:vue transform (17%, 1.4s, 138 calls)
Additional callback time came from callbacks under 1s.
See https://rolldown.rs/reference/InputOptions.checks#bundlertimings for more details.

task: [check] go build .
```
