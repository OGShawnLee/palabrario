# Changelog — 049 Build Admin Governance Console (`/admin`)

## Files Changed

- `app/frontend/src/router/index.ts` (modified): Registered `/admin` route (`name: "admin"`, `requiresAuth: true`, `allowedRoles: [AccountRole.RoleAdmin]`, breadcrumb `Home / Admin`).
- `app/frontend/src/views/AdminView.vue` (created): Implemented the 4-tab Admin Governance Console (`Reports`, `Editor Requests`, `Users & Access`, `Invitation Tickets`).
- `app/frontend/src/components/admin/AdminReportsTab.vue` (created): Implemented content report moderation queue (`api.curation.listReports`, `api.curation.resolveReport`) with status filters, loading/empty/`role="alert"` error states, and resolution dialog with `field-sizing: content` (`min-h-20` fallback).
- `app/frontend/src/components/admin/AdminEditorRequestsTab.vue` (created): Implemented editor promotion request queue (`api.governance.listEditorRequests`, `api.governance.resolveEditorRequest`) with status filters, credentials link, and approve/reject dialog with `field-sizing: content` (`min-h-20` fallback).
- `app/frontend/src/components/admin/AdminUsersTab.vue` (created): Implemented searchable and role-filterable user access management (`api.governance.listUsers`, `api.governance.updateUserRoleOrStatus`) with `REGIONS` mapping, explicit `Suspend` / `Reactivate` actions (without reading `user.is_active`), and `409 LAST_ADMIN_PROTECTED` error handling in `role="alert"`.
- `app/frontend/src/components/admin/AdminTicketsTab.vue` (created): Implemented institutional invitation ticket management (`api.governance.listInvitationTickets`, `api.governance.createInvitationTicket`, `api.governance.revokeInvitationTicket`) with active-only filter, ticket issuance dialog, copy-to-clipboard, and revocation confirmation.

## Verification

### `wails3 task check` (from `app/`)

Exit code: `0`

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 13.2837608s.
 INFO  Output directory: C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario\app\frontend\bindings
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
vite v8.3.5 building client environment for production...
transforming...
✓ 2558 modules transformed.
[unocss] Fetching web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
[unocss] Failed to fetch web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
Error: [unocss] Fetch web fonts timeout.
    at Timeout._onTimeout (file:///C:/Users/OGSha/OneDrive/Escritorio/Developer/Web%20Development/Palabrario/node_modules/.bun/@unocss+preset-web-fonts@66.12.0/node_modules/@unocss/preset-web-fonts/dist/index.mjs:290:45)
    at listOnTimeout (node:internal/timers:605:17)
    at process.processTimers (node:internal/timers:541:7)
rendering chunks...
computing gzip size...
dist/index.html                                       0.86 kB │ gzip:  0.45 kB
dist/assets/EditorView-C1_qcWsz.css                   0.09 kB │ gzip:  0.09 kB
dist/assets/ArenaView-7b34CdqZ.css                    0.31 kB │ gzip:  0.18 kB
dist/assets/index-BBtZTRj5.css                       31.25 kB │ gzip:  6.50 kB
dist/assets/check-BfhvYDxF.js                         0.12 kB │ gzip:  0.14 kB
dist/assets/plus-DvneEn22.js                          0.15 kB │ gzip:  0.15 kB
dist/assets/lock-dQ1FoGfV.js                          0.20 kB │ gzip:  0.19 kB
dist/assets/bookmark-CvfhTcZp.js                      0.23 kB │ gzip:  0.19 kB
dist/assets/copy-CSvVFZIK.js                          0.23 kB │ gzip:  0.20 kB
dist/assets/regions-D_2zLcSX.js                       0.24 kB │ gzip:  0.15 kB
dist/assets/pencil-C8SpJYMR.js                        0.27 kB │ gzip:  0.22 kB
dist/assets/trash-2-BL1Oe_Ro.js                       0.32 kB │ gzip:  0.21 kB
dist/assets/SettingsView-CQzJyZla.js                  0.34 kB │ gzip:  0.26 kB
dist/assets/AuthHeader-NB5iDFPD.js                    0.39 kB │ gzip:  0.28 kB
dist/assets/FormField-CPLsgf3W.js                     0.52 kB │ gzip:  0.35 kB
dist/assets/createLucideIcon-Bgk0xl7Z.js              1.21 kB │ gzip:  0.71 kB
dist/assets/WordDetailView-h7g8UwZr.js                1.40 kB │ gzip:  0.82 kB
dist/assets/DeleteConfirmDialog-CTOterNl.js           1.43 kB │ gzip:  0.74 kB
dist/assets/AppDialog-BChi6ieg.js                     1.47 kB │ gzip:  0.81 kB
dist/assets/CollectionDeckItem-C3lkRyQ5.js            1.94 kB │ gzip:  0.94 kB
dist/assets/CollectionGridItem-BkeSDabU.js            2.13 kB │ gzip:  1.04 kB
dist/assets/DeckGridItem-Be1Q8Hos.js                  2.17 kB │ gzip:  1.07 kB
dist/assets/SignInView-BNLP_gwK.js                    2.44 kB │ gzip:  1.27 kB
dist/assets/CollectionsView-Cn8a2r0K.js               3.01 kB │ gzip:  1.36 kB
dist/assets/ArenaHistoryView-DLFcJaO5.js              3.87 kB │ gzip:  1.78 kB
dist/assets/SignUpView-DDJuy7UH.js                    4.69 kB │ gzip:  2.02 kB
dist/assets/DeckFormDialog-CQdse4Ma.js                4.81 kB │ gzip:  2.04 kB
dist/assets/CollectionFormDialog-BkNtNBnc.js          5.82 kB │ gzip:  2.20 kB
dist/assets/DecksView-Dlxc4wl6.js                     6.43 kB │ gzip:  2.59 kB
dist/assets/DictionaryView-DvVFE_Ty.js                8.38 kB │ gzip:  3.01 kB
dist/assets/MatchReplayDialog-BijJpWXv.js             8.69 kB │ gzip:  3.17 kB
dist/assets/CollectionDetailView-CgunYiEV.js          8.87 kB │ gzip:  3.56 kB
dist/assets/StudioView-CRGfnJB8.js                    9.63 kB │ gzip:  3.01 kB
dist/assets/DeckDetailView-pjbeee_S.js               10.18 kB │ gzip:  3.85 kB
dist/assets/WordOfTheDayCard-B6k1nBYV.js             11.72 kB │ gzip:  4.33 kB
dist/assets/ArenaView-pzLhRQ0k.js                    12.87 kB │ gzip:  4.57 kB
dist/assets/ProfileView-_ZhNnwO2.js                  15.10 kB │ gzip:  4.79 kB
dist/assets/StudioCollectionDetailView-DmwRnlc3.js   15.85 kB │ gzip:  5.45 kB
dist/assets/StudioDeckDetailView-4Ix4bFpa.js         20.12 kB │ gzip:  6.54 kB
dist/assets/ArenaRoomView-RcZCpN0K.js                22.19 kB │ gzip:  6.64 kB
dist/assets/vue-router-BevR2y6g.js                   23.36 kB │ gzip:  9.29 kB
dist/assets/AdminView-CL_EfZPH.js                    30.43 kB │ gzip:  7.83 kB
dist/assets/EditorView-D-qVSyNP.js                   41.36 kB │ gzip: 10.68 kB
dist/assets/runtime-core.esm-bundler-DZo3dYLJ.js     87.35 kB │ gzip: 33.98 kB
dist/assets/index-B9V8nARO.js                       133.02 kB │ gzip: 42.66 kB
dist/assets/api-CYZKxM97.js                         174.40 kB │ gzip: 45.06 kB

✓ built in 8.60s
[PLUGIN_TIMINGS] JavaScript callbacks ran for 7.0s of this 8.6s build (81%).
The slowest callbacks, timed inside each callback (the wait before a callback starts is excluded, the time it awaits is included):
  - plugin unocss:global:build:generate renderChunk (43%, 3.7s, 42 calls)
  - plugin vite:vue transform (15%, 1.3s, 133 calls)
Additional callback time came from the callbacks below and from callbacks under 1s.
1 callback is listed without a time. Its calls overlapped, so the time inside one call includes work from other calls. To find its cost, profile the build with `node --cpu-prof`:
  - plugin vite:css transform (6 calls)
See https://rolldown.rs/reference/InputOptions.checks#bundlertimings for more details.

task: [check] go build .
```
