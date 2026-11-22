# 046 — Review & UI/UX Audit: Arena Suite (`019`, `044`, `045`)

- **Verdict:** `CHANGES_REQUESTED` *(Infrastructure gate blocker only — zero code, contract, or UI/UX defects found in Tickets `019`, `044`, or `045`)*
- **Reviewer:** Antigravity (Read-Only Review Gate)
- **Date:** 2026-11-21

> **Summary:** All code-level, contract-parity, auth-guard, WebSocket-lifecycle, business-rule (`RN10`, `RN11`, `RN13`, `RNF-CON-02`), and `DESIGN.md` / `ui-ux-audit` checks across `app/`, `realtime-service/`, and `app/frontend/` **passed** cleanly (`app` `-race`, `realtime-service` `-race`, `wails3 task check`, and `core-service` non-DB unit test `TestFormatFallbackWordToDefinition_NoFlagsOrRegionCodes` all exited `0`). However, the required `core-service` DB integration suite (`go test -race -count=1 ./internal/service/...` against `127.0.0.1:5433`) exited with code `1` due to `postgres-test` (`:5433`) timing out (`context deadline exceeded`). Re-run that suite once `:5433` is healthy to clear the final gate.

---

## 1. Command & Test Gate Results

| Check | Command | Exit Code | Result |
| :--- | :--- | :---: | :--- |
| `app` Go `-race` tests | `Set-Location app; go test -race -v ./...` | `0` | **PASS** (`ok palabrario/app 6.598s`, all 19 tests passed) |
| `realtime-service` Go `-race` tests | `Set-Location realtime-service; go test -race -v ./...` | `0` | **PASS** (`internal/api` `3.096s`, `internal/config` `1.798s`, `internal/service` `3.457s`) |
| `wails3 task check` | `Set-Location app; wails3 task check` | `0` | **PASS** (`wails3 generate bindings -clean=true -ts`, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`) |
| `core-service` non-DB unit test | `Set-Location core-service; go test -race -v ./internal/service/... -run TestFormatFallbackWordToDefinition` | `0` | **PASS** (`TestFormatFallbackWordToDefinition_NoFlagsOrRegionCodes`, `4.574s`) |
| `core-service` full `-race` suite (`:5433`) | `Set-Location core-service; go test -race -count=1 ./internal/service/...` | `1` | **FAIL (DB Timeout)** — First run: 2 DB tests (`TestArenaCatalogService_LimitsAndValidation`, `TestDictionaryService_ExploreAndProposal`) failed with `context deadline exceeded` (`179.948s`). Isolated re-run: all 31 DB tests timed out at `10.00s` with `Contenedor postgres-test (:5433) no disponible (context deadline exceeded)` even though `Test-NetConnection 127.0.0.1 -Port 5433` returned `True`. |

<details>
<summary>Verbatim Command Outputs</summary>

```text
# app (go test -race -v ./...)
=== RUN   TestConnectArenaRoom_404And403ErrorMapping
    --- PASS: TestConnectArenaRoom_404And403ErrorMapping/404_room_unavailable (0.06s)
    --- PASS: TestConnectArenaRoom_404And403ErrorMapping/403_forbidden_origin_or_access (0.02s)
=== RUN   TestConnectArenaRoom_401RefreshAndRetrySuccess
--- PASS: TestConnectArenaRoom_401RefreshAndRetrySuccess (0.06s)
=== RUN   TestConnectArenaRoom_401EvictsSessionWhenRefreshSucceedsButRoomStillRejects
--- PASS: TestConnectArenaRoom_401EvictsSessionWhenRefreshSucceedsButRoomStillRejects (0.03s)
=== RUN   TestFindMatchRoom_ListMatchHistory_And_GetMatchReplay
--- PASS: TestFindMatchRoom_ListMatchHistory_And_GetMatchReplay (0.03s)
...
=== RUN   TestConnectArenaRoomUsesAuthorizationBearerHeader
--- PASS: TestConnectArenaRoomUsesAuthorizationBearerHeader (0.07s)
=== RUN   TestFindMatchRoomUsesAPIErrorNotFoundAndNetworkErrorSanitized
--- PASS: TestFindMatchRoomUsesAPIErrorNotFoundAndNetworkErrorSanitized (0.02s)
...
PASS
ok  	palabrario/app	6.598s
```

```text
# realtime-service (go test -race -v ./...)
=== RUN   TestAPIRoutes
--- PASS: TestAPIRoutes (0.06s)
=== RUN   TestWebSocketOriginAndLowercaseBearer
--- PASS: TestWebSocketOriginAndLowercaseBearer (0.03s)
PASS
ok  	palabrario/realtime-service/internal/api	3.096s
...
PASS
ok  	palabrario/realtime-service/internal/config	1.798s
=== RUN   TestCalculateRoundPoints_RN10
--- PASS: TestCalculateRoundPoints_RN10 (0.00s)
=== RUN   TestActiveRoom_Max8Participants
--- PASS: TestActiveRoom_Max8Participants (0.11s)
=== RUN   TestActiveRoom_ReconnectWithinWindow_And_HostSuccession
--- PASS: TestActiveRoom_ReconnectWithinWindow_And_HostSuccession (0.28s)
=== RUN   TestActiveRoom_FullMatchFlow_And_BatchFlushS2S
--- PASS: TestActiveRoom_FullMatchFlow_And_BatchFlushS2S (0.11s)
PASS
ok  	palabrario/realtime-service/internal/service	3.457s
```

```text
# core-service (go test -race -v ./internal/service/... -run TestFormatFallbackWordToDefinition)
=== RUN   TestFormatFallbackWordToDefinition_NoFlagsOrRegionCodes
--- PASS: TestFormatFallbackWordToDefinition_NoFlagsOrRegionCodes (0.00s)
PASS
ok  	palabrario/core-service/internal/service	4.574s

# core-service (go test -race -count=1 ./internal/service/...) — isolated run
--- FAIL: TestArenaCatalogService_LimitsAndValidation (10.00s)
    arena_service_test.go:82: Contenedor postgres-test (:5433) no disponible (context deadline exceeded). Levántalo con 'task test:up' o ejecuta 'task test'
... (all 31 DB tests timed out at 10.00s)
FAIL
FAIL	palabrario/core-service/internal/service	313.151s
FAIL
```

```text
# app (wails3 task check)
task: [bindings] wails3 generate bindings -clean=true -ts
Wails v3.0.0 › Generate Bindings
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 4.3288649s.
task: [check] bun run --cwd frontend type-check
$ vue-tsc --noEmit
task: [check] bun run --cwd frontend build
$ vite build --mode production
✓ 2563 modules transformed.
✓ built in 8.55s
task: [check] go build .
# Exit code: 0
```

</details>

---

## 2. Contract, BFF & Mock Parity Audit (`019`, `044`)

- **Contract (`IArenaAPI`):** `app/frontend/src/api/contract/arena.contract.ts:12-33` defines `ArenaRoomEvent` (`ROOM_STATE`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`, `ERROR`) and all 12 `IArenaAPI` methods (`listPublicWaitingMatches`, `prepareMatch`, `findMatchRoom`, `joinMatch`, `listMatchHistory`, `getMatchReplay`, `connectRoom`, `startMatch`, `submitAnswer`, `leaveRoom`, `onRoomEvent`, `onRoomClosed`) importing DTOs directly from `@bindings/palabrario/pkg/models/index.js`.
- **Wails BFF & Live Adapter:**
  - `app/app_arena.go:21-254` implements all REST and WebSocket bindings (`PrepareMatch`, `JoinArenaMatch`, `FindMatchRoom`, `ListMatchHistory`, `ListPublicWaitingMatches`, `GetMatchReplay`, `ConnectArenaRoom`, `StartArenaMatch`, `SubmitArenaAnswer`, `LeaveArenaRoom`). `ConnectArenaRoom` (`app/app_arena.go:102-204`) uses `Authorization: Bearer` headers, performs single-flight `401` refresh + retry, maps `404` and `403` cleanly, and emits `auth:expired` on unrecoverable `401`.
  - `app/frontend/src/api/live/wails/arena.wails.ts:78-157` implements `IArenaAPI`, normalizes `arena:ws_message` payloads via `*.createFrom(...)`, maps `404` on `getMatchReplay` to `null`, and guards `Events.On` with `isWailsRuntime()`.
- **Mock Parity:**
  - `app/frontend/src/api/mock/mock.adapter.ts:2537-2777` (`MockArenaAPI`) and `app/frontend/src/api/mock/mock.arena-socket.ts:429-867` (`MockArenaSocket`) implement full `IArenaAPI` parity, enforcing `requireActiveSession()` in `prepareMatch`, `joinMatch`, `connectRoom`, `listMatchHistory`, and `getMatchReplay`.
- **Forbidden Imports / Promises:**
  - Zero `$CancellablePromise` occurrences in `views/`, `components/`, `composables/`, or `api/contract/`.
  - Zero `@bindings/palabrario/app/app` imports in `views/`, `composables/`, or `components/arena/*` (only `app/frontend/src/components/WindowBar.vue:2` imports `OnClose, OnMaximize, OnMinimize` for frameless window controls).

---

## 3. Auth, WS Lifecycle & Business Rules Audit (`RN10`, `RN11`, `RN13`, `RNF-CON-02`)

- **Anonymous → `/arena` & Auth Redirects:**
  - `/arena` (`app/frontend/src/router/index.ts:75-79`) is public and renders `PublicRoomsTable.vue` (`listPublicWaitingMatches`).
  - `Create Room` (`ArenaView.vue:22-28`) redirects guests to `/auth/sign-in?redirect=/arena`.
  - `Join` on a public room (`ArenaView.vue:30-36`) redirects guests to `/auth/sign-in?redirect=/arena/room/${code}`.
  - `Join with PIN` opens `JoinMatchDialog.vue`, allows public `findMatchRoom(code)` lookup, and `joinRoom()` (`JoinMatchDialog.vue:60-67`) closes the dialog and redirects guests to `/auth/sign-in?redirect=/arena/room/${code}`.
  - `/arena/history` and `/arena/room/:roomCode` (`router/index.ts:80-105`) declare `meta: { requiresAuth: true }`; `router.beforeEach` (`router/index.ts:207-211`) redirects unauthenticated users to `/auth/sign-in?redirect=...`.
- **Mid-Session `auth:expired` Eviction & Cleanup:**
  - `useAuth.ts:11-15` subscribes to `api.auth.onSessionExpired`, clearing `currentUser` and setting `sessionNotice`.
  - `router/index.ts:223-230` watches `currentUser` and redirects `meta.requiresAuth` routes (`/arena/history`, `/arena/room/:roomCode`) to `/auth/sign-in?redirect=...`.
  - On route leave/unmount from `/arena/room/:roomCode`, `ArenaRoomView.vue:263-271` (`onBeforeUnmount`) runs `clearCountdown()`, `cleanupListeners()` (unsubscribing `onRoomEvent` and `onRoomClosed`), `api.arena.leaveRoom()` (closing `wsConn` in `app_arena.go:241-254` and clearing all timers in `mock.arena-socket.ts:844-852`), and resets `breadcrumbLeafLabel.value = null`.
- **Breadcrumbs:**
  - `/arena`: `Home / Arena` (`router/index.ts:78`).
  - `/arena/history`: `Home / Arena / Match History` (`router/index.ts:100-103`).
  - `/arena/room/:roomCode`: `Home / Arena / Room` (`router/index.ts:87-90`), dynamically updated to `#${code}` in `ArenaRoomView.vue:181` and reset to `null` on `ERROR` (`:149`), `Leave Room` (`:249`), and `onBeforeUnmount` (`:270`).
- **Gameplay & Business Rules:**
  - **Host `START_MATCH` gating:** `ArenaRoomLobby.vue:23-28,141-157` computes `isHost` dynamically from `roomState.participants`, showing `Start Match` only to the host; enforced server-side in `realtime-service/internal/service/room.go:389-392` and in `mock.arena-socket.ts:594-597`.
  - **`WORD_TO_IMAGE` (`RN13`):** `core-service/internal/service/arena_catalog_service.go:175-258` and `mock.arena-socket.ts:328-342` require `>= 4` unique image assets, degrading to `WORD_TO_DEFINITION` otherwise; rendered in a 2×2 grid with image load fallback in `ArenaQuestionStage.vue:149-180` and `ArenaRoundResult.vue:59-89`.
  - **Single-lock `SubmitArenaAnswer` guard:** `ArenaQuestionStage.vue:37,77-80` (`isLocked`) + `ArenaRoomView.vue:229-232` prevent duplicate submissions client-side; `room.go:432-436` and `mock.arena-socket.ts:678,684` enforce single-answer lock server-side.
  - **`ROUND_RESULT` & Tie-Break (`RN10`):** `ArenaRoundResult.vue:44-147` reveals `correct_option`, highlights user pick, shows `Explanation`, and renders `roundResult.leaderboard` sorted by `Score DESC -> CorrectAnswers DESC -> TotalTimeSpentMs ASC` (`room.go:657-669`, `mock.arena-socket.ts:478-486`).
  - **`PODIUM` → `MatchReplayDialog` & `RN11` XP:** `ArenaPodium.vue:26-31,83-85,98-112` renders `+150/+100/+75/+40 XP` badges and wires `Inspect Full Replay →` to `MatchReplayDialog.vue` (`mock.adapter.ts:2585,2602` persists XP & replay).
  - **`10s` Disconnect Banner (`RNF-CON-02`):** `realtime-service/internal/service/hub.go:37` sets `ReconnectWindow: 10 * time.Second`; `ArenaRoomView.vue:154-164,295-323` surfaces the `"Connection lost — Your spot is held for 10 seconds"` banner with `Reconnect` / `Leave` on unexpected mid-match disconnects while ignoring post-`PODIUM` closures.

---

## 4. UI/UX & Ground-Rule Audit (`DESIGN.md` & `ui-ux-audit`)

- **Regional Naming & Zero-Emoji Discipline:**
  - Grep across `app/frontend/src/views/` and `app/frontend/src/components/` confirmed **zero** occurrences of `flag_emoji` or rendered dialect abbreviations (`MX`, `CU`, `CL`, etc.).
  - Every Arena participant badge (`ArenaRoomLobby.vue:34-38,114-116`, `ArenaQuestionStage.vue:48-52,230-232`, `ArenaRoundResult.vue:28-32,137-139`, `ArenaPodium.vue:33-37,77-79`, `MatchReplayDialog.vue:51-55,181-183,323-325`) maps `dialect_code` through `REGIONS` in `app/frontend/src/data/regions.ts` to full English region names (`Mexico`, `Spain`, `Argentina`, `Colombia`, `Chile`, `Cuba`, `Central America`, `Pan-Hispanic`).
- **Design Tokens, Typography & Shortcuts:**
  - `rounded-none`: zero non-`none` `rounded-*` classes in Arena views or components.
  - `Satoshi`: configured via `uno.config.ts:6-11`; zero `font-mono` overrides in Arena views/components.
  - `tabular-nums`: applied consistently to room PINs, round counters, countdown timers, scores, XP badges, timestamps, and `ms` timings.
  - `1–4` keyboard shortcuts: `ArenaQuestionStage.vue:86-100` binds keys `1`–`4` (ignoring modifier keys and text inputs) and respects `isLocked`.
  - Responsive layout (`390px` & `1280px`): stacked single-column mobile layouts scaling cleanly to `sm:grid` / `md:grid` / `lg:grid` desktop layouts (`ArenaQuestionStage.vue:122`, `ArenaRoundResult.vue:44`, `MatchReplayDialog.vue:217`, `ArenaHistoryView.vue:94,107`).
  - *Non-blocking note (pre-existing Ticket 017):* `app/frontend/src/components/arena/PublicRoomsTable.vue:55` uses `uppercase tracking-wider` on the table header row, which `DESIGN.md` discourages for non-acronym labels.

---

## 5. Required Next Step to Approve

1. Restore/restart the `postgres-test` instance on `127.0.0.1:5433` (`task test:up` or Vagrant PostgreSQL) so ephemeral test DB connections succeed.
2. Re-run `Set-Location core-service; go test -race -count=1 ./internal/service/...` and confirm exit code `0`.
