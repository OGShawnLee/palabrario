# Changelog — Ticket 077: PostgreSQL Schema, Triggers, sqlc, Go Backend & Wails BFF for `PROPOSED` State

## Summary of Changes

1. **PostgreSQL Schema, Migration & `sqlc` Queries:**
   - [SCHEMA_FINAL.sql](../../SCHEMA_FINAL.sql): Added `'PROPOSED'` to `review_state` enum (`'DRAFT', 'PROPOSED', 'APPROVED', 'HIDDEN'`); updated `fn_prevent_self_approval()` to reject votes when `senses.state IS DISTINCT FROM 'PROPOSED'` (in addition to `RN07` self-vote prevention); updated `fn_check_sense_approvals()` to promote `WHERE id_sense = NEW.id_sense AND state = 'PROPOSED'`.
   - [sql/migrations/002_add_proposed_review_state.sql](../../sql/migrations/002_add_proposed_review_state.sql): Created idempotent migration (`ALTER TYPE review_state ADD VALUE IF NOT EXISTS 'PROPOSED' AFTER 'DRAFT'` + updated trigger functions).
   - [sql/queries/curation.sql](../../sql/queries/curation.sql): Updated `ListPendingQuorumQueue` to filter `WHERE s.state = 'PROPOSED'` and added `DeleteSenseApprovalsByDecision`.
   - [sql/queries/mastery.sql](../../sql/queries/mastery.sql): Replaced all 4 `s.state != 'HIDDEN'` predicates with `s.state = 'APPROVED'`.
   - Regenerated `core-service/internal/db/` via `sqlc generate`.

2. **Shared Models (`pkg/models/`):**
   - [pkg/models/dictionary.go](../../pkg/models/dictionary.go): Added `SubmitForReview bool` (`json:"submit_for_review,omitempty"`) to `CreateSenseRequest`.
   - [pkg/models/curation.go](../../pkg/models/curation.go): Added `ReviewState` constants (`StateDraft`, `StateProposed`, `StateApproved`, `StateHidden`) and updated `SenseQuorumItem.State` comment.

3. **Go Services, Handlers & Router (`core-service/`):**
   - [core-service/internal/service/dictionary_service.go](../../core-service/internal/service/dictionary_service.go): Implemented `resolveInitialSenseState` (`submit_for_review=false` → `DRAFT`; `submit_for_review=true` → `PROPOSED` for `EDITOR` / `APPROVED` for `ADMIN`) and `authorizeSenseEdit` (strict author-only `DRAFT` privacy even against `ADMIN`; `ADMIN`-only editing on `PROPOSED`/`APPROVED`/`HIDDEN`) across `UpdateSense`, `DeleteSense`, `CreateExample`, `UpdateExample`, `DeleteExample`, `LinkSenseToConcept`, and `UnlinkSenseFromConcept`.
   - [core-service/internal/service/curation_service.go](../../core-service/internal/service/curation_service.go): Updated `GetProposalDetail` (returns `ErrForbidden` on non-author `DRAFT`, even for `ADMIN`), `SubmitVote` (requires `state == 'PROPOSED'`, else `ErrConflict`), `AdminOverrideState` (blocks overriding another user's `DRAFT`), and added `SubmitProposal` (`DRAFT → PROPOSED`) and `WithdrawProposal` (`PROPOSED → DRAFT`, transactional `DeleteSenseApprovalsByDecision(..., 'APPROVE')` while retaining `REQUEST_CHANGES`/`REJECT` notes).
   - [core-service/internal/api/handlers/dictionary_handler.go](../../core-service/internal/api/handlers/dictionary_handler.go): Passed `claims.UserID` and `claims.Role` to `LinkSenseToConcept` / `UnlinkSenseFromConcept`.
   - [core-service/internal/api/handlers/curation_handler.go](../../core-service/internal/api/handlers/curation_handler.go) & [core-service/internal/api/router.go](../../core-service/internal/api/router.go): Updated `GetProposalDetail` to pass viewer claims, and wired `POST /api/v1/curation/senses/{senseId}/submit` and `POST /api/v1/curation/senses/{senseId}/withdraw` under `RequireRole(EDITOR, ADMIN)`.
   - [core-service/internal/service/service_test.go](../../core-service/internal/service/service_test.go): Updated `RN06`/`RN07`/`RN08`/image tests for `DRAFT → submit → PROPOSED → APPROVED` and added `TestCurationService_ProposedStateLifecycleAndPrivacy`.

4. **Wails BFF & TypeScript Bindings (`app/`):**
   - [app/app_dictionary.go](../../app/app_dictionary.go): Added `SubmitProposal(senseId int)` and `WithdrawProposal(senseId int)`.
   - Regenerated TypeScript bindings in `app/frontend/bindings/` via `wails3 task bindings` (`wails3 generate bindings -clean=true -ts`).

## Verification Results

- `SCHEMA_FINAL.sql` enum match: `1` (`>= 1`)
- `sql/migrations/002_add_proposed_review_state.sql` exists: `True`
- `sql/queries/curation.sql` `WHERE s.state = 'PROPOSED'`: `1` (`>= 1`)
- `sql/queries/mastery.sql` `s.state != 'HIDDEN'`: `0`
- `core-service/internal/api/router.go` `/submit|/withdraw`: `2` (`>= 2`)
- `app/app_dictionary.go` `SubmitProposal|WithdrawProposal`: `3` (`>= 2`)
- `core-service/`: `go test ./...` compiled all packages cleanly (integration tests failed only because local `postgres-test` on `:5433` is not running); `go vet ./...` exited `0`.
- `app/`: `go test ./...` exited `0`; `go vet ./...` exited `0`.
- `pkg/...`: `go test ./pkg/...` exited `0`; `go vet ./pkg/...` exited `0`.
- `git status --short`: no changes under `app/frontend/src/`.
