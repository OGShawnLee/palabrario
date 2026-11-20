# 019 — Spec: Arena Match History & 3NF Replay (`/arena/history`)

- [x] Route `/arena/history` is registered in `app/frontend/src/router/index.ts` pointing to `ArenaHistoryView.vue` with `meta: { requiresAuth: true }` and the `Home / Arena / Match History` breadcrumb.
- [x] `IArenaAPI`, `WailsArenaAdapter`, and `MockArenaAPI` implement `listMatchHistory` and `getMatchReplay` using `@bindings/palabrario/pkg/models/index.js` DTOs.
- [x] `ArenaHistoryView.vue` loads data strictly via `api.arena.listMatchHistory()` (zero hardcoded history arrays) and implements loading, empty, and `role="alert"` error states.
- [x] `MatchReplayDialog.vue` loads `api.arena.getMatchReplay(matchId)` cleanly, displays podium standings (`RN10`/`RN11`), and steps through all `MatchRoundReplay` rounds (`options`, `correct_option`, `explanation`, `ParticipantRoundAnswer` timings and points).
- [x] Zero `@bindings/palabrario/app/app` imports exist in views/components, zero `flag_emoji` or raw dialect codes are rendered, and full `DESIGN.md` monochrome rules are respected.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/019-build-arena-history-route/changelog.md` exists and is populated.
