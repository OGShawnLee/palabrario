# Ticket 086 — Modular E2E Suite: Studio & Multiplayer Arena (`e2e/`)

## Context
Continues the modular route-by-route E2E suite from Ticket `085`, migrating and expanding the Studio and Arena tests to cover all 6 Studio & Arena routes:
`/studio`, `/studio/decks/:id`, `/studio/collections/:id`, `/arena`, `/arena/room/:roomCode`, `/arena/history`.

## Scope
### Allowed files
- `e2e/studio_test.go` (new)
- `e2e/arena_test.go` (new)
- `e2e/helpers_test.go` (add shared helpers if needed)
- `e2e/e2e_test.go` (remove migrated Studio/Arena tests, leaving only Editor/Admin until Ticket `087`)
- `.tickets/086-e2e-studio-and-arena/changelog.md`

### Out of scope
- Do NOT edit `app/frontend/src/`, `core-service/`, `SCHEMA_FINAL.sql`, or `.github/workflows/`.
- Do NOT run `git commit` or `git push`.

## Requirements
1. **Build `e2e/studio_test.go`:**
   - **Deck full lifecycle (`/studio` → `/studio/decks/:id`):**
     - Sign in as learner, navigate to `/studio` (`Personal Workspace`), create a new deck (`#deck-form-title`, `#deck-form-description`), verify redirect to `/studio/decks/:id` with parent-rooted `Studio / <Deck Title>` breadcrumb (no `"Home"`).
     - Edit deck title/description via deck edit dialog and verify updated title renders in place.
     - Navigate to `/dictionary`, click `Add to Studio` on a sense, add it to the newly created deck, revisit `/studio/decks/:id`, verify the sense appears, and remove it cleanly.
     - Delete the test deck via two-step delete dialog and verify redirect back to `/studio`.
   - **Collection full lifecycle (`/studio` → `/studio/collections/:id`):**
     - From `/studio`, create a new collection, verify redirect to `/studio/collections/:id` with `Studio / <Collection Title>` breadcrumb, edit collection metadata, and delete the test collection cleanly.
   - **Save public Deck / Collection to Studio:**
     - Visit `/decks` → open featured deck → verify save/bookmark control works for authenticated learner without error.
2. **Build `e2e/arena_test.go`:**
   - **Arena Lobby (`/arena`) & Match History (`/arena/history`):**
     - Unauthenticated `/arena/history` redirects to `/auth/sign-in`.
     - Authenticated learner visits `/arena` (`Multiplayer Arena`, `Create Room`), visits `/arena/history` (`Match History`, `Arena / Match History` breadcrumb — no `"Home"`), and opens a match replay dialog when history items exist.
   - **Arena Room Creation & State Machine (`/arena/room/:roomCode`):**
     - Authenticated learner clicks `Create Room` on `/arena`, selects a deck/modality if prompted, creates room, and lands on `/arena/room/:roomCode` (`Arena / Room` breadcrumb) in `WAITING` lobby state with room code visible and `Leave` button cleanly returning to `/arena`.
     - Note: Keep room test compatible with both mock build (simulated WS) and live fullstack Docker Compose (`realtime-service`).

## Deliverables
- `e2e/studio_test.go`, `e2e/arena_test.go`, updated `e2e/e2e_test.go`.
- `.tickets/086-e2e-studio-and-arena/changelog.md`.
