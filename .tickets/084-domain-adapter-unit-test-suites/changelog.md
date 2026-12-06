# Changelog — Ticket 084: Comprehensive Domain Adapter & State-Machine Unit Suites (`bun test`)

## Summary
Added 30 deterministic domain unit tests across 3 new `bun:test` suites under `app/frontend/src/api/mock/__tests__/`, each using a fresh in-memory `localStorage` and a fresh `MockAdapter` instance per test so zero state leaks across tests:

1. **`app/frontend/src/api/mock/__tests__/curation.spec.ts` (9 tests, `CU06`–`CU09`):**
   - Strict `DRAFT` privacy (`listMyProposals("DRAFT")`, `getProposalDetail`, hidden from `listPendingQueue`, `403 Forbidden` for non-author `EDITOR` and `ADMIN`).
   - `submitProposal` (`DRAFT → PROPOSED`, non-author rejection).
   - `submitVote` (`PROPOSED`-only guard, `RN07` self-vote rejection, required `feedback_notes` on `REQUEST_CHANGES`, `RN06` 3-peer `APPROVE` quorum promotion `PROPOSED → APPROVED`).
   - `withdrawProposal` (`PROPOSED → DRAFT`, clears `APPROVE` votes, preserves `REQUEST_CHANGES` notes, allows re-edit & re-submission).
   - `adminOverrideState` (`PROPOSED`/`APPROVED`/`HIDDEN` transitions + private `DRAFT` guard).
   - Content reports (`WORD`/`SENSE`/`EXAMPLE` creation, `listReports` filtering, `resolveReport` with `RESOLVED_AMENDED`, `RESOLVED_HIDDEN`, `DISMISSED`).

2. **`app/frontend/src/api/mock/__tests__/dictionary.spec.ts` (10 tests, `CU05`–`CU06`):**
   - Public reads: `getWordOfTheDay`, `searchWords` (dialect + limit), `getWordById` (valid & `null` for missing ID), `listRegions` (non-empty full names).
   - Word/Sense CRUD: `createWord` (`DRAFT`/`PROPOSED` for `EDITOR`, `APPROVED` for `ADMIN`), `updateWord` (`image_url` set & clear), `createSense`, `updateSense`, `deleteSense`.
   - Example CRUD: `createExample`, `updateExample`, `deleteExample`.
   - Semantic concepts & `concept_ids` hydration: `listConcepts`, `createConcept`, `linkSenseToConcept`, `unlinkSenseFromConcept`, verified via `getWordById` and `getProposalDetail`.

3. **`app/frontend/src/api/mock/__tests__/studio_arena_governance.spec.ts` (11 tests, `CU01`–`CU04`, `CU10`–`CU14`):**
   - Auth & Profile (`CU01`): `signIn` (valid & invalid), `signUp`, `getMe`, `updateProfile`, `changePassword`, `signOut`, `getPublicProfileByUsername`.
   - Studio Decks & Collections (`CU10`–`CU11`): `createDeck`, `updateDeck`, `addDeckItem`, `removeDeckItem`, `deleteDeck`; `createCollection`, `updateCollection` (deck linking/unlinking), `deleteCollection`; `saveDeck`/`unsaveDeck` (`listStudioDecks`) and `saveCollection`/`unsaveCollection` (`listStudioCollections`).
   - Arena (`CU12`–`CU14`): `listPublicWaitingMatches`, `prepareMatch`, `findMatchRoom`, `listMatchHistory`, `getMatchReplay`.
   - Governance (`CU02`–`CU04`): `createEditorRequest`, `listMyEditorRequests`, `listEditorRequests`, `resolveEditorRequest` (`REJECTED` re-apply + `APPROVED` role promotion to `EDITOR`); `listUsers`, `updateUserRoleOrStatus` (`LAST_ADMIN_PROTECTED` guard); `createInvitationTicket`, `listInvitationTickets`, `redeemInvitationTicket`, `revokeInvitationTicket`.

## Bug Fixed in `mock.adapter.ts`
- **`MockCurationAPI.adminOverrideState`:** Added a missing private `DRAFT` guard (`if (prop.proposal.state === "DRAFT" && prop.proposal.author_id !== user.id_user)`) so administrators cannot override another author's private `DRAFT` sense, matching `getProposalDetail` and `editorialPolicy.machine.ts`.

## Verification Results
- `bun test --cwd app/frontend`: **`66 pass, 0 fail`** across 8 files (`329 expect()` calls, `>= 65` threshold met).
- `bun x vue-tsc --noEmit` (in `app/frontend`): exited `0`.
- `bun run --cwd app/frontend build`: exited `0`.
