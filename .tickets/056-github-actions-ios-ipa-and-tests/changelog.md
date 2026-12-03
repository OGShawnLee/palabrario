# Changelog — Ticket 056: GitHub Actions Unsigned iOS `.ipa` Workflow & Verification Gate

## Summary

Added the GitHub Actions `macos-latest` workflow for building an unsigned `Palabrario.ipa` (`HTTPAdapter` mode), documented LAN Safari & sideloading workflows in `README-IOS.md`, and added the `HTTPAdapter` unit test suite.

## Files Created / Modified

- Created [.github/workflows/ios-ipa.yml](../../.github/workflows/ios-ipa.yml):
  - Configured `workflow_dispatch` with optional `core_api_url`, `realtime_ws_url`, and `image_api_url` inputs.
  - Runs on `macos-latest` with Bun + Node.js, installs `app/frontend` dependencies (`bun install --frozen-lockfile`), builds `dist/` with `VITE_API_MODE=http` (relying on committed `app/frontend/bindings/`), runs `bunx cap sync ios` (executing CocoaPods `pod install` for `@capacitor/preferences`), archives unsigned `build/App.xcarchive` (`CODE_SIGNING_IDENTITY="" CODE_SIGNING_REQUIRED=NO CODE_SIGNING_ALLOWED=NO`), packages `Payload/App.app` into `Palabrario.ipa`, and uploads `Palabrario.ipa` via `actions/upload-artifact@v4`.
- Created [app/frontend/README-IOS.md](../../app/frontend/README-IOS.md):
  - Documented fast LAN iPhone Safari testing (`bun run --cwd app/frontend dev:lan`, `http://<LAN-IP>:9245` with Vagrant `:8000`/`:8001`/`:8002`) and GitHub Actions unsigned `.ipa` sideloading via Sideloadly or SideStore/AltStore.
- Created [app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts](../../app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts):
  - Added 9 unit tests (46 assertions) covering `resolveAdapterKind()` (`localStorage`, `VITE_API_MODE`, Wails/Capacitor/mock auto-detection), single-flight `401` refresh across concurrent requests (only 1 `/api/v1/auth/refresh` call), `403 ACCOUNT_SUSPENDED` and failed-refresh `subscribeSessionExpired` eviction, `404 -> null` mapping vs. `403`/`409` `HTTPAPIError` code/message preservation, and `HTTPMediaAdapter` `FormData` upload + category validation.

## Verification

### 1. `bun test` (in `app/frontend/`)

Exited with code `0`:

```text
bun test v1.4.4 (38afee6c8)

src\api\live\http\__tests__\http.adapter.spec.ts:

⚠️ Browser Environment Detected 

Only UI previews are available in the browser. For full functionality, please run the application in desktop mode.
More information at: https://v3.wails.io/learn/build/#using-a-browser-for-development

(pass) resolveAdapterKind() > returns forced mode from localStorage over VITE_API_MODE and runtime [10.10ms]
(pass) resolveAdapterKind() > falls back to VITE_API_MODE when localStorage has no forced mode [0.49ms]
(pass) resolveAdapterKind() > auto-detects wails, capacitor (http), or mock when no override is set [0.94ms]
(pass) HTTPAdapter requestJSON & auth lifecycle > performs single-flight 401 refresh across concurrent requests (only 1 /api/v1/auth/refresh call) [28.86ms]
(pass) HTTPAdapter requestJSON & auth lifecycle > evicts session and notifies subscribeSessionExpired on 403 ACCOUNT_SUSPENDED [6.52ms]
(pass) HTTPAdapter requestJSON & auth lifecycle > evicts session and notifies subscribeSessionExpired when 401 refresh fails [1.56ms]
(pass) HTTPAdapter requestJSON & auth lifecycle > maps 404 to null while preserving 403 and 409 APIError code/message [9.01ms]
(pass) HTTPMediaAdapter FormData upload > uploads image bytes as FormData with Bearer token and returns ImageUploadResponse [10.19ms]
(pass) HTTPMediaAdapter FormData upload > rejects invalid media category before making a network request [2.21ms]

 9 pass
 0 fail
 46 expect() calls
Ran 9 tests across 1 file. [460.00ms]
```

### 2. YAML Validation (`.github/workflows/ios-ipa.yml`)

Exited with code `0` via `Bun.YAML.parse`:

```text
YAML OK: Build Unsigned iOS IPA [ "core_api_url", "realtime_ws_url", "image_api_url" ] [
  "build-ios-ipa"
]
```

### 3. `wails3 task check` (in `app/`)

Exited with code `0`:

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 38m40.4617565s.
 INFO  Output directory: C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario\app\frontend\bindings
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
vite v8.3.5 building client environment for production...
transforming...
✓ 2577 modules transformed.
[unocss] Fetching web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
rendering chunks...
[unocss] Web fonts fetched.
computing gzip size...
dist/index.html                                       0.84 kB │ gzip:  0.44 kB
dist/assets/SettingsView-Ba_LO7lA.css                 0.05 kB │ gzip:  0.07 kB
dist/assets/WordOfTheDayCard-sDzvyLIB.css             0.05 kB │ gzip:  0.07 kB
dist/assets/EditorView-C1_qcWsz.css                   0.09 kB │ gzip:  0.09 kB
dist/assets/ArenaView-7b34CdqZ.css                    0.31 kB │ gzip:  0.18 kB
dist/assets/index-BS46GqBX.css                       32.10 kB │ gzip:  6.79 kB
dist/assets/check-DDo7l48b.js                         0.12 kB │ gzip:  0.14 kB
dist/assets/plus-Bi007dJN.js                          0.15 kB │ gzip:  0.15 kB
dist/assets/lock-V8ibw_6v.js                          0.20 kB │ gzip:  0.19 kB
dist/assets/bookmark-qUaxx2Jy.js                      0.23 kB │ gzip:  0.19 kB
dist/assets/upload-DwHSMPOY.js                        0.23 kB │ gzip:  0.19 kB
dist/assets/copy-DOz0vdZL.js                          0.23 kB │ gzip:  0.20 kB
dist/assets/regions-D_2zLcSX.js                       0.24 kB │ gzip:  0.15 kB
dist/assets/external-link-f0VuWyUU.js                 0.25 kB │ gzip:  0.19 kB
dist/assets/pencil-DuaDIW8G.js                        0.27 kB │ gzip:  0.22 kB
dist/assets/trash-2-Cyz3_Pd4.js                       0.32 kB │ gzip:  0.21 kB
dist/assets/AuthHeader-C-i9sNFi.js                    0.37 kB │ gzip:  0.27 kB
dist/assets/FormField-DHgkPkbP.js                     0.50 kB │ gzip:  0.34 kB
dist/assets/web-CY2tRhqg.js                           1.19 kB │ gzip:  0.54 kB
dist/assets/createLucideIcon-DUU0M5ov.js              1.19 kB │ gzip:  0.70 kB
dist/assets/WordDetailView-6Ju-orBE.js                1.34 kB │ gzip:  0.79 kB
dist/assets/DeleteConfirmDialog-C0lLHL40.js           1.41 kB │ gzip:  0.72 kB
dist/assets/AppDialog-ssOsMSoa.js                     1.45 kB │ gzip:  0.80 kB
dist/assets/CollectionDeckItem-IH-4uAyc.js            1.92 kB │ gzip:  0.93 kB
dist/assets/CollectionGridItem-D5iOAWTH.js            2.11 kB │ gzip:  1.02 kB
dist/assets/DeckGridItem-i0vS5HZp.js                  2.14 kB │ gzip:  1.06 kB
dist/assets/SignInView-BMsStQrE.js                    2.41 kB │ gzip:  1.25 kB
dist/assets/CollectionsView-Cv7HfVtA.js               2.96 kB │ gzip:  1.33 kB
dist/assets/ArenaHistoryView-DPm6n1qi.js              3.81 kB │ gzip:  1.75 kB
dist/assets/SignUpView-BxFmT4iz.js                    4.67 kB │ gzip:  2.01 kB
dist/assets/DeckFormDialog-CW7Mynbv.js                4.76 kB │ gzip:  2.02 kB
dist/assets/CollectionFormDialog-B19flhIE.js          5.77 kB │ gzip:  2.18 kB
dist/assets/DecksView-bJ1oTKEq.js                     6.38 kB │ gzip:  2.56 kB
dist/assets/dist-CpWaZwbA.js                          7.28 kB │ gzip:  2.95 kB
dist/assets/DictionaryView-N9Xpjj3u.js                8.33 kB │ gzip:  2.99 kB
dist/assets/MatchReplayDialog-DTspdeFb.js             8.64 kB │ gzip:  3.14 kB
dist/assets/CollectionDetailView-B7GzbBV-.js          8.82 kB │ gzip:  3.54 kB
dist/assets/StudioView-CoDuJa0U.js                    9.58 kB │ gzip:  2.98 kB
dist/assets/DeckDetailView-Cm1NVAKt.js               10.13 kB │ gzip:  3.83 kB
dist/assets/ArenaView-Cq-twufy.js                    12.82 kB │ gzip:  4.57 kB
dist/assets/ProfileView-CKY6fe4t.js                  15.05 kB │ gzip:  4.77 kB
dist/assets/StudioCollectionDetailView-D-btrCHO.js   15.80 kB │ gzip:  5.42 kB
dist/assets/WordOfTheDayCard-BQ_WzKkN.js             17.43 kB │ gzip:  5.98 kB
dist/assets/StudioDeckDetailView-CWV9z65S.js         20.07 kB │ gzip:  6.52 kB
dist/assets/ArenaRoomView-DAJlE2CF.js                22.14 kB │ gzip:  6.56 kB
dist/assets/SettingsView-DvOT2Vn9.js                 22.28 kB │ gzip:  6.55 kB
dist/assets/vue-router-DkUA_0ww.js                   23.34 kB │ gzip:  9.27 kB
dist/assets/AdminView-BjNRlCTE.js                    30.19 kB │ gzip:  7.65 kB
dist/assets/EditorView-BCk7zAey.js                   41.13 kB │ gzip: 10.56 kB
dist/assets/index-DnfLqcMU.js                       131.87 kB │ gzip: 42.20 kB
dist/assets/api-xEfRRgCg.js                         281.04 kB │ gzip: 83.91 kB

✓ built in 29.11s
[PLUGIN_TIMINGS] JavaScript callbacks ran for 13.0s of this 29.0s build (45%).
The slowest callbacks, timed inside each callback (the wait before a callback starts is excluded, the time it awaits is included):
  - plugin unocss:global:build:generate renderChunk (19%, 5.6s, 45 calls)
  - plugin vite:vue transform (12%, 3.4s, 138 calls)
  - plugin vite:css-post renderChunk (4%, 1.2s, 45 calls)
Additional callback time came from callbacks under 1s.
See https://rolldown.rs/reference/InputOptions.checks#bundlertimings for more details.

task: [check] go build .
```
