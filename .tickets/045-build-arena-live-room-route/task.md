# 045 — Build Live Arena Match Room Route (`/arena/room/:roomCode`)

| Field | Value |
| :--- | :--- |
| **ID** | 045 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 3 of 4 for the Arena suite (`019`, `044`–`046`; depends on `019` and `044`). Registers `/arena/room/:roomCode` (`requiresAuth`), updates `/arena` Lobby & `JoinMatchDialog.vue` to navigate directly into live rooms (replacing the temporary `"Live gameplay is coming soon"` banner), and implements the 5-stage real-time multiplayer room UI (`WAITING`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`) in Palabrario's monochrome Swiss-broadsheet design system.

## Scope

May create or edit:
- `app/frontend/src/router/index.ts` (register `/arena/room/:roomCode` with `requiresAuth` and breadcrumb)
- `app/frontend/src/views/ArenaView.vue` (auth-gate join/create flows and navigate to `/arena/room/:roomCode`; remove `"Live gameplay is coming soon"` banner)
- `app/frontend/src/components/arena/JoinMatchDialog.vue` (auth-gate join action if anonymous and emit/navigate cleanly)
- `app/frontend/src/views/ArenaRoomView.vue` (create: main room state machine + WS lifecycle + `10s` reconnect banner + error state)
- `app/frontend/src/components/arena/ArenaRoomLobby.vue` (create: `#PIN` share header, up to 8 participants roster, Host `Start Match` vs waiting bar)
- `app/frontend/src/components/arena/ArenaQuestionStage.vue` (create: round timer bar, modality badge, prompt, 4-option text & `WORD_TO_IMAGE` 2×2 grid, `1–4` keyboard shortcuts, live scoreboard)
- `app/frontend/src/components/arena/ArenaRoundResult.vue` (create: answer reveal, pedagogical `explanation`, updated ranked leaderboard)
- `app/frontend/src/components/arena/ArenaPodium.vue` (create: final standings, `RN11` XP badges, `"Inspect Full Replay →"` reusing `MatchReplayDialog.vue`, `"Back to Arena"`)
- `.tickets/045-build-arena-live-room-route/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/api/`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/arena_service.md](../../.routing/services/arena_service.md) (`ROOM_STATE`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`, `ERROR`, `RN10`, `RN11`, `RN13`, `RNF-CON-02`).
- [app/frontend/src/api/contract/arena.contract.ts](../../app/frontend/src/api/contract/arena.contract.ts) (from Ticket `044`).
- [app/frontend/src/components/arena/MatchReplayDialog.vue](../../app/frontend/src/components/arena/MatchReplayDialog.vue) (from Ticket `019`).
- [app/frontend/src/components/ui/AppBreadcrumb.vue](../../app/frontend/src/components/ui/AppBreadcrumb.vue) (`breadcrumbLeafLabel`) and [app/frontend/src/composables/useAuth.ts](../../app/frontend/src/composables/useAuth.ts).
- [app/frontend/src/data/regions.ts](../../app/frontend/src/data/regions.ts) (map `dialect_code` → full region name; **strictly never render `flag_emoji` or raw dialect codes**).

## Task

1. **Register `/arena/room/:roomCode` in [router/index.ts](../../app/frontend/src/router/index.ts):**
   - Route name `arena-room`, `meta: { requiresAuth: true, breadcrumb: [{ label: "Home", to: "/" }, { label: "Arena", to: "/arena" }, { label: "Room" }] }`.
   - Dynamically update `breadcrumbLeafLabel` to `#${roomCode}` while inside the room and reset on error or `onUnmounted`.

2. **Wire `/arena` Lobby Entry Points (`ArenaView.vue`, `JoinMatchDialog.vue`):**
   - Ensure guests clicking `Join` in `PublicRoomsTable` or `Join Room →` in `JoinMatchDialog` redirect to `/auth/sign-in?redirect=/arena/room/${roomCode}` (matching `handleCreateRoom`).
   - On `onCreated` / `onJoined` / `join`, navigate to `/arena/room/${roomCode}` and remove the temporary `currentMatch` `"Live gameplay is coming soon"` banner from `ArenaView.vue`.

3. **Build `ArenaRoomView.vue` (Connection Lifecycle & 5-Stage State Machine):**
   - Validate `:roomCode` (normalize uppercase 6-char code), subscribe to `api.arena.onRoomEvent` and `api.arena.onRoomClosed`, and call `await api.arena.connectRoom(roomCode)` on mount.
   - Clean up listeners and invoke `void api.arena.leaveRoom()` on `onBeforeUnmount` and explicit `"Leave Room"` clicks.
   - **Expected Post-Match Closure (`room.go:642-648`):** `realtime-service` closes sockets right after broadcasting `PODIUM`. Ignore `onRoomClosed` once `PODIUM` has been received or after an explicit local `"Leave Room"`, so the Podium never flashes a false disconnect alert.
   - Handle unexpected mid-match `onRoomClosed` gracefully: surface a soft-bordered disconnect banner with manual `"Reconnect"` retry button (`RNF-CON-02` `10s` grace window) before falling back to an error recovery state if reconnection fails.
   - Handle `ERROR` events and connection failures (`Room unavailable`, `Room full`, `Match already in progress`) with monochrome `role="alert"` panel + `"← Back to Arena"`.

4. **Build Room Stage Components (`DESIGN.md` Soft-Card & Hairline Compliant):**
   - Use soft `border-light` (`#F5F5F5`) on elevated `bg-white` / `bg-ground` cards and panels; reserve `border-main` strictly for primary CTAs, active selections, and alerts.
   - **`ArenaRoomLobby.vue` (`WAITING`):**
     - Soft elevated surface (`border border-light bg-white` or open editorial container on `bg-ground` — NO heavy black outer box or duplicated counters).
     - Displays deck title (`text-3xl sm:text-4xl font-black text-main`), `#ROOM_CODE` with copy-PIN `button-icon` / `badge` feedback, format (`total_rounds rounds · round_time_sec s`), and player counter ONCE (`participants.length / 8 players`).
     - Roster uses `border border-light divide-y divide-light bg-white` listing numbered rows (`01..08`) with `@user_name`, mapped full region name via `regions.ts` (never `flag_emoji` or ISO code), `Host` badge (`badge-side` on `is_host`), and `Ready` / `Reconnecting...` (`is_ready`).
     - Compute `isHost` dynamically from `roomState.participants` (`participant.id_user === currentUser?.id_user && participant.is_host`) so live Host succession on disconnect updates controls immediately: Host sees soft `Leave Room` (`button-side--light`) + primary `Start Match` (`button-main`); non-hosts see `"Waiting for @host to start..."` alongside `Leave Room` (cutting redundant `"You're the host"` / `"5 spots open"` / `"Only the host can start"` filler).
   - **`COUNTDOWN` View:**
     - `realtime-service` emits `COUNTDOWN` (`{ seconds: 3 }`) once without per-second ticks; run a clean local `1s` decrement interval (`3 · 2 · 1`, cleared on `QUESTION` / unmount).
     - Render an inverted monochrome focus panel (`bg-main text-white border border-light` or full-width stage block) displaying `"Get ready"`, giant `tabular-nums` digit (`3` -> `2` -> `1`), deck title, and `"{total_rounds} rounds · {round_time_sec}s timer · {participants.length} players"` (omitting redundant `"All players start together."` footer chrome).
   - **`ArenaQuestionStage.vue` (`QUESTION`):**
     - `realtime-service` emits `QUESTION` once with `time_limit_secs`; drive the smooth progress bar & remaining-seconds countdown locally from reception timestamp (`Date.now()`), resetting cleanly on each new round.
     - Round counter (`Round X / Y` `tabular-nums`), modality label (human-readable sentence case, e.g., `Definition → Word`, `Word → Definition`, `Sentence completion`, `Regional equivalent`, `Register & tone`, `Word → Image`), prompt text, and 4 interactive option buttons (`1–4` keyboard shortcuts).
     - When `modality === "WORD_TO_IMAGE"`, renders a sharp `rounded-none` 2×2 grid of the 4 option image URLs with alt text (`Option 1..4`) and image load fallback.
     - After `api.arena.submitAnswer(roundNumber, option)`, locks options and displays `"Answer locked — waiting for players..."` alongside compact live standings.
   - **`ArenaRoundResult.vue` (`ROUND_RESULT`):**
     - Reveals `correct_option`, highlights the player's choice vs correct answer, renders plain `"Explanation"` block (`v-if="roundResult.explanation"`), and displays the updated `Leaderboard`.
   - **`ArenaPodium.vue` (`PODIUM`):**
     - Displays final ranked standings (`1st`, `2nd`, `3rd` + all participants) with `tabular-nums` scores and `RN11` XP reward tags (`+150 XP`, `+100 XP`, `+75 XP`, `+40 XP`).
     - Includes `"Inspect Full Replay →"` (opening `MatchReplayDialog.vue` with `summary.id_match` when non-empty) and `"← Back to Arena"`.

5. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `045` for the Live Arena Match Room route (`/arena/room/:roomCode`) and 5-stage multiplayer UI.
- Implemented `/arena/room/:roomCode` (`ArenaRoomView.vue`, `ArenaRoomLobby.vue`, `ArenaQuestionStage.vue`, `ArenaRoundResult.vue`, `ArenaPodium.vue`), updated `/arena` (`ArenaView.vue`, `JoinMatchDialog.vue`) auth gates and navigation, synced `breadcrumbLeafLabel`, and passed `wails3 task check` (`0`).
