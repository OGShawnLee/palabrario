# Changelog — Ticket 045: Live Arena Match Room Route (`/arena/room/:roomCode`)

## Summary

Implemented the `/arena/room/:roomCode` live multiplayer room route, updated `/arena` and `JoinMatchDialog.vue` to auth-gate and navigate directly into live rooms, and built the 5-stage monochrome Swiss-broadsheet Arena room UI (`WAITING`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`) with `ERROR` and `10s` disconnect/reconnect handling.

## Files Created

- `app/frontend/src/views/ArenaRoomView.vue`
  - Normalizes and validates 6-character `:roomCode` params, syncs `breadcrumbLeafLabel` to `#${roomCode}` (resetting on error/unmount), and drives the `CONNECTING` → `WAITING` → `COUNTDOWN` → `QUESTION` → `ROUND_RESULT` → `PODIUM` / `ERROR` state machine.
  - Subscribes to `api.arena.onRoomEvent` and `api.arena.onRoomClosed` before calling `api.arena.connectRoom(code)`, cleans up listeners and calls `api.arena.leaveRoom()` on explicit `"Leave Room"` or `onBeforeUnmount`.
  - Ignores expected post-`PODIUM` socket closures and deliberate local exits; surfaces a soft reconnect banner with a manual `"Reconnect"` action on unexpected mid-match disconnects (`RNF-CON-02` 10s grace window).
- `app/frontend/src/components/arena/ArenaRoomLobby.vue`
  - Renders the `WAITING` stage on a soft `border-light bg-white` card with `"Waiting Room · N / 8 players"`, `#ROOM_CODE` with copy-PIN feedback, numbered `01..08` roster rows using `REGIONS` full region names (no `flag_emoji` or raw dialect codes), `Host` badge, `Ready` / `Reconnecting...` status, and dynamic `isHost` computation for `Start Match` vs `"Waiting for @host to start..."`.
- `app/frontend/src/components/arena/ArenaQuestionStage.vue`
  - Renders the `QUESTION` stage with `Round X / Y`, sentence-case modality badge, local `Date.now()`-driven countdown bar & seconds, prompt, 4 options with `1–4` keyboard shortcuts, `WORD_TO_IMAGE` 2×2 sharp grid with image load fallback, single-submission lock (`"Answer locked — waiting for players..."`), and compact live standings.
- `app/frontend/src/components/arena/ArenaRoundResult.vue`
  - Renders `ROUND_RESULT` revealing `correct_option`, highlighting the player's pick vs correct option (text and `WORD_TO_IMAGE`), plain `"Explanation"` block, and updated `Leaderboard`.
- `app/frontend/src/components/arena/ArenaPodium.vue`
  - Renders `PODIUM` with final ranked standings (`1st`, `2nd`, `3rd`, ...), `RN11` XP tags (`+150 XP`, `+100 XP`, `+75 XP`, `+40 XP`), `"Inspect Full Replay →"` wired to `MatchReplayDialog.vue`, and `"← Back to Arena"`.

## Files Modified

- `app/frontend/src/router/index.ts`
  - Registered `/arena/room/:roomCode` (`name: "arena-room"`, `requiresAuth: true`, `Home / Arena / Room` breadcrumb).
- `app/frontend/src/views/ArenaView.vue`
  - Removed the temporary `currentMatch` `"Live gameplay is coming soon"` banner, auth-gated `join` to redirect guests to `/auth/sign-in?redirect=/arena/room/${code}`, and navigated to `/arena/room/${code}` on join/create.
- `app/frontend/src/components/arena/JoinMatchDialog.vue`
  - Auth-gated `joinRoom()` for guests (closing the dialog and redirecting to `/auth/sign-in?redirect=/arena/room/${code}`).

## Verification

- Checked all modified/created Arena UI files for `@bindings/palabrario/app/app` and `flag_emoji`: 0 matches.
- Ran `wails3 task check` from `app/`:
  - `wails3 generate bindings -clean=true -ts`: succeeded (`264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models`).
  - `bun run --cwd frontend type-check` (`vue-tsc --noEmit`): passed.
  - `bun run --cwd frontend build` (`vite build --mode production`): succeeded (`ArenaRoomView-BsRPL-AV.js` built).
  - `go build .`: succeeded.
  - Exit code: `0`.
