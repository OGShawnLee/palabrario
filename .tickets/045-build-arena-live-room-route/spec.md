# 045 — Spec: Live Arena Match Room Route (`/arena/room/:roomCode`)

- [x] Route `/arena/room/:roomCode` is registered in `app/frontend/src/router/index.ts` with `meta: { requiresAuth: true }`, `Home / Arena / Room` breadcrumb, and `breadcrumbLeafLabel` synced to `#<roomCode>`.
- [x] `/arena` (`ArenaView.vue`) and `JoinMatchDialog.vue` gate unauthenticated room entry via `/auth/sign-in?redirect=...`, remove the temporary `"Live gameplay is coming soon"` banner, and navigate directly into `/arena/room/:roomCode`.
- [x] `ArenaRoomView.vue` drives all 5 server stages (`WAITING`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`) + `ERROR` + `10s` disconnect/reconnect notice cleanly through `api.arena`, unsubscribing listeners and calling `leaveRoom()` on exit/unmount.
- [x] `ArenaQuestionStage.vue` supports both textual modalities and `WORD_TO_IMAGE` (`RN13`) 4-image grid, `1–4` keyboard shortcuts, live countdown bar, and single-submission answer lock.
- [x] `ArenaPodium.vue` displays final rankings, `RN11` XP labels, `"Inspect Full Replay →"` (wired to `MatchReplayDialog.vue`), and `"← Back to Arena"`.
- [x] Zero `@bindings/palabrario/app/app` imports exist in UI files, zero `flag_emoji` or raw dialect codes (`MX`, `CU`, etc.) are rendered anywhere (participant regions use full names via `regions.ts`), and full `DESIGN.md` monochrome rules are respected.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/045-build-arena-live-room-route/changelog.md` exists and is populated.
