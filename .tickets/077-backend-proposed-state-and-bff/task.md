# Ticket 077 — PostgreSQL Schema, Triggers, sqlc, Go Backend & Wails BFF for `PROPOSED` State

## Context
Implements the specification updated in Ticket `076` across the database, Go `core-service`, shared `pkg/models`, and Wails desktop BFF (`app/`).

## Scope
### Allowed files
- `SCHEMA_FINAL.sql`
- `sql/migrations/002_add_proposed_review_state.sql` (new)
- `sql/queries/curation.sql`
- `sql/queries/mastery.sql`
- `core-service/internal/db/*.go` (via `sqlc generate`)
- `pkg/models/dictionary.go`
- `pkg/models/curation.go`
- `core-service/internal/service/dictionary_service.go`
- `core-service/internal/service/curation_service.go`
- `core-service/internal/api/handlers/curation_handler.go`
- `core-service/internal/api/router.go`
- `core-service/internal/service/service_test.go` (and any `core-service/**/*_test.go` impacted)
- `app/app_dictionary.go`
- `app/app_governance_test.go` (or relevant `app/*_test.go`)
- `app/frontend/bindings/**` (via `wails3 generate bindings`)
- `.tickets/077-backend-proposed-state-and-bff/changelog.md`

### Out of scope
- Do NOT edit Vue components or frontend adapters under `app/frontend/src/` (that is Ticket `078`).
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. PostgreSQL Schema, Triggers & Live Migration
- In `SCHEMA_FINAL.sql`:
  - Update `CREATE TYPE review_state AS ENUM ('DRAFT', 'PROPOSED', 'APPROVED', 'HIDDEN');`.
  - Update `fn_prevent_self_approval()`:
    - Continue blocking self-approval (`id_editor = NEW.id_editor`, `RN07`).
    - Also reject any vote if the target sense's `state != 'PROPOSED'` (raise clear exception).
  - Update `fn_check_sense_approvals()`:
    - Only promote when `WHERE id_sense = NEW.id_sense AND state = 'PROPOSED'`.
- Create `sql/migrations/002_add_proposed_review_state.sql` (idempotent migration for live Azure PostgreSQL 17):
  - `ALTER TYPE review_state ADD VALUE IF NOT EXISTS 'PROPOSED' AFTER 'DRAFT';`
  - `CREATE OR REPLACE FUNCTION fn_prevent_self_approval() ...` (matching `SCHEMA_FINAL.sql`)
  - `CREATE OR REPLACE FUNCTION fn_check_sense_approvals() ...` (matching `SCHEMA_FINAL.sql`)
- In `sql/queries/curation.sql`:
  - `ListPendingQuorumQueue`: change `WHERE s.state = 'DRAFT'` to `WHERE s.state = 'PROPOSED'`.
  - Add `DeleteSenseApprovalsByDecision`: `DELETE FROM sense_approvals WHERE id_sense = $1 AND decision = $2;` (used to clear `'APPROVE'` votes on withdraw while preserving `'REQUEST_CHANGES'` and `'REJECT'` notes).
- In `sql/queries/mastery.sql`:
  - Change the 4 `AND s.state != 'HIDDEN'` predicates to `AND s.state = 'APPROVED'`.
- Run `sqlc generate` from repo root to regenerate `core-service/internal/db/*.go`.

### 2. Shared Models (`pkg/models/`)
- `pkg/models/dictionary.go`: add `SubmitForReview bool \`json:"submit_for_review,omitempty"\`` to `CreateSenseRequest`.
- `pkg/models/curation.go`: define `ReviewState` constants (`StateDraft = "DRAFT"`, `StateProposed = "PROPOSED"`, `StateApproved = "APPROVED"`, `StateHidden = "HIDDEN"`), and update state comments.

### 3. Go Services & Handlers (`core-service/`)
- **`dictionary_service.go`:**
  - `CreateWordProposal` & `CreateSense`:
    - If `req.SubmitForReview` is `false`: initial state is `DRAFT` (private draft for both `EDITOR` and `ADMIN`).
    - If `req.SubmitForReview` is `true`: initial state is `PROPOSED` for `EDITOR`, and `APPROVED` for `ADMIN`.
  - **Strict `DRAFT` privacy & editing guards** across `UpdateSense`, `DeleteSense`, `CreateExample`, `UpdateExample`, `DeleteExample`, `LinkSenseToConcept`, `UnlinkSenseFromConcept`:
    - Fetch parent sense (via `GetSenseByID`, and for `UpdateExample`/`DeleteExample` resolve the example's `id_sense` first — check existing queries or add a small `GetExampleByID` query in `sql/queries/dictionary.sql` if needed).
    - If `sense.State == DRAFT`: ONLY `sense.IDEditor == actorUUID` is allowed (`403 Forbidden` to everyone else, including other `ADMIN`s).
    - If `sense.State != DRAFT`: ONLY `actorRole == models.RoleAdmin` is allowed (`403 Forbidden` to `EDITOR`s; editors must withdraw `PROPOSED → DRAFT` first).
    - For `LinkSenseToConcept` / `UnlinkSenseFromConcept`: update interface/handler to pass `actorID` and `actorRole` if not already passed, and apply the same guard.
- **`curation_service.go`:**
  - `GetProposalDetail(ctx, viewerID, viewerRole, senseID)`: if `itemRow.State == "DRAFT"` and `itemRow.AuthorID.String() != viewerID` → return `NewDomainError(ErrForbidden, ...)`.
  - `SubmitProposal(ctx, actorID, actorRole, senseID) (*models.SenseQuorumDetail, error)`:
    - Verify sense exists, `sense.State == DRAFT`, and `sense.IDEditor == actorUUID` (strictly private draft!).
    - Update `senses.state = 'PROPOSED'`. Return `GetProposalDetail`.
  - `WithdrawProposal(ctx, actorID, actorRole, senseID) (*models.SenseQuorumDetail, error)`:
    - Verify sense exists, `sense.State == PROPOSED`, and (`sense.IDEditor == actorUUID || actorRole == models.RoleAdmin`).
    - Inside a DB transaction: delete `APPROVE` votes (`DeleteSenseApprovalsByDecision(ctx, idSense, 'APPROVE')`), keep `REQUEST_CHANGES`/`REJECT` votes intact, and set `senses.state = 'DRAFT'`. Return `GetProposalDetail`.
  - `SubmitVote`: verify `senseRow.State == db.ReviewStatePROPOSED` (return `ErrConflict` if not `PROPOSED`) before upserting vote.
  - `AdminOverrideState`: if `senseRow.State == db.ReviewStateDRAFT && senseRow.IDEditor != adminUUID` → return `ErrForbidden` (cannot override someone else's private draft). Allow transitioning to `'APPROVED'` or `'HIDDEN'`.
- **`curation_handler.go` & `router.go`:**
  - Update `GetProposalDetail` handler to pass `claims.UserID, claims.Role`.
  - Add `SubmitProposal` (`POST /api/v1/curation/senses/{senseId}/submit`) and `WithdrawProposal` (`POST /api/v1/curation/senses/{senseId}/withdraw`) under `RequireRole(EDITOR, ADMIN)`.
- **Tests (`core-service/`):**
  - Update existing tests for the `DRAFT → submit → PROPOSED → 3 approvals → APPROVED` lifecycle.
  - Add tests covering: private `DRAFT` returns `403` to another editor AND to an admin; `SubmitVote` rejected on `DRAFT`; author edit rejected on `PROPOSED`; `WithdrawProposal` moves `PROPOSED → DRAFT`, deletes `APPROVE` votes, keeps `REQUEST_CHANGES` notes, and re-enables editing.

### 4. Wails BFF & TS Bindings (`app/`)
- In `app/app_dictionary.go`: add `SubmitProposal(senseId int) (*models.SenseQuorumDetail, error)` and `WithdrawProposal(senseId int) (*models.SenseQuorumDetail, error)` calling `POST /api/v1/curation/senses/{senseId}/submit` and `/withdraw`.
- Regenerate TypeScript bindings with `wails3 generate bindings` (from `app/`).
- Ensure `go test ./...` passes in both `core-service/` and `app/`.

## Deliverables
- Updated SQL, migration, Go backend, Wails BFF, bindings, and tests.
- `.tickets/077-backend-proposed-state-and-bff/changelog.md`.
