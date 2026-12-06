# Changelog — Ticket 086: Modular E2E Suite (Studio & Multiplayer Arena)

## Changes
- Created `e2e/studio_test.go`:
  - `TestE2E_StudioDeckFullLifecycle`: creates a deck on `/studio`, verifies `/studio/decks/:id` and `Studio` breadcrumb (no `"Home"`), edits deck title via `Edit Metadata`, adds a sense from `/dictionary` via `Add to Studio Deck`, removes the sense on `/studio/decks/:id`, and deletes the test deck via `DeleteConfirmDialog` (redirecting back to `/studio`).
  - `TestE2E_StudioCollectionFullLifecycle`: creates a collection on `/studio`, verifies `/studio/collections/:id` and `Studio` breadcrumb, edits collection metadata, and deletes the test collection cleanly.
  - `TestE2E_SavePublicDeckToStudio`: visits `/decks` → `/decks/:id`, toggles `Save to Studio` / `Saved in Studio`, and restores the original state.
- Created `e2e/arena_test.go`:
  - `TestE2E_ArenaLobbyAndHistory`: verifies unauthenticated `/arena/history` redirects to `/auth/sign-in`, authenticated `/arena` and `/arena/history` render with `Arena` breadcrumb (no `"Home"`), and opens a match replay dialog when history items exist.
  - `TestE2E_ArenaRoomCreateAndLeave`: opens `Create Match Room` on `/arena`, selects an eligible deck, creates the room, verifies `/arena/room/:roomCode` (`Arena` breadcrumb, `Waiting Room`, `Leave Room`), and leaves cleanly back to `/arena`.
- Updated `e2e/e2e_test.go`:
  - Removed migrated Studio and Arena tests, retaining `TestE2E_EditorRoleAccess` and `TestE2E_AdminOrRoleGuard` until Ticket `087`.

## Verification
- `Test-Path` confirmed `e2e/studio_test.go` and `e2e/arena_test.go` exist.
- `VITE_API_MODE=mock bun run --cwd app/frontend build` succeeded (`exit 0`).
- `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245` against `app/frontend/dist`) passed all 15 tests (`ok palabrario/e2e 57.088s`, `exit 0`), and the temporary preview server was stopped.
