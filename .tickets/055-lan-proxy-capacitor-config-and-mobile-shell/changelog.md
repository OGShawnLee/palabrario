# Changelog — 055: LAN Dev Proxy, Capacitor Config & Mobile Shell Polish

## Files Changed / Created

- `app/frontend/vite.config.ts`
  - Updated `server.host` to `process.env.VITE_DEV_HOST || "127.0.0.1"` so Wails continues to default to `127.0.0.1:9245` while LAN mode can override host cleanly.
  - Added `server.proxy` entries:
    - `"/api"` -> `http://127.0.0.1:8000` (`changeOrigin: true`)
    - `"/uploads"` -> `http://127.0.0.1:8002` (`changeOrigin: true`)
    - `"/ws"` -> `ws://127.0.0.1:8001` (`ws: true`, `changeOrigin: true`)
- `app/frontend/.env.lan` (created)
  - Added `VITE_API_MODE=http`.
- `app/frontend/package.json`
  - Added `"dev:lan": "vite --host 0.0.0.0 --mode lan"` script for Windows PowerShell compatibility.
  - Installed `@capacitor/ios@^7.0.1` (resolved `@capacitor/ios@7.6.10`; `bun.lock` updated).
- `app/frontend/capacitor.config.ts` (created)
  - Configured `appId: "app.palabrario.mobile"`, `appName: "Palabrario"`, `webDir: "dist"`.
- `app/frontend/ios/` (generated)
  - Generated via `bunx cap add ios` and synced via `bunx cap sync ios` after `bun run build`.
- `app/frontend/src/App.vue`
  - Guarded `<WindowBar v-if="showWindowBar" />` with `isWailsRuntime()`.
  - Applied `pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]` on the root wrapper when `!showWindowBar`.
- `app/frontend/src/components/TopBar.vue`
  - Updated sticky offset from static `top-10` to `showWindowBar ? 'top-10' : 'top-[env(safe-area-inset-top)]'` so the header does not leave a 40px gap when `WindowBar` is hidden outside Wails.

## Verification

### `bunx cap sync ios` (in `app/frontend/`)

Exited with code `0` (CocoaPods/xcodebuild warnings expected on Windows):

```text
√ Copying web assets from dist to ios\App\App\public in 90.97ms
√ Creating capacitor.config.json in ios\App\App in 1.87ms
√ copy ios in 228.29ms
√ Updating iOS plugins in 17.00ms
[warn] Skipping pod install because CocoaPods is not installed
[warn] Unable to find "xcodebuild". Skipping xcodebuild clean step...
√ Updating iOS native dependencies with pod install in 182.59ms
[info] Found 1 Capacitor plugin for ios:
       @capacitor/preferences@7.0.4
√ update ios in 345.92ms
[info] Sync finished in 0.9s
```

### `wails3 task check` (in `app/`)

Exited with code `0`:

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 7.2574678s.
 INFO  Output directory: C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario\app\frontend\bindings
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
vite v8.3.5 building client environment for production...
transforming...
✓ 2577 modules transformed.
rendering chunks...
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

✓ built in 4.75s
[PLUGIN_TIMINGS] JavaScript callbacks ran for 3.9s of this 4.7s build (82%).
The slowest callbacks, timed inside each callback (the wait before a callback starts is excluded, the time it awaits is included):
  - plugin unocss:global:build:generate renderChunk (23%, 1.1s, 45 calls)
  - plugin vite:vue transform (23%, 1.1s, 138 calls)
Additional callback time came from the callbacks below and from callbacks under 1s.
1 callback is listed without a time. Its calls overlapped, so the time inside one call includes work from other calls. To find its cost, profile the build with `node --cpu-prof`:
  - plugin vite:css transform (8 calls)
See https://rolldown.rs/reference/InputOptions.checks#bundlertimings for more details.

task: [check] go build .

Need documentation? Run: wails3 docs
 ♥   If Wails is useful to you or your company, please consider sponsoring the project: wails3 sponsor
```
