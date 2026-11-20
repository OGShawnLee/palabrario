# 044 — Changelog

## Summary of Changes

1. **Core-Service Fallback Prompt Cleanup (`core-service/internal/service/arena_catalog_service.go`, `arena_catalog_service_test.go`):**
   - Extracted `FormatFallbackWordToDefinition(lemma, regionName, partOfSpeech, definition string) (string, string)` and replaced the two dynamic `WORD_TO_DEFINITION` fallback blocks (lines `228–230` and `278–280`) so prompts and explanations include only the full `sense.RegionName` (zero `sense.FlagEmoji` and zero `(%s)` `sense.RegionCode`).
   - Added `TestFormatFallbackWordToDefinition_NoFlagsOrRegionCodes` in `core-service/internal/service/arena_catalog_service_test.go`.

2. **Wails BFF Error Hardening & Tests (`app/app_arena.go`, `app/app_arena_test.go`):**
   - Hardened `ConnectArenaRoom` to close HTTP handshake response bodies and map `404` (`"Room not found or no longer available."`) and `403` (`"Origin or access rejected for this arena room."`) cleanly while preserving `401` single-flight refresh retry and `auth:expired` session eviction.
   - Created `app/app_arena_test.go` covering `ConnectArenaRoom` (`404`, `403`, `401` refresh + retry, `401` session eviction), `FindMatchRoom` (`404 -> nil`, `200`), `ListMatchHistory`, and `GetMatchReplay`.

3. **Frontend Contracts & Wails Adapter (`app/frontend/src/api/contract/arena.contract.ts`, `app/frontend/src/api/live/wails/arena.wails.ts`):**
   - Defined `ArenaRoomEvent` discriminated union (`ROOM_STATE`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`, `ERROR`) and added `connectRoom`, `startMatch`, `submitAnswer`, `leaveRoom`, `onRoomEvent`, and `onRoomClosed` to `IArenaAPI` using `@bindings/palabrario/pkg/models/index.js` DTOs.
   - Implemented all six live room methods in `WailsArenaAdapter` delegating to `@bindings/palabrario/app/app.js` and subscribing to `"arena:ws_message"` / `"arena:ws_closed"` via `@wailsio/runtime` `Events.On` (guarded by `isWailsRuntime()`).

4. **Stateful Mock Arena Simulator (`app/frontend/src/api/mock/mock.arena-socket.ts`, `app/frontend/src/api/mock/mock.adapter.ts`):**
   - Created `mock.arena-socket.ts` with `buildMockMatchQuestions` (generating `8..20` unique Spanish `InternalArenaQuestion[]` rounds from deck items, `mockWords`, and a curated Spanish bank, supporting `DEFINITION_TO_WORD`, `WORD_TO_DEFINITION`, `SENTENCE_COMPLETION`, and `WORD_TO_IMAGE` when 4+ unique images exist per `RN13`, with zero flag emojis or raw dialect codes) and `MockArenaSocket` driving `ROOM_STATE -> COUNTDOWN -> QUESTION -> ROUND_RESULT -> PODIUM` with staggered bot timing, `RN10` `500..1000` speed scoring, early round completion when all players answer, and deterministic timer cleanup on `leaveRoom()`.
   - Wired `MockArenaAPI` in `mock.adapter.ts` to enforce `requireActiveSession()` in `prepareMatch`, `joinMatch`, and `connectRoom`, persist consolidated `MatchReplayDetail` records to `localStorage` (`palabrario_mock_match_replays`) for `listMatchHistory` / `getMatchReplay`, and award `RN11` XP (`+150/+100/+75/+40`) via `syncUserGamification`.

5. **Documentation (`.routing/API.md`):**
   - Added Section 9 documenting `ArenaRoomEvent`, the expanded `IArenaAPI` contract, `WailsArenaAdapter`, and `mock.arena-socket.ts`.

## Verification

- `127.0.0.1:5433` (PostgreSQL) was not listening in this environment (`Test-NetConnection` returned `False`), so the non-DB unit test was executed in `core-service`:
  - `cd core-service; go test -race -v ./internal/service/... -run TestFormatFallbackWordToDefinition` -> **PASS** (`ok palabrario/core-service/internal/service 3.769s`)
- `cd app; go test -race -v ./...` -> **PASS** (`ok palabrario/app 3.835s`, all 14 tests including `TestConnectArenaRoom_404And403ErrorMapping`, `TestConnectArenaRoom_401RefreshAndRetrySuccess`, `TestConnectArenaRoom_401EvictsSessionWhenRefreshSucceedsButRoomStillRejects`, and `TestFindMatchRoom_ListMatchHistory_And_GetMatchReplay`)
- `cd app; wails3 task check` -> **PASS** (exit code `0`: `wails3 generate bindings -clean=true -ts`, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`)
