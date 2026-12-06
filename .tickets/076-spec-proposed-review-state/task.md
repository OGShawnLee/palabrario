# Ticket 076 — Academic & Service Spec Rework for `PROPOSED` Review State

## Context
Palabrario is introducing a dedicated **`PROPOSED`** state in `review_state` (`DRAFT | PROPOSED | APPROVED | HIDDEN`) from the bottom up:
- **`DRAFT`**: Strictly private to its author (`id_editor == actor`). Unlimited edits/deletes, never visible in the peer review queue, cannot receive quorum votes, not even visible to other admins.
- **`PROPOSED`**: Submitted by its author to the peer review queue. Visible to all editors and admins; frozen against non-admin edits while under review; receives peer votes (`APPROVE`, `REQUEST_CHANGES`, `REJECT`, respecting `RN07`); auto-promotes to `APPROVED` on 3 peer `APPROVE` votes (`RN06`).
- **Withdraw (`PROPOSED → DRAFT`)**: Author (or admin) can withdraw a `PROPOSED` sense back to `DRAFT` to revise it (e.g., after `REQUEST_CHANGES`). Withdrawing deletes prior `APPROVE` votes while keeping `REQUEST_CHANGES` / `REJECT` feedback notes visible as revision context.
- **`APPROVED` / `HIDDEN`**: Published / hidden states; editable/overridable only by `ADMIN` (`RN08`).

## Scope
### Allowed files
- `.routing/academic/1-PROJECT-SPECIFICATION.md`
- `.routing/DOMAIN.md`
- `.routing/API.md`
- `.routing/services/dictionary_service.md`
- `.routing/services/curation_service.md`
- `.tickets/076-spec-proposed-review-state/changelog.md`

### Out of scope
- Do NOT edit application code, SQL, or tests in this ticket (those are Tickets `077` and `078`).
- Do NOT run `git commit` or `git push`.

## Requirements
1. **`.routing/academic/1-PROJECT-SPECIFICATION.md`** (preserve formal Spanish academic tone):
   - Update all places where `DRAFT` was conflated with the peer quorum queue (intro/line 70, Glossary, `CU06`, `CU07`, `CU08`, `RN06`, `RF08`, `RF09`, `RF10`).
   - Define `DRAFT` (borrador privado del autor, edición ilimitada, invisible para otros usuarios) vs `PROPOSED` (propuesta enviada a la cola de curaduría por quórum, inmutable para el autor salvo retiro a borrador).
   - Document under **RN06** (or add **RN06b**) that withdrawing a `PROPOSED` sense back to `DRAFT` removes prior `APPROVE` votes while retaining `REQUEST_CHANGES` / `REJECT` feedback notes so reviewers always approve the final text.
   - Update **CU06** main flow & alternate flows (`2a` private draft editing, `2b` submit `DRAFT → PROPOSED`, `2c` withdraw `PROPOSED → DRAFT`).
   - Update **CU07** & **CU08** so quorum queue, voting, and the 3-approval trigger operate strictly on `PROPOSED` senses.
   - Update **RF08**, **RF09**, **RF10** acceptance criteria accordingly.
2. **`.routing/DOMAIN.md`**:
   - Update `review_state` enum (`DRAFT | PROPOSED | APPROVED | HIDDEN`) and document the state machine & strict `DRAFT` privacy rule.
3. **`.routing/API.md`**:
   - Add `POST /api/v1/curation/senses/{senseId}/submit` (`DRAFT → PROPOSED`) and `POST /api/v1/curation/senses/{senseId}/withdraw` (`PROPOSED → DRAFT`, clears `APPROVE` votes).
   - Document optional `submit_for_review` boolean on `POST /api/v1/words` (`initial_sense.submit_for_review`) and `POST /api/v1/words/{id}/senses`.
4. **`.routing/services/dictionary_service.md`**:
   - Update `review_state` to `DRAFT | PROPOSED | APPROVED | HIDDEN`.
   - Document `submit_for_review` on `CreateSenseRequest`, strict author-only privacy/editing on `DRAFT` (including examples and concept links), and `ADMIN`-only editing on `PROPOSED`/`APPROVED`/`HIDDEN`.
5. **`.routing/services/curation_service.md`**:
   - Update `ListPendingQueue` (`state = 'PROPOSED'`), `GetProposalDetail` (returns `403` if `DRAFT` and viewer is not author), `SubmitVote` (requires `state = 'PROPOSED'`), `SubmitProposal`, and `WithdrawProposal` (clears `APPROVE` votes, keeps `REQUEST_CHANGES`/`REJECT` notes).

## Deliverables
- Updated spec files in scope.
- `.tickets/076-spec-proposed-review-state/changelog.md`.
