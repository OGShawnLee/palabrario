# Changelog — Ticket 087: Modular E2E Suite (Editorial Lifecycle & Admin Governance)

## Changes
- Created `e2e/editorial_test.go`:
  - `TestE2E_EditorRoleGuard`: verifies Learner visiting `/editor` redirects to `/dictionary`.
  - `TestE2E_EditorProposalLifecycle`: signs in as Editor, navigates to `/editor` (no breadcrumb), opens `Propose Entry`, creates a unique draft (`ChilangoE2E<ts>`), opens it in `ProposalReviewDialog` from `My Proposals`, verifies `Edit Draft` and `Submit for Review` with hidden peer vote form, transitions `DRAFT → PROPOSED` (with self-vote blocked notice), and executes two-step `Withdraw to Draft → Confirm Withdraw` back to `Draft`.
  - `TestE2E_AdminPublicEntryEditingAndConceptLinking`: signs in as Admin, opens `/dictionary/word/:id`, verifies `Edit Word` dialog fields & clean cancel, opens `Edit Sense` dialog, switches across all 3 tabs (`Details`, `Examples`, `Media & Concepts`), links a semantic concept (`+ Link` or `+ New concept` fallback), asserts `EditSenseDialog` remains open with incremented `Linked concepts` count, and unlinks the concept cleanly.
- Created `e2e/admin_governance_test.go`:
  - `TestE2E_AdminRoleGuardAndContentReport`: verifies Learner visiting `/admin` redirects to `/dictionary`, and authenticated learner submits a content report (`CU09`) via `ReportContentDialog` on `/dictionary/word/:id` with `"Report submitted"` confirmation.
  - `TestE2E_AdminGovernanceDossierAllTabs`: signs in as Admin, visits `/admin` (`Governance Dossier`, no breadcrumb), exercises all 4 tabs: `01 Reports` filter bar, `02 Editor Requests` filter bar, `03 Users & Access` search input, and `04 Invitation Tickets` (`Issue Ticket` → verify in sheet → `Revoke` → `Confirm Revoke`).
- Updated `e2e/helpers_test.go`:
  - Updated `clickButtonByText` to wait until the target button is enabled (`!btn.disabled`) before clicking, and hardened `setInputValue` to focus and dispatch `input`/`change` events reliably.
- Deleted `e2e/e2e_test.go`:
  - All 6 original smoke journeys are now superseded by the 6 modular domain files (`public_catalog_test.go`, `auth_profile_settings_test.go`, `studio_test.go`, `arena_test.go`, `editorial_test.go`, `admin_governance_test.go`).

## Verification
- `Test-Path` confirmed all 7 modular `e2e/*.go` files exist (`True`) and `e2e/e2e_test.go` is removed (`False`).
- `VITE_API_MODE=mock bun run --cwd app/frontend build` succeeded (`exit 0`).
- `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245` against `app/frontend/dist`) passed all 18 tests (`ok palabrario/e2e 133.526s`, `exit 0`), and the temporary preview server was stopped.
