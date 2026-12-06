# Ticket 084 — Comprehensive Domain Adapter & State-Machine Unit Suites (`bun test`)

## Context
Palabrario's client unit test suite currently covers `HTTPAdapter`, `WailsAdapter`, `useAsyncResource`, `arenaRoom.machine`, and `editorialPolicy.machine` (36 tests total), but has zero automated unit tests covering the stateful domain use cases (`CU01`–`CU14`) implemented by `MockAdapter` (auth/profile/tickets, dictionary/concepts CRUD, `DRAFT → PROPOSED → APPROVED / HIDDEN` curation lifecycle, content reports, Studio decks/collections, Arena match lifecycle, and Admin governance).

## Scope
### Allowed files
- `app/frontend/src/api/mock/__tests__/curation.spec.ts` (new)
- `app/frontend/src/api/mock/__tests__/dictionary.spec.ts` (new)
- `app/frontend/src/api/mock/__tests__/studio_arena_governance.spec.ts` (new)
- `app/frontend/src/api/mock/mock.adapter.ts` (ONLY if a real bug is uncovered by tests; document in changelog)
- `.tickets/084-domain-adapter-unit-test-suites/changelog.md`

### Out of scope
- Do NOT edit Vue views/components, `core-service/`, `SCHEMA_FINAL.sql`, `uno.config.ts`, or `e2e/`.
- Do NOT run `git commit` or `git push`.

## Requirements
Create 3 focused, deterministic `bun:test` suites under `app/frontend/src/api/mock/__tests__/`, each instantiating a fresh `MockAdapter` (never leaking state across tests):

1. **`curation.spec.ts` (`CU06`–`CU09`):**
   - `DRAFT` creation (`submit_for_review: false`) is visible in author's `listMyProposals("DRAFT")` and `getProposalDetail`, NOT in `listPendingQueue`, and throws `403` when another `EDITOR` or an `ADMIN` tries `getProposalDetail` on someone else's `DRAFT`.
   - `submitProposal` transitions `DRAFT → PROPOSED` and makes the sense appear in `listPendingQueue`; non-author `submitProposal` is rejected.
   - `submitVote` is rejected on `DRAFT` (`PROPOSED`-only), rejects author self-voting (`RN07`), records `REQUEST_CHANGES` notes, and promotes `PROPOSED → APPROVED` automatically upon 3 distinct peer `APPROVE` votes (`RN06`) — or verifies multi-peer quorum progression accurately with the mock accounts.
   - `withdrawProposal` transitions `PROPOSED → DRAFT`, deletes prior `APPROVE` votes, **preserves** `REQUEST_CHANGES`/`REJECT` feedback notes, and allows the author to re-edit and re-submit.
   - `adminOverrideState` transitions `PROPOSED`/`APPROVED`/`HIDDEN` cleanly for `ADMIN`, and respects private `DRAFT` guard for non-owned drafts.
   - Content Reports (`CU09`): `createReport` (`WORD`/`SENSE`/`EXAMPLE`), `listReports` with status filter, `resolveReport` (`RESOLVED_HIDDEN`, `RESOLVED_AMENDED`, `DISMISSED`).

2. **`dictionary.spec.ts` (`CU05`–`CU06`):**
   - Public reads: `getWordOfTheDay`, `searchWords` (with dialect & limit), `getWordById` (valid & `null` for missing ID), `listRegions` (non-empty, full names).
   - Word/Sense CRUD: `createWord` (both `submit_for_review: false` → `DRAFT` and `true` → `PROPOSED` for `EDITOR` / `APPROVED` for `ADMIN`), `updateWord` (including `image_url` set & clear), `createSense`, `updateSense`, `deleteSense`.
   - Example CRUD: `createExample`, `updateExample`, `deleteExample`.
   - Semantic Concepts & `concept_ids` hydration: `listConcepts`, `createConcept`, `linkSenseToConcept`, `unlinkSenseFromConcept`, verifying `concept_ids` persists on `getWordById` / `getProposalDetail`.

3. **`studio_arena_governance.spec.ts` (`CU01`–`CU04`, `CU10`–`CU14`):**
   - Auth & Profile (`CU01`): `signIn` (valid & invalid), `signUp`, `getMe`, `updateProfile`, `changePassword`, `signOut`, public profile (`getPublicProfile`).
   - Studio Decks & Collections (`CU10`–`CU11`): `createDeck`, `updateDeck`, `addSenseToDeck`, `removeSenseFromDeck`, `deleteDeck`; `createCollection`, `updateCollection`, `addDeckToCollection`, `removeDeckFromCollection`, `deleteCollection`; save/unsave public deck & collection (`listMyDecks`, `listMyCollections`).
   - Arena (`CU12`–`CU14`): `prepareMatch`, `findMatchRoom`, `listPublicWaitingMatches`, `listMatchHistory`, `getMatchReplay`.
   - Governance (`CU02`–`CU04`): `submitEditorRequest` (`NONE → PENDING`), `getMyEditorRequest`, `listEditorRequests`, `resolveEditorRequest` (`APPROVED` promotes role to `EDITOR`; `REJECTED` allows re-application); `listUsers`, `updateUserRoleOrStatus` (including `LAST_ADMIN_PROTECTED` guard); `createInvitationTicket`, `listInvitationTickets`, `redeemInvitationTicket`, `revokeInvitationTicket`.

## Deliverables
- 3 new unit test files under `app/frontend/src/api/mock/__tests__/`.
- `.tickets/084-domain-adapter-unit-test-suites/changelog.md`.
