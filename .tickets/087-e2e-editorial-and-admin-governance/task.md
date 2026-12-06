# Ticket 087 — Modular E2E Suite: Editorial Lifecycle & Admin Governance (`e2e/`)

## Context
Completes the modular route-by-route E2E suite (Tickets `085`–`087`), replacing the remaining tests in `e2e/e2e_test.go` with thorough E2E journeys for `/editor`, `/dictionary/word/:id` editorial editing & reporting, and all 4 tabs of `/admin`.

## Scope
### Allowed files
- `e2e/editorial_test.go` (new)
- `e2e/admin_governance_test.go` (new)
- `e2e/helpers_test.go` (add shared helpers if needed)
- `e2e/e2e_test.go` (delete once all tests are migrated into the 6 domain files, OR keep empty/removed cleanly)
- `.tickets/087-e2e-editorial-and-admin-governance/changelog.md`

### Out of scope
- Do NOT edit `app/frontend/src/`, `core-service/`, `SCHEMA_FINAL.sql`, or `.github/workflows/`.
- Do NOT run `git commit` or `git push`.

## Requirements
1. **Build `e2e/editorial_test.go`:**
   - **Role guard:** Learner visiting `/editor` redirects to `/dictionary`.
   - **Full `DRAFT → PROPOSED → DRAFT (Withdraw)` Editor lifecycle on `/editor`:**
     - Sign in as Editor (`editorEmail()`), navigate to `/editor` (`Editor Workspace`, no breadcrumb), verify `Review Queue`, `My Proposals`, and `Propose Entry` tabs (`[role="tab"]`).
     - Open `Propose Entry`, complete Step 1 (unique lemma e.g. `ChilangoE2E`), Step 2 (short definition, detailed definition), Step 3 (`Save as Draft`), verify entry appears in `My Proposals` under `Draft`.
     - Open the draft in `ProposalReviewDialog`, verify `Edit Draft` and `Submit for Review` are shown (and peer vote form is hidden!).
     - Click `Submit for Review` → verify state transitions to `Proposed` and `Withdraw to Draft` appears (with self-vote blocked notice).
     - Click `Withdraw to Draft` (inline two-step confirm) → verify state returns to `Draft`.
   - **Admin Public Entry Editing on `/dictionary/word/:id` (regression guards for Tickets `073`, `079`, `081`, `083`):**
     - Sign in as Admin (`adminEmail()`), visit `/dictionary` → `See full entry` (`/dictionary/word/:id`).
     - Open `Edit Word` dialog, verify fields render and close cleanly.
     - Open `Edit Sense` dialog, switch across all 3 tabs (`01 Details`, `02 Examples`, `03 Media & Concepts`), click `+ Link` on an available semantic concept (or create one if none), **assert that `EditSenseDialog` stays open** (does NOT unmount on in-place reload!) and the concept moves to **Linked concepts**, then click `Unlink concept` (`×`) cleanly.
2. **Build `e2e/admin_governance_test.go`:**
   - **Role guard:** Learner visiting `/admin` redirects to `/dictionary`.
   - **Content Report flow (`CU09`):**
     - Authenticated user visits `/dictionary/word/:id`, clicks `Report Word`, fills details (`>= 10` chars), submits `ReportContentDialog`, verifies `"Report submitted"` confirmation.
   - **Admin Governance Dossier (`/admin`, all 4 tabs):**
     - Sign in as Admin (`adminEmail()`), visit `/admin` (`Governance Dossier`, no breadcrumb).
     - Tab `01 Reports`: verify filter bar (`Pending`, `Hidden`, `Amended`, `Dismissed`, `All`) works and the newly submitted report appears (or filter switches cleanly without error).
     - Tab `02 Editor Requests`: switches cleanly and renders filter bar (`Pending`, `Approved`, `Rejected`, `All`).
     - Tab `03 Users & Access`: switches cleanly, lists users (no raw dialect codes/flags), and search input filters cleanly.
     - Tab `04 Invitation Tickets`: switches cleanly, opens `Issue Ticket` dialog, creates an institutional ticket, verifies it renders in the ticket sheet, and revokes it cleanly.
3. **Remove redundant `e2e/e2e_test.go`** once all original 6 test journeys are superseded by the modular domain files (`public_catalog_test.go`, `auth_profile_settings_test.go`, `studio_test.go`, `arena_test.go`, `editorial_test.go`, `admin_governance_test.go`).

## Deliverables
- `e2e/editorial_test.go`, `e2e/admin_governance_test.go`, `e2e/e2e_test.go` removed cleanly.
- `.tickets/087-e2e-editorial-and-admin-governance/changelog.md`.
