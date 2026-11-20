# 019 — Changelog: Arena Match History & 3NF Replay (`/arena/history`)

## Summary of Changes

1. **Arena API Contract (`app/frontend/src/api/contract/arena.contract.ts`)**
   - Added `listMatchHistory(limit?: number): Promise<MatchSummary[]>` and `getMatchReplay(matchId: string): Promise<MatchReplayDetail | null>` to `IArenaAPI`, using `MatchSummary` and `MatchReplayDetail` from `@bindings/palabrario/pkg/models/index.js`.

2. **Wails Live Adapter (`app/frontend/src/api/live/wails/arena.wails.ts`)**
   - Implemented `listMatchHistory(limit = 20)` delegating to `Wails.ListMatchHistory(limit)`.
   - Implemented `getMatchReplay(matchId)` delegating to `Wails.GetMatchReplay(matchId)`, mapping `404` / `"not found"` errors to `null` while propagating `403` and network errors.

3. **Mock Fixtures & Adapter (`app/frontend/src/api/mock/fixtures/arena.fixture.ts`, `app/frontend/src/api/mock/mock.adapter.ts`)**
   - Added realistic Spanish `mockMatchReplayDetails` (`MatchReplayDetail[]`) and `mockMatchHistorySummaries` (`MatchSummary[]`) covering `DEFINITION_TO_WORD`, `WORD_TO_DEFINITION`, and `WORD_TO_IMAGE` modalities, 6-character alphanumeric `room_code` values (`MX8921`, `CO4410`), explanations (including an empty explanation case), and multi-participant `ParticipantRoundAnswer[]` timings and timeouts.
   - Implemented `MockArenaAPI.listMatchHistory` and `MockArenaAPI.getMatchReplay` with `requireActiveSession()` enforcement.

4. **Router (`app/frontend/src/router/index.ts`)**
   - Updated `/arena/history` (`name: "arena-history"`, `meta.requiresAuth: true`, `Home / Arena / Match History` breadcrumb) to lazy-load `@/views/ArenaHistoryView.vue`.

5. **Match History View (`app/frontend/src/views/ArenaHistoryView.vue`)**
   - Created `ArenaHistoryView.vue` loading `api.arena.listMatchHistory(20)` on mount with loading, empty (`No matches played yet` + `Explore Open Matches →` to `/arena`), and `role="alert"` error + retry states.
   - Rendered `"← Back to Arena"`, `Match History & Replays` heading, and a `border border-light divide-y divide-light bg-white` table displaying `#room_code`, `deck_title`, `tabular-nums` format, top score (`@user_name · pts`), finished timestamp, and `"View Replay →"` (`button-side--light button--small cursor-pointer`) opening `MatchReplayDialog`.

6. **3NF Match Replay Dialog (`app/frontend/src/components/arena/MatchReplayDialog.vue`)**
   - Created `MatchReplayDialog.vue` built on `AppDialog.vue` (`size="2xl"`), supporting `v-model:open`, `matchId`, and optional preloaded `replay`.
   - Implemented loading, `role="alert"` error + retry, and not-found states.
   - Displayed header match format subtitle (`#PIN · deck_title · total_rounds rounds · round_time_sec s`), `border-light` Final Podium with `tabular-nums` scores and full region names mapped via `REGIONS` in `src/data/regions.ts`, `md:` left round rail + mobile `Previous` / `Next` controls, active round options (including 2×2 `WORD_TO_IMAGE` grid) highlighting `correct_option` with `border-main`, `v-if="activeRound.explanation"` `"Explanation"` block, and participant responses breakdown (`@user_name`, mapped region name, selected option or `"No answer"`, `time_spent_ms` in `ms`, and `+points_earned pts`).

## Verification

### Forbidden Patterns Check
Command:
```powershell
Select-String -Path "app/frontend/src/views/ArenaHistoryView.vue","app/frontend/src/components/arena/MatchReplayDialog.vue" -Pattern "flag_emoji|@bindings/palabrario/app/app"
```
Result: Exit code `0` (no matches).

### `wails3 task check` (from `app/`)
Command:
```powershell
Set-Location app; wails3 task check
```
Result: Exit code `0`.

```text
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 41.0028053s.
 INFO  Output directory: C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario\app\frontend\bindings
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
vite v8.3.5 building client environment for production...
transforming...
✓ 2525 modules transformed.
[unocss] Fetching web fonts: https://api.fontshare.com/v2/css?f[]=satoshi@1&display=swap
rendering chunks...
[unocss] Web fonts fetched.
computing gzip size...
dist/index.html                                       0.78 kB │ gzip:  0.43 kB
dist/assets/ArenaView-7b34CdqZ.css                    0.31 kB │ gzip:  0.18 kB
dist/assets/index-DPtUTXIJ.css                       29.13 kB │ gzip:  6.29 kB
dist/assets/check-BfhvYDxF.js                         0.12 kB │ gzip:  0.14 kB
dist/assets/plus-DvneEn22.js                          0.15 kB │ gzip:  0.15 kB
dist/assets/lock-dQ1FoGfV.js                          0.20 kB │ gzip:  0.19 kB
dist/assets/bookmark-CvfhTcZp.js                      0.23 kB │ gzip:  0.19 kB
dist/assets/regions-D_2zLcSX.js                       0.24 kB │ gzip:  0.15 kB
dist/assets/SettingsView-CwcizSvV.js                  0.34 kB │ gzip:  0.26 kB
dist/assets/AuthHeader-NB5iDFPD.js                    0.39 kB │ gzip:  0.28 kB
dist/assets/FormField-CPLsgf3W.js                     0.52 kB │ gzip:  0.35 kB
dist/assets/trash-2-DN-UuNoF.js                       0.55 kB │ gzip:  0.32 kB
dist/assets/createLucideIcon-Bgk0xl7Z.js              1.21 kB │ gzip:  0.71 kB
dist/assets/WordDetailView-DXrXzrJo.js                1.35 kB │ gzip:  0.79 kB
dist/assets/DeleteConfirmDialog-CQ5MlRQs.js           1.43 kB │ gzip:  0.74 kB
dist/assets/AppDialog-B2qkLRq6.js                     1.47 kB │ gzip:  0.81 kB
dist/assets/CollectionDeckItem-oGnJzF2T.js            1.93 kB │ gzip:  0.93 kB
dist/assets/CollectionGridItem-DV2hYCLZ.js            2.12 kB │ gzip:  1.03 kB
dist/assets/DeckGridItem-CeZ-z55q.js                  2.16 kB │ gzip:  1.07 kB
dist/assets/SignInView-DyGvKN5I.js                    2.42 kB │ gzip:  1.26 kB
dist/assets/CollectionsView-CwAnx7A0.js               2.97 kB │ gzip:  1.34 kB
dist/assets/SignUpView-DqHwv30E.js                    4.69 kB │ gzip:  2.01 kB
dist/assets/DeckFormDialog-DB9p-2X2.js                4.81 kB │ gzip:  2.04 kB
dist/assets/CollectionFormDialog-BE_V6ovV.js          5.82 kB │ gzip:  2.20 kB
dist/assets/DecksView-C8eIl_3q.js                     6.39 kB │ gzip:  2.57 kB
dist/assets/DictionaryView-8vrQXY_z.js                8.34 kB │ gzip:  2.98 kB
dist/assets/CollectionDetailView-ln9-lM35.js          8.83 kB │ gzip:  3.54 kB
dist/assets/StudioView-BOQfwkzj.js                    9.60 kB │ gzip:  2.99 kB
dist/assets/DeckDetailView-CwOQX4EM.js               10.14 kB │ gzip:  3.84 kB
dist/assets/WordOfTheDayCard-C4_yRBZr.js             11.68 kB │ gzip:  4.31 kB
dist/assets/ArenaHistoryView-yysCTPa5.js             12.27 kB │ gzip:  4.18 kB
dist/assets/ArenaView-DI93Jrd2.js                    12.85 kB │ gzip:  4.57 kB
dist/assets/ProfileView-CUEmpCWa.js                  15.06 kB │ gzip:  4.77 kB
dist/assets/StudioCollectionDetailView-DIg1c8PO.js   15.78 kB │ gzip:  5.42 kB
dist/assets/StudioDeckDetailView-Bzjjs1fK.js         20.05 kB │ gzip:  6.51 kB
dist/assets/runtime-core.esm-bundler-DZo3dYLJ.js     87.35 kB │ gzip: 33.98 kB
dist/assets/index-Cnn-dJjr.js                       130.78 kB │ gzip: 42.21 kB
dist/assets/api-BIOPagb9.js                         140.28 kB │ gzip: 39.46 kB

✓ built in 18.88s
task: [check] go build .
```
