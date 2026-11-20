# 044 — Arena Live WebSocket Contracts, BFF Polish & Stateful Mock Simulator

| Field | Value |
| :--- | :--- |
| **ID** | 044 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Full-Stack Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 2 of 4 for the Arena suite (`019`, `044`–`046`). Bridges the live `realtime-service` WebSocket lifecycle (`app/app_arena.go` → `WailsArenaAdapter`) into `IArenaAPI`, hardens `ConnectArenaRoom` HTTP handshake error reporting in the Wails BFF (`app/app_arena.go` + `app/app_arena_test.go`), and implements a full stateful offline Mock Arena Room simulator (`mock.arena-socket.ts` + `MockArenaAPI`) so all 5 live game stages (`WAITING`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`) work without Vagrant running.

## Scope

May create or edit:
- `core-service/internal/service/arena_catalog_service.go` (remove `sense.FlagEmoji` and `(sense.RegionCode)` from dynamically generated fallback prompts/explanations at lines `228–230` and `278–280` — use full `sense.RegionName` only)
- `core-service/internal/service/arena_catalog_service_test.go` (create or extend unit test verifying generated prompts/explanations never embed flag emojis or region codes)
- `app/app_arena.go` (clean `404`/`403` handshake error messages in `ConnectArenaRoom` and ensure `JoinArenaMatch` / error mapping stays clean; no changes to `pkg/` or `realtime-service/`)
- `app/app_arena_test.go` (create: unit tests for `ConnectArenaRoom` `404`/`403`/`401` handling & `FindMatchRoom` / `ListMatchHistory` / `GetMatchReplay`)
- `app/frontend/bindings/` (regenerated only via `wails3 task check` / `wails3 task bindings` if `app_arena.go` signatures ever change; avoid signature breaks)
- `app/frontend/src/api/contract/arena.contract.ts` (add live WebSocket room methods & typed event callbacks / `ArenaRoomEvent`)
- `app/frontend/src/api/live/wails/arena.wails.ts` (implement `connectRoom`, `startMatch`, `submitAnswer`, `leaveRoom`, `onRoomEvent`, `onRoomClosed` via `@bindings/palabrario/app/app.js` + `@wailsio/runtime` `Events.On`)
- `app/frontend/src/api/mock/mock.arena-socket.ts` (create: simulated multi-bot Arena WebSocket room engine)
- `app/frontend/src/api/mock/mock.adapter.ts` (wire `MockArenaAPI` to `mock.arena-socket.ts`, enforce `requireActiveSession` on `prepareMatch` / `connectRoom`, generate real `InternalArenaQuestion[]` from `deck.items` + `mockWords` including `WORD_TO_IMAGE` quorum `RN13`, and persist consolidated matches + `xp_transactions` into mock history/XP storage)
- `.routing/API.md` (document live `IArenaAPI` methods & `mock.arena-socket.ts`)
- `.tickets/044-arena-live-contracts-bff-and-mock-sim/changelog.md` (create)

Must not touch:
- `realtime-service/`, `image-service/`, `pkg/`, `SCHEMA_FINAL.sql`, `sql/`, `core-service/internal/api/`, `core-service/internal/db/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/views/`, `app/frontend/src/components/`, `app/frontend/src/router/`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/API.md](../../.routing/API.md), [.routing/services/arena_service.md](../../.routing/services/arena_service.md).
- [pkg/models/arena.go](../../pkg/models/arena.go) (`WSEvent`, `ArenaRoomState`, `ArenaParticipant`, `ArenaQuestion`, `RoundResultPayload`, `MatchSummary`, `MatchPackage`).
- [app/app_arena.go](../../app/app_arena.go) (`ConnectArenaRoom`, `StartArenaMatch`, `SubmitArenaAnswer`, `LeaveArenaRoom`, `"arena:ws_message"`, `"arena:ws_closed"`).
- [realtime-service/internal/service/room.go](../../realtime-service/internal/service/room.go) and [realtime-service/internal/service/scoring.go](../../realtime-service/internal/service/scoring.go) (`RN10` `500..1000` scoring, `RN11` `+150/+100/+75/+40 XP`, `RN13` image quorum).
- [app/app_auth_test.go](../../app/app_auth_test.go) and [app/app_studio_test.go](../../app/app_studio_test.go) (BFF unit test patterns).
- [app/frontend/src/api/live/wails/auth.wails.ts](../../app/frontend/src/api/live/wails/auth.wails.ts) (`Events.On` pattern).

## Task

1. **Clean Fallback Prompt Formatting (`core-service/internal/service/arena_catalog_service.go`) & Harden `app/app_arena.go`:**
   - In `core-service/internal/service/arena_catalog_service.go` (lines `228–230` and `278–280`): remove `sense.FlagEmoji` from `prompt` (`"¿Cuál es la definición correcta de «%s» (%s)?"` with `sense.Lemma, sense.RegionName`) and remove `sense.RegionCode` from `explanation` (`"En %s, «%s» (%s) significa: %s"` with `sense.RegionName, sense.Lemma, sense.PartOfSpeech, sense.Definition`), obeying the full-country-name rule across live matches.
   - Add a `core-service` test in `arena_catalog_service_test.go` (or non-DB/DB test per `testutil`) verifying generated fallback prompts/explanations contain `RegionName` and zero flag emojis / `(MX)` codes.
   - In `ConnectArenaRoom(roomCode)` (`app/app_arena.go`): when `websocket.DefaultDialer.DialContext` receives HTTP `404` (`ROOM_UNAVAILABLE`) or `403`, return a clear user-facing error (`"Room not found or no longer available."` / `"Origin or access rejected for this arena room."`) instead of a raw `websocket: bad handshake` string. Preserve `401` auto-refresh + `auth:expired` eviction.
   - Add `app/app_arena_test.go` testing `ConnectArenaRoom` (`404`, `401` refresh + retry, `401` eviction), `FindMatchRoom` (`404 -> nil`), `ListMatchHistory`, and `GetMatchReplay`.

2. **Expand `IArenaAPI` (`app/frontend/src/api/contract/arena.contract.ts`):**
   - Define discriminated union `ArenaRoomEvent`:
     - `{ type: "ROOM_STATE"; payload: ArenaRoomState }`
     - `{ type: "COUNTDOWN"; payload: { seconds: number } }`
     - `{ type: "QUESTION"; payload: ArenaQuestion }`
     - `{ type: "ROUND_RESULT"; payload: RoundResultPayload }`
     - `{ type: "PODIUM"; payload: MatchSummary }`
     - `{ type: "ERROR"; payload: { error: string } }`
   - Add live room methods to `IArenaAPI`:
     - `connectRoom(roomCode: string): Promise<void>`
     - `startMatch(): Promise<void>`
     - `submitAnswer(roundNumber: number, selectedOption: string): Promise<void>`
     - `leaveRoom(): Promise<void>`
     - `onRoomEvent(callback: (event: ArenaRoomEvent) => void): () => void`
     - `onRoomClosed(callback: (reason: string) => void): () => void`

3. **Implement `WailsArenaAdapter` (`app/frontend/src/api/live/wails/arena.wails.ts`):**
   - Delegate `connectRoom`, `startMatch`, `submitAnswer`, and `leaveRoom` to `Wails.ConnectArenaRoom`, `Wails.StartArenaMatch`, `Wails.SubmitArenaAnswer`, and `Wails.LeaveArenaRoom`.
   - Subscribe to `"arena:ws_message"` and `"arena:ws_closed"` via `Events.On` (guarded by `isWailsRuntime()`), normalizing `ev?.data` arrays/objects into typed `ArenaRoomEvent` payloads and returning unsubscribe functions.

4. **Implement Stateful Mock Arena Simulator (`mock.arena-socket.ts` + `MockArenaAPI`):**
   - In `MockArenaAPI`:
     - Require `requireActiveSession()` in `prepareMatch` and `connectRoom` (matching backend `RequireAuth` / JWT WS enforcement).
     - Generate `InternalArenaQuestion[]` (`8..20` unique rounds) on `prepareMatch` from the chosen deck's `items` + `mockWords` senses + a realistic Spanish question/distractor pool in `arena.fixture.ts` (since mock decks currently carry only 3–4 preview `items` despite `item_count >= 24`), supporting `DEFINITION_TO_WORD`, `WORD_TO_DEFINITION`, `SENTENCE_COMPLETION`, and `WORD_TO_IMAGE` when 4+ unique sense image URLs exist (`RN13`). Never include `flag_emoji` or raw dialect codes (`MX`, `CO`, etc.) inside generated prompts or explanations.
   - In `mock.arena-socket.ts`:
     - Handle both Host creation flow and joining existing public rooms (`mockPublicWaitingMatches` with bots like `@marianag`, `@paisa_parlante`, `@andresv`). Maintain clean listener registration and allow `Leave` / reconnection re-entry cleanly.
     - When `startMatch()` is called (Host only), emit `ROOM_STATE` (`IN_PROGRESS`) -> `COUNTDOWN` (`{ seconds: 3 }`) -> `QUESTION` loop with realistic staggered bot answer timing (`RN10` `500..1000` pts) -> `ROUND_RESULT` (`3s` inter-round pause, ending round early when all connected players have answered, matching `room.go:465`) -> `PODIUM` (`MatchSummary`), and then close cleanly after emitting `PODIUM`.
     - Persist completed simulated matches into `localStorage` mock match history (`listMatchHistory`, `getMatchReplay`) + award `RN11` XP (`+150/+100/+75/+40`) via `syncUserGamification`.
     - Clean up all timers deterministically on `leaveRoom()`.

5. **Validation:**
   - Run `go test -race -v ./...` in `app/` and `wails3 task check` (from `app/`), both exiting `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `044` covering live Arena WS contracts, BFF handshake error handling/tests, and offline Mock Arena simulator.
- Cleaned fallback prompts/explanations in `core-service/internal/service/arena_catalog_service.go` (`FormatFallbackWordToDefinition`), hardened `app/app_arena.go` + `app_arena_test.go` (`14/14` `-race`), expanded `IArenaAPI` + `WailsArenaAdapter`, implemented `mock.arena-socket.ts` + `MockArenaAPI`, updated `.routing/API.md`, and passed `wails3 task check` (`0`).
