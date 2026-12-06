# Ticket 078 — Frontend `PROPOSED` Lifecycle, Editor Proposal Editing & Rich Edit Modals

## Context
Completes the bottom-up `DRAFT → PROPOSED → APPROVED / HIDDEN` rework on the frontend (matching Tickets `076` and `077`), and upgrades `EditWordDialog` and `EditSenseDialog` so editors and admins can edit images and semantic concepts (heteronyms) as well as drafts/proposals directly from `/editor` and `/dictionary/word/:id`.

## Scope
### Allowed files
- `app/frontend/src/api/contract/curation.contract.ts`
- `app/frontend/src/api/live/http/curation.http.ts`
- `app/frontend/src/api/live/wails/curation.wails.ts`
- `app/frontend/src/api/mock/mock.adapter.ts`
- `app/frontend/src/api/mock/fixtures/governance.fixture.ts`
- `app/frontend/src/views/EditorView.vue`
- `app/frontend/src/components/editor/LexiconProposalForm.vue`
- `app/frontend/src/components/editor/ProposalReviewDialog.vue`
- `app/frontend/src/components/dictionary/EditWordDialog.vue`
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue`
- `app/frontend/src/views/WordDetailView.vue`
- `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts` (if adding adapter tests)
- `app/frontend/src/api/live/wails/__tests__/wails.adapter.test.ts` (if adding adapter tests)
- `.tickets/078-frontend-proposed-lifecycle-and-rich-edit-modals/changelog.md`

### Out of scope
- Do NOT edit `core-service/`, `SCHEMA_FINAL.sql`, `app/frontend/uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT use `window.confirm`, `window.alert`, or `uppercase` CSS classes.
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. API Contract & All 3 Adapters (`HTTP`, `Wails`, `Mock`)
- **`curation.contract.ts`**: add `submitProposal(senseId: number): Promise<SenseQuorumDetail>` and `withdrawProposal(senseId: number): Promise<SenseQuorumDetail>`.
- **`curation.http.ts`**: wire `POST /api/v1/curation/senses/${senseId}/submit` and `POST /api/v1/curation/senses/${senseId}/withdraw`.
- **`curation.wails.ts`**: call generated Wails bindings `SubmitProposal(senseId)` and `WithdrawProposal(senseId)`.
- **`governance.fixture.ts` & `mock.adapter.ts`**:
  - Update pending queue fixture items (`Chamba`, `Fome`, `Aparcero`) from `"DRAFT"` to `"PROPOSED"`.
  - Add 1 private `"DRAFT"` fixture owned by the demo editor (`silas@palabrario.org`) so `My Proposals → Draft` has realistic mock data.
  - Update `MockAdapter`:
    - `listPendingQueue`: filters `state === "PROPOSED"`.
    - `getProposalDetail`: returns error (`403`) if `state === "DRAFT"` and current user is not the author.
    - `createWord` / `createSense`: respects `submit_for_review` (`false` → `"DRAFT"`, `true` → `"PROPOSED"` for `EDITOR` / `"APPROVED"` for `ADMIN`).
    - `submitProposal`: verifies `"DRAFT"` and author, sets `"PROPOSED"`.
    - `withdrawProposal`: verifies `"PROPOSED"` and (author or `ADMIN`), removes `"APPROVE"` votes while keeping `"REQUEST_CHANGES"` / `"REJECT"` votes, sets `"DRAFT"`.
    - `submitVote`: rejects unless `state === "PROPOSED"`.

### 2. Editor Workspace & Proposal Lifecycle UI
- **`EditorView.vue`**:
  - Tab `01 Review Queue`: lists `PROPOSED` peer items.
  - Tab `02 My Proposals`: underline state filter has `All`, `Draft`, `Proposed`, `Approved`, `Hidden`; format state labels cleanly (`Draft (Private)`, `Proposed`, `Approved`, `Hidden`).
- **`LexiconProposalForm.vue`**:
  - Step 3 footer provides two clean monochrome actions:
    - **`Save as Draft`** (`button-side`, sends `submit_for_review: false` → private `DRAFT`).
    - **`Submit Proposal`** (`button-main` for `EDITOR`, sends `submit_for_review: true` → `PROPOSED`) OR **`Publish Entry`** (`button-main` for `ADMIN`, sends `submit_for_review: true` → `APPROVED`).
- **`ProposalReviewDialog.vue`**:
  - **`DRAFT` (private, author only):**
    - Hide the peer quorum meter (`Quorum X / 3`) and peer vote form.
    - Show a clean author action bar with **`Edit Draft`** (opens `EditSenseDialog` pre-populated with the proposal & examples), **`Submit for Review`** (`api.curation.submitProposal`), and (if `isAdmin`) **`Publish Directly`** (`api.curation.adminOverrideState` → `APPROVED`).
  - **`PROPOSED`:**
    - Show quorum meter & vote history.
    - If author (`isOwnProposal`): show **`Withdraw to Draft`** button with inline two-step confirmation explaining that prior approvals will be reset while reviewer feedback stays visible (`api.curation.withdrawProposal`).
    - If `isAdmin`: show **`Edit Proposal`** (opens `EditSenseDialog`) and **`Admin Override`** (`Approve` / `Hide`).
    - If non-author editor: show peer vote form (`Approve` / `Request changes` / `Reject`).
  - **`APPROVED` / `HIDDEN`:**
    - If `isAdmin`: show **`Edit Entry`** (opens `EditSenseDialog`) and **`Admin Override`** (`Approve` / `Hide`).
  - After saving in `EditSenseDialog`, reload `loadProposal()` and emit `updated` so both the modal and `EditorView` stay synced.

### 3. Rich Edit Modals (`EditWordDialog.vue` & `EditSenseDialog.vue`)
- **`EditWordDialog.vue`**:
  - Add a monochrome **Word image** section using `api.media.uploadImage("word", filename, bytes)` (same file size/type validation & preview pattern as `LexiconProposalForm.vue`), displaying existing `word.image_url` preview with **`Upload / Replace Image`** and **`Remove Image`** controls, and sending `image_url` in `updateWord`.
- **`EditSenseDialog.vue`**:
  - Add a monochrome **Sense image** section using `api.media.uploadImage("sense", filename, bytes)` with preview, replace, and remove, sending `image_url` in `createSense` / `updateSense`.
  - Add a monochrome **Semantic Concepts (Heteronyms)** section (in `mode="edit"` and `mode="create"`):
    - Search/list concepts via `api.dictionary.listConcepts(q)`.
    - Link/unlink concepts (`linkSenseToConcept` / `unlinkSenseFromConcept` in edit mode; `concept_ids` array in create mode).
    - Inline quick-create concept (`createConcept`) if not found.
  - Support accepting either a `SenseDetail` or a `SenseQuorumDetail` (or normalized sense prop + `examples` + `allowDelete?: boolean`) so `ProposalReviewDialog.vue` can reuse `EditSenseDialog.vue` cleanly!
  - In `mode="create"`, offer `Save as Draft` (`submit_for_review: false`) and `Submit Proposal` / `Publish Sense` (`submit_for_review: true`).

### 4. Align Public Entry Role Gating (`WordDetailView.vue` & `WordOfTheDayCard.vue`)
- Update `WordOfTheDayCard.vue` to accept `canEditWord?: boolean` (default `false`) and `canEditSenses?: boolean` (default `false`) — keeping backward compatibility or updating `WordDetailView.vue`:
  - `canEditWord`: `EDITOR` or `ADMIN` (shows `Edit Word` and `+ Add Sense`).
  - `canEditSenses`: `ADMIN` only on published (`APPROVED`) entries (shows `Edit Sense` on sense cards, matching backend `UpdateSense`).

## Deliverables
- Updated contracts, adapters, fixtures, and Vue components in scope.
- `.tickets/078-frontend-proposed-lifecycle-and-rich-edit-modals/changelog.md`.
