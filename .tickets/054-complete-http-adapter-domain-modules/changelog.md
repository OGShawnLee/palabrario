# Changelog — Ticket 054: Complete `HTTPAdapter` Domain Modules & Arena WebSocket

## Summary

Replaced the 7 remaining Ticket `054` stubs in `HTTPAdapter` with full HTTP and WebSocket implementations matching `WailsAdapter` and `core-service` / `image-service` / `realtime-service` contracts.

## Files Created / Modified

- Created [app/frontend/src/api/live/http/dictionary.http.ts](../../app/frontend/src/api/live/http/dictionary.http.ts):
  - Implemented `HTTPDictionaryAdapter` (`IDictionaryAPI`) for regions, word of the day, search, word detail, word/sense/example CRUD, semantic concepts, and sense-concept linking.
  - Normalized `null` list responses to `[]` and mapped `404` on `getWordById` / `getWordOfTheDay` to `null` while rethrowing other `HTTPAPIError`s.
- Created [app/frontend/src/api/live/http/studio.http.ts](../../app/frontend/src/api/live/http/studio.http.ts):
  - Implemented `HTTPStudioAdapter` (`IStudioAPI`) for collections, studio collections, decks, studio decks, deck items, saved decks/collections, and FTS search.
  - Normalized `null` lists, `region_names`, `items`, and `decks` arrays to `[]`, and mapped `404` on `getCollection` and `getDeck` to `null` while rethrowing `403`/`409` and other `HTTPAPIError`s.
- Created [app/frontend/src/api/live/http/mastery.http.ts](../../app/frontend/src/api/live/http/mastery.http.ts):
  - Implemented `HTTPMasteryAdapter` (`IMasteryAPI`) for SM-2 study sessions, card review submissions, mastery dashboard, mastery items, and XP ledger, normalizing `null` arrays to `[]`.
- Created [app/frontend/src/api/live/http/curation.http.ts](../../app/frontend/src/api/live/http/curation.http.ts):
  - Implemented `HTTPCurationAdapter` (`ICurationAPI`) for pending quorum queue, my proposals, proposal detail (`404 -> null`), quorum votes, admin state overrides, and content reports, normalizing `null` arrays to `[]`.
- Created [app/frontend/src/api/live/http/governance.http.ts](../../app/frontend/src/api/live/http/governance.http.ts):
  - Implemented `HTTPGovernanceAdapter` (`IGovernanceAPI`) for invitation ticket redemption, editor promotion requests, invitation ticket management, user listing, and role/status updates.
  - Added token rotation handling in `redeemInvitationTicket`: updates tokens directly if an auth envelope (`{ user, token/access_token, refresh_token }`) is returned, or triggers `refreshSessionSingleFlight()` when a refresh token exists so JWT role claims update immediately.
- Created [app/frontend/src/api/live/http/media.http.ts](../../app/frontend/src/api/live/http/media.http.ts):
  - Implemented `HTTPMediaAdapter` (`IMediaAPI`) converting `bytes: number[]` into a `Blob` inside `FormData` (`category`, `file`) and `POST`ing to `/api/v1/images/upload` via `requestJSON` (`baseUrl: "image"`) with Bearer auth and single-flight `401` refresh retry.
- Created [app/frontend/src/api/live/http/arena.http.ts](../../app/frontend/src/api/live/http/arena.http.ts):
  - Implemented `HTTPArenaAdapter` (`IArenaAPI`) for Arena REST endpoints (`listPublicWaitingMatches`, `prepareMatch`, `findMatchRoom` with `404 -> null`, `joinMatch`, `listMatchHistory`, `getMatchReplay` with `404 -> null`) and native browser `WebSocket` room client (`connectRoom`, `startMatch`, `submitAnswer`, `disconnectRoom`, `leaveRoom`, `onRoomEvent`, `onRoomClosed`) targeting `/ws/arena/{roomCode}?token=...` via `buildRealtimeWsUrl`.
- Modified [app/frontend/src/api/live/http/http.adapter.ts](../../app/frontend/src/api/live/http/http.adapter.ts):
  - Wired all 8 domain adapters (`arena`, `auth`, `curation`, `dictionary`, `governance`, `mastery`, `media`, `studio`) onto `HTTPAdapter`.

## Verification

Executed `wails3 task check` from `app/` (exited with code `0`):

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 4.9267076s.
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
dist/index.html                                       0.84 kB │ gzip:  0.43 kB
dist/assets/SettingsView-Ba_LO7lA.css                 0.05 kB │ gzip:  0.07 kB
dist/assets/WordOfTheDayCard-sDzvyLIB.css             0.05 kB │ gzip:  0.07 kB
dist/assets/EditorView-C1_qcWsz.css                   0.09 kB │ gzip:  0.09 kB
dist/assets/ArenaView-7b34CdqZ.css                    0.31 kB │ gzip:  0.18 kB
dist/assets/index-DWKor7FN.css                       31.88 kB │ gzip:  6.74 kB
dist/assets/check-AgoqZasZ.js                         0.12 kB │ gzip:  0.14 kB
dist/assets/plus-BDQaXglZ.js                          0.15 kB │ gzip:  0.15 kB
dist/assets/lock-DpFq4lpj.js                          0.20 kB │ gzip:  0.19 kB
dist/assets/bookmark-BmBNx3ZP.js                      0.23 kB │ gzip:  0.19 kB
dist/assets/upload-NGVmUARb.js                        0.23 kB │ gzip:  0.19 kB
dist/assets/copy-BHJ3MBxI.js                          0.23 kB │ gzip:  0.21 kB
dist/assets/regions-D_2zLcSX.js                       0.24 kB │ gzip:  0.15 kB
dist/assets/external-link-XOWqin8B.js                 0.25 kB │ gzip:  0.19 kB
dist/assets/pencil-SYcyMN_i.js                        0.27 kB │ gzip:  0.22 kB
dist/assets/trash-2-0DRo_nwU.js                       0.32 kB │ gzip:  0.21 kB
dist/assets/AuthHeader-CVvqxJo5.js                    0.37 kB │ gzip:  0.27 kB
dist/assets/FormField-C_uVofl8.js                     0.50 kB │ gzip:  0.34 kB
dist/assets/web-CY2tRhqg.js                           1.19 kB │ gzip:  0.54 kB
dist/assets/createLucideIcon-DApZ_djl.js              1.19 kB │ gzip:  0.70 kB
dist/assets/WordDetailView-CAEJ8iYN.js                1.34 kB │ gzip:  0.79 kB
dist/assets/DeleteConfirmDialog-DDTJ5cv9.js           1.41 kB │ gzip:  0.73 kB
dist/assets/AppDialog-XJKoZ38y.js                     1.45 kB │ gzip:  0.80 kB
dist/assets/CollectionDeckItem-DjGSOSEW.js            1.92 kB │ gzip:  0.93 kB
dist/assets/CollectionGridItem-DuY5Y2U3.js            2.11 kB │ gzip:  1.03 kB
dist/assets/DeckGridItem--XXEoPa4.js                  2.14 kB │ gzip:  1.07 kB
dist/assets/SignInView-CPFpw5Sn.js                    2.41 kB │ gzip:  1.25 kB
dist/assets/CollectionsView-CXUp2Fxk.js               2.96 kB │ gzip:  1.33 kB
dist/assets/ArenaHistoryView-CkUkf0_L.js              3.81 kB │ gzip:  1.76 kB
dist/assets/SignUpView-Dt6FS4OD.js                    4.67 kB │ gzip:  2.01 kB
dist/assets/DeckFormDialog-DuR1Ie_s.js                4.76 kB │ gzip:  2.01 kB
dist/assets/CollectionFormDialog-C13eUmuB.js          5.77 kB │ gzip:  2.17 kB
dist/assets/DecksView-CykS3Mir.js                     6.38 kB │ gzip:  2.57 kB
dist/assets/dist-CpWaZwbA.js                          7.28 kB │ gzip:  2.95 kB
dist/assets/DictionaryView-DGZ-Ye39.js                8.33 kB │ gzip:  3.00 kB
dist/assets/MatchReplayDialog-D5bFJO4r.js             8.64 kB │ gzip:  3.14 kB
dist/assets/CollectionDetailView-eCikc_nU.js          8.82 kB │ gzip:  3.54 kB
dist/assets/StudioView-C1GFZe0u.js                    9.58 kB │ gzip:  2.99 kB
dist/assets/DeckDetailView-D0C9lXvc.js               10.13 kB │ gzip:  3.83 kB
dist/assets/ArenaView-BAZsLTFO.js                    12.82 kB │ gzip:  4.58 kB
dist/assets/ProfileView-DT-6k32x.js                  15.05 kB │ gzip:  4.76 kB
dist/assets/StudioCollectionDetailView-CBrY3fVC.js   15.80 kB │ gzip:  5.42 kB
dist/assets/WordOfTheDayCard-C_9SxQxD.js             17.43 kB │ gzip:  5.97 kB
dist/assets/StudioDeckDetailView-D87LKjDu.js         20.07 kB │ gzip:  6.53 kB
dist/assets/ArenaRoomView-CahCYx3v.js                22.14 kB │ gzip:  6.56 kB
dist/assets/SettingsView-DZhANH6N.js                 22.28 kB │ gzip:  6.55 kB
dist/assets/vue-router-D7xEK9X-.js                   23.34 kB │ gzip:  9.27 kB
dist/assets/AdminView-Ce2CMPJE.js                    30.19 kB │ gzip:  7.64 kB
dist/assets/EditorView-DYnFv-rC.js                   41.13 kB │ gzip: 10.61 kB
dist/assets/index-lPdmszaw.js                       131.67 kB │ gzip: 42.11 kB
dist/assets/api-DqbBBdnY.js                         281.03 kB │ gzip: 83.90 kB

✓ built in 5.31s
[PLUGIN_TIMINGS] JavaScript callbacks ran for 4.5s of this 5.3s build (86%).
The slowest callbacks, timed inside each callback (the wait before a callback starts is excluded, the time it awaits is included):
  - plugin vite:vue transform (28%, 1.5s, 138 calls)
  - plugin unocss:global:build:generate renderChunk (24%, 1.3s, 45 calls)
Additional callback time came from the callbacks below and from callbacks under 1s.
1 callback is listed without a time. Its calls overlapped, so the time inside one call includes work from other calls. To find its cost, profile the build with `node --cpu-prof`:
  - plugin vite:css transform (8 calls)
See https://rolldown.rs/reference/InputOptions.checks#bundlertimings for more details.

task: [check] go build .
```
