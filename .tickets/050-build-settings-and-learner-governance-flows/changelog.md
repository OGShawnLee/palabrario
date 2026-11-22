# Changelog — Ticket 050: Settings Route (`/settings`), Editor Applications, Ticket Redemption & Content Reporting

## Files Changed

- **Edited:** [`app/frontend/src/router/index.ts`](../../app/frontend/src/router/index.ts)
  - Added `Home / Settings` breadcrumb metadata to the `/settings` route (`requiresAuth: true`).
- **Replaced:** [`app/frontend/src/views/SettingsView.vue`](../../app/frontend/src/views/SettingsView.vue)
  - **Profile & Anchor Dialect:** Displays read-only `@user_name`, `email`, and human-readable role badge; supports avatar upload (`api.media.uploadImage("avatar", ...)` with 5 MB client check) and removal, editable `name` (`2..100` chars), full-name `REGIONS` anchor dialect selector, and `api.auth.updateProfile` syncing `setUser(updatedUser)` from `useAuth()`.
  - **Password:** Change password form (`current_password`, `new_password`, confirmation) validating 8–72 UTF-8 bytes and calling `api.auth.changePassword`.
  - **Invitation Ticket Redemption (`CU04`):** Redeems alphanumeric ticket codes via `api.governance.redeemInvitationTicket` and calls `setUser(updatedUser)` so role upgrades immediately update `TopBar` and router guards.
  - **Editorial Access / Apply for Editor (`CU02`, `RN02`):** Renders an editorial privileges card linking to `/editor` (and `/admin` for admins) for `RoleEditor`/`RoleAdmin`; for `RoleLearner`, loads `api.governance.listMyEditorRequests()` with human-readable status badges (`Pending`, `Approved`, `Rejected`), `credentials_url`/image display, and `review_notes`, and renders the application form (`institution_name`, auto-growing `justification` textarea with `field-sizing: content` + `min-h-24` fallback, optional `credentials_url` or credentials image upload via `api.media.uploadImage("credentials", ...)`) when no pending request exists.
- **Created:** [`app/frontend/src/components/dictionary/ReportContentDialog.vue`](../../app/frontend/src/components/dictionary/ReportContentDialog.vue)
  - Built on `AppDialog.vue` supporting `WORD`, `SENSE`, and `EXAMPLE` targets, exact backend `reason` values (`INACCURATE`, `OFFENSIVE_UNMARKED`, `SPAM_OR_VANDALISM`, `DUPLICATE`, `OTHER`) with human-readable labels, and an auto-growing `details` textarea (`field-sizing: content` + `min-h-24`, minimum 10 characters) submitting through `api.curation.createReport`.
- **Edited:** [`app/frontend/src/components/dictionary/WordOfTheDayCard.vue`](../../app/frontend/src/components/dictionary/WordOfTheDayCard.vue)
  - Wired `"Report Sense"` and `"Report Word"` buttons to open `ReportContentDialog.vue` for authenticated users or redirect anonymous visitors to `/auth/sign-in?redirect=${route.fullPath}`.

## Verification

Command run from `app/`: `wails3 task check` (exit code `0`)

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 6.9418753s.
 INFO  Output directory: C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario\app\frontend\bindings
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
vite v8.3.5 building client environment for production...
transforming...
✓ 2563 modules transformed.
rendering chunks...
[unocss] Fetching web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
[unocss] Failed to fetch web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
Error: [unocss] Fetch web fonts timeout.
    at Timeout._onTimeout (file:///C:/Users/OGSha/OneDrive/Escritorio/Developer/Web%20Development/Palabrario/node_modules/.bun/@unocss+preset-web-fonts@66.12.0/node_modules/@unocss/preset-web-fonts/dist/index.mjs:290:45)
    at listOnTimeout (node:internal/timers:605:17)
    at process.processTimers (node:internal/timers:541:7)
computing gzip size...
dist/index.html                                       0.77 kB │ gzip:  0.42 kB
dist/assets/SettingsView-Ba_LO7lA.css                 0.05 kB │ gzip:  0.07 kB
dist/assets/WordOfTheDayCard-sDzvyLIB.css             0.05 kB │ gzip:  0.07 kB
dist/assets/EditorView-C1_qcWsz.css                   0.09 kB │ gzip:  0.09 kB
dist/assets/ArenaView-7b34CdqZ.css                    0.31 kB │ gzip:  0.18 kB
dist/assets/index-BpmJO2D_.css                       31.35 kB │ gzip:  6.52 kB
dist/assets/check-D6G510S_.js                         0.12 kB │ gzip:  0.14 kB
dist/assets/plus-C7S_W1qZ.js                          0.15 kB │ gzip:  0.15 kB
dist/assets/lock-C6xcyVcD.js                          0.20 kB │ gzip:  0.19 kB
dist/assets/bookmark-D3jIc9mr.js                      0.23 kB │ gzip:  0.19 kB
dist/assets/upload-DLVDA0hS.js                        0.23 kB │ gzip:  0.19 kB
dist/assets/copy-BDYt3p3S.js                          0.23 kB │ gzip:  0.20 kB
dist/assets/regions-D_2zLcSX.js                       0.24 kB │ gzip:  0.15 kB
dist/assets/external-link-z9rzhqcB.js                 0.25 kB │ gzip:  0.19 kB
dist/assets/pencil-DMma2fA8.js                        0.27 kB │ gzip:  0.22 kB
dist/assets/trash-2-Cy7GZzUs.js                       0.32 kB │ gzip:  0.21 kB
dist/assets/AuthHeader-BK8kc4YU.js                    0.37 kB │ gzip:  0.27 kB
dist/assets/FormField-DRMgPOaj.js                     0.50 kB │ gzip:  0.34 kB
dist/assets/createLucideIcon-C_KL9oe0.js              1.19 kB │ gzip:  0.70 kB
dist/assets/WordDetailView-CuOQwKR9.js                1.34 kB │ gzip:  0.78 kB
dist/assets/DeleteConfirmDialog-19glpiI7.js           1.41 kB │ gzip:  0.73 kB
dist/assets/AppDialog-Bcms3A05.js                     1.45 kB │ gzip:  0.80 kB
dist/assets/CollectionDeckItem-gBF_YX44.js            1.92 kB │ gzip:  0.93 kB
dist/assets/CollectionGridItem-CMcG66XU.js            2.11 kB │ gzip:  1.03 kB
dist/assets/DeckGridItem-MffECfCO.js                  2.14 kB │ gzip:  1.06 kB
dist/assets/SignInView-nQw1t8Pv.js                    2.41 kB │ gzip:  1.25 kB
dist/assets/CollectionsView-oUu_vO-n.js               2.96 kB │ gzip:  1.33 kB
dist/assets/ArenaHistoryView-CsRdyNh1.js              3.81 kB │ gzip:  1.75 kB
dist/assets/SignUpView-so16y3V5.js                    4.67 kB │ gzip:  2.00 kB
dist/assets/DeckFormDialog-C5_BGUAk.js                4.75 kB │ gzip:  2.01 kB
dist/assets/CollectionFormDialog-DJ_APtWF.js          5.77 kB │ gzip:  2.18 kB
dist/assets/DecksView-BwWrd86m.js                     6.38 kB │ gzip:  2.56 kB
dist/assets/DictionaryView-NKL_DJEK.js                8.33 kB │ gzip:  2.98 kB
dist/assets/MatchReplayDialog-EoQLbYvW.js             8.64 kB │ gzip:  3.14 kB
dist/assets/CollectionDetailView-UejC-YIR.js          8.82 kB │ gzip:  3.53 kB
dist/assets/StudioView-DZzHzPmC.js                    9.58 kB │ gzip:  2.99 kB
dist/assets/DeckDetailView-Cts7xxYs.js               10.13 kB │ gzip:  3.82 kB
dist/assets/ArenaView-CqRMihGG.js                    12.82 kB │ gzip:  4.56 kB
dist/assets/ProfileView-jPJkIABQ.js                  15.05 kB │ gzip:  4.76 kB
dist/assets/StudioCollectionDetailView-oO6ix3hA.js   15.80 kB │ gzip:  5.43 kB
dist/assets/WordOfTheDayCard-Bad18vUE.js             17.43 kB │ gzip:  6.01 kB
dist/assets/StudioDeckDetailView-BY8bUQdP.js         20.07 kB │ gzip:  6.51 kB
dist/assets/ArenaRoomView-B8a8_PwA.js                22.14 kB │ gzip:  6.60 kB
dist/assets/SettingsView-BONwTQ19.js                 22.28 kB │ gzip:  6.54 kB
dist/assets/vue-router-Dv_Yl0uW.js                   23.34 kB │ gzip:  9.26 kB
dist/assets/AdminView-BB4csLtf.js                    30.19 kB │ gzip:  7.68 kB
dist/assets/EditorView-Bx2htjFn.js                   41.13 kB │ gzip: 10.55 kB
dist/assets/index-bofmdWpS.js                       133.12 kB │ gzip: 42.77 kB
dist/assets/api-DywrIya6.js                         262.32 kB │ gzip: 79.02 kB

✓ built in 7.96s
[PLUGIN_TIMINGS] JavaScript callbacks ran for 6.4s of this 7.9s build (80%).
The slowest callbacks, timed inside each callback (the wait before a callback starts is excluded, the time it awaits is included):
  - plugin unocss:global:build:generate renderChunk (37%, 3.0s, 43 calls)
  - plugin vite:vue transform (16%, 1.3s, 138 calls)
Additional callback time came from callbacks under 1s.
See https://rolldown.rs/reference/InputOptions.checks#bundlertimings for more details.

task: [check] go build .
```
