# Changelog — Ticket 076: Academic & Service Spec Rework for `PROPOSED` Review State

## Summary of Changes

1. **Academic Specification ([1-PROJECT-SPECIFICATION.md](../../.routing/academic/1-PROJECT-SPECIFICATION.md))** *(formal Spanish academic tone preserved)*:
   - Updated the introduction (line 70) and Glossary (**Quórum Editorial**) to distinguish private `DRAFT` senses from `PROPOSED` senses in the peer curation queue.
   - Updated **RN06** to scope automatic 3-vote quorum promotion strictly to `PROPOSED` senses and added **RN06b** documenting review immutability and `PROPOSED → DRAFT` withdrawal (deleting prior `APPROVE` votes while preserving `REQUEST_CHANGES` / `REJECT` feedback notes).
   - Updated **CU06** main flow and alternate flows (`2a` private draft editing/deletion, `2b` `DRAFT → PROPOSED` submission, `2c` `PROPOSED → DRAFT` withdrawal), **CU07** (queue, voting, and `4a` revision requests on `PROPOSED`), **CU08** (3-approval trigger on `PROPOSED`), and **RF08**, **RF09**, **RF10** acceptance criteria.

2. **Domain Model ([DOMAIN.md](../../.routing/DOMAIN.md))**:
   - Updated `RN06` index entry and added Section `2.2. Sense Review State Machine (review_state)` defining `DRAFT | PROPOSED | APPROVED | HIDDEN` and strict `DRAFT` author-only privacy.
   - Updated `ErrForbidden` (`403`) and `ErrNotFound` (`404`) trigger conditions.

3. **Frontend/Adapter API Contract ([API.md](../../.routing/API.md))**:
   - Documented optional `submit_for_review?: boolean` on `POST /api/v1/words` (`initial_sense.submit_for_review`) and `POST /api/v1/words/{id}/senses` (default `false` → `DRAFT`; `true` → `PROPOSED`).
   - Added `POST /api/v1/curation/senses/{senseId}/submit` (`DRAFT → PROPOSED`) and `POST /api/v1/curation/senses/{senseId}/withdraw` (`PROPOSED → DRAFT`, clears `APPROVE` votes while keeping `REQUEST_CHANGES` / `REJECT` notes) and updated `ICurationAPI` guarantees.

4. **Dictionary Service ([dictionary_service.md](../../.routing/services/dictionary_service.md))**:
   - Updated `review_state` to `DRAFT | PROPOSED | APPROVED | HIDDEN`.
   - Added `SubmitForReview bool` (`submit_for_review,omitempty`) to `CreateSenseRequest`.
   - Documented strict author-only privacy/editing on `DRAFT` (including examples and concept links, even against `ADMIN`) and `ADMIN`-only editing on `PROPOSED` / `APPROVED` / `HIDDEN`.

5. **Curation Service ([curation_service.md](../../.routing/services/curation_service.md))**:
   - Updated the Mermaid `stateDiagram-v2` and `SenseApproval` / `SenseQuorumItem` docs for `PROPOSED`.
   - Added `SubmitProposal` and `WithdrawProposal` to `CurationService` and `/api/v1/curation/senses/{senseId}/{submit,withdraw}` HTTP endpoints.
   - Updated `ListPendingQueue` (`state = 'PROPOSED'`), `GetProposalDetail` (`403` on private `DRAFT` viewed by non-author, even `ADMIN`), `SubmitVote` (requires `state = 'PROPOSED'`), and `sqlc` query notes (`DeleteApproveVotesBySenseID`).

## Verification Results

All checks from `spec.md` passed after final edits:
- `1-PROJECT-SPECIFICATION.md` (`PROPOSED` matches): `22` (`>= 5`)
- `DOMAIN.md` (`PROPOSED` matches): `6` (`>= 1`)
- `API.md` (`/curation/senses/{senseId}/(submit|withdraw)` matches): `2` (`>= 2`)
- `dictionary_service.md` (`PROPOSED` matches): `9` (`>= 2`)
- `curation_service.md` (`SubmitProposal|WithdrawProposal` matches): `6` (`>= 2`)
- `git status --short`: only the 5 allowed `.routing/` files and `.tickets/076-spec-proposed-review-state/` modified/added (alongside pre-existing untouched `MOCK-ENTRY.md`, `infra/terraform/.terraform.lock.hcl`, `.tickets/077-*`, `.tickets/078-*`).
