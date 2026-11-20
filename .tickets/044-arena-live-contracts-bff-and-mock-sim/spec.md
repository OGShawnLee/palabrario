# 044 — Spec: Arena Live WebSocket Contracts, BFF Polish & Stateful Mock Simulator

- [x] `core-service/internal/service/arena_catalog_service.go` formats dynamically generated fallback prompts and explanations with full `sense.RegionName` only (zero `sense.FlagEmoji` or `(RegionCode)`).
- [x] `app/app_arena.go` maps WebSocket upgrade `404` / `403` errors cleanly while preserving `401` single-flight refresh & `auth:expired` eviction.
- [x] `app/app_arena_test.go` passes under `go test -race -v ./...` in `app/` (and `go test -race ./internal/service/...` passes in `core-service/` when `127.0.0.1:5433` is available, or `go test -c` compiles cleanly).
- [x] `IArenaAPI` defines `ArenaRoomEvent` and `connectRoom`, `startMatch`, `submitAnswer`, `leaveRoom`, `onRoomEvent`, `onRoomClosed` using `@bindings/palabrario/pkg/models/index.js` DTOs (zero `$CancellablePromise` leaks).
- [x] `WailsArenaAdapter` delegates to Wails BFF methods and subscribes to `"arena:ws_message"` / `"arena:ws_closed"` via `@wailsio/runtime`.
- [x] `MockArenaAPI` + `mock.arena-socket.ts` enforce active session, run a complete `WAITING -> COUNTDOWN -> QUESTION -> ROUND_RESULT -> PODIUM` simulation with `RN10` scoring / `RN11` XP / `RN13` modalities, and persist simulated matches into `listMatchHistory` / `getMatchReplay`.
- [x] `.routing/API.md` reflects the updated `IArenaAPI` contract and `mock.arena-socket.ts`.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/044-arena-live-contracts-bff-and-mock-sim/changelog.md` exists and is populated.
