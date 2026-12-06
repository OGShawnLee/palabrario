# Changelog — Ticket 078: Frontend `PROPOSED` Lifecycle, Editor Proposal Editing & Rich Edit Modals

## Summary of Changes

1. **API Contract & Adapters (`HTTP`, `Wails`, `Mock`):**
   - [curation.contract.ts](../../app/frontend/src/api/contract/curation.contract.ts): Added `submitProposal(senseId)` and `withdrawProposal(senseId)` to `ICurationAPI`.
   - [curation.http.ts](../../app/frontend/src/api/live/http/curation.http.ts): Wired `POST /api/v1/curation/senses/${senseId}/submit` and `POST /api/v1/curation/senses/${senseId}/withdraw`.
   - [curation.wails.ts](../../app/frontend/src/api/live/wails/curation.wails.ts): Wired Wails bindings `SubmitProposal(senseId)` and `WithdrawProposal(senseId)`.
   - [governance.fixture.ts](../../app/frontend/src/api/mock/fixtures/governance.fixture.ts): Updated pending queue fixtures (`Chamba`, `Fome`, `Aparcero`) to `"PROPOSED"` and added a private `"DRAFT"` fixture (`Boleta`, `id_sense: 904`) owned by `silas@palabrario.org`.
   - [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts): Updated `listPendingQueue` (`state === "PROPOSED"`), `getProposalDetail` (`403` on non-author `DRAFT`), `createSenseInternal` (`submit_for_review` handling), `updateSense` (strict `DRAFT` privacy & `ADMIN`-only non-`DRAFT` editing), `submitVote` (requires `PROPOSED`), and added `submitProposal` and `withdrawProposal` (deletes `APPROVE` votes while keeping `REQUEST_CHANGES`/`REJECT` notes).

2. **Editor Workspace & Proposal Lifecycle UI:**
   - [EditorView.vue](../../app/frontend/src/views/EditorView.vue): Added `"PROPOSED"` to `ProposalStateFilter` and `stateFilterOptions` (`All`, `Draft`, `Proposed`, `Approved`, `Hidden`), and updated `formatStateLabel` (`Draft (Private)`, `Proposed`, `Approved`, `Hidden`).
   - [LexiconProposalForm.vue](../../app/frontend/src/components/editor/LexiconProposalForm.vue): Added `Save as Draft` (`submit_for_review: false`) alongside `Submit Proposal` (`EDITOR`) / `Publish Entry` (`ADMIN`) (`submit_for_review: true`).
   - [ProposalReviewDialog.vue](../../app/frontend/src/components/editor/ProposalReviewDialog.vue):
     - Hid peer quorum meter and vote form on private `DRAFT`s; added `Edit Draft`, `Submit for Review`, and `Publish Directly` (`ADMIN`).
     - On `PROPOSED`, added `Withdraw to Draft` with inline two-step confirmation for authors, peer vote form for non-author editors, and `Edit Proposal` + `Admin Override` for `ADMIN`.
     - On `APPROVED`/`HIDDEN`, added `Edit Entry` + `Admin Override` for `ADMIN`.

3. **Rich Edit Modals & Public Entry Role Gating:**
   - [EditWordDialog.vue](../../app/frontend/src/components/dictionary/EditWordDialog.vue): Added monochrome **Word image** upload/preview/replace/remove (`api.media.uploadImage("word", ...)`), passing `image_url` in `updateWord`.
   - [EditSenseDialog.vue](../../app/frontend/src/components/dictionary/EditSenseDialog.vue): Added monochrome **Sense image** upload/preview/replace/remove (`api.media.uploadImage("sense", ...)`), **Semantic concepts (heteronyms)** search/link/unlink/create (`listConcepts`, `linkSenseToConcept`, `unlinkSenseFromConcept`, `createConcept`), `proposal?: SenseQuorumDetail | null` + `allowDelete?: boolean` support for `ProposalReviewDialog`, and `Save as Draft` / `Submit Proposal` / `Publish Sense` in `mode="create"`.
   - [WordOfTheDayCard.vue](../../app/frontend/src/components/dictionary/WordOfTheDayCard.vue) & [WordDetailView.vue](../../app/frontend/src/views/WordDetailView.vue): Split `canEditWord` (`EDITOR`/`ADMIN`) from `canEditSenses` (`ADMIN` only on published entries).

## Verification Results

- Forbidden patterns (`window.confirm`, `window.alert`, `uppercase`) across all 7 touched Vue files: `0` matches.
- `submitProposal|withdrawProposal` across contract + 3 adapters: `10` matches (`>= 8`).
- `EditWordDialog.vue` (`api.media.uploadImage`): `1` match (`>= 1`).
- `EditSenseDialog.vue` (`api.media.uploadImage|linkSenseToConcept|listConcepts`): `4` matches (`>= 3`).
- `bun test` in `app/frontend`: `19 pass, 0 fail` (`exit 0`).
- `bun run --cwd app/frontend build`: `exit 0`.
- `VITE_API_MODE=mock bun run --cwd app/frontend build` + `e2e/` (`go test -v -count=1 ./...` against `127.0.0.1:9245`): all `6/6` E2E tests passed (`exit 0`), preview server stopped cleanly.
- `git status --short`: only allowed files from Tickets `076`–`078` (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
