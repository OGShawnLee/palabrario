# 047 — Governance, Curation, Lexicon Authoring & Media Contracts + Mock Parity

| Field | Value |
| :--- | :--- |
| **ID** | 047 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Full-Stack Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 1 of 5 for the Editor, Admin & Settings suite (`047`–`051`). Expands `IPalabrarioAPI` with `IGovernanceAPI`, `ICurationAPI`, `IMediaAPI`, `IAuthAPI` profile/password methods (`updateProfile`, `changePassword`), and `IDictionaryAPI` authoring/concept methods (`createWord`, `updateWord`, `createSense`, `updateSense`, `deleteSense`, `createExample`, `updateExample`, `deleteExample`, `listConcepts`, `createConcept`, `linkSenseToConcept`, `unlinkSenseFromConcept`). Implements full `WailsAdapter` bindings, stateful offline `MockAdapter` parity (`RN02`, `RN06`, `RN07`, `RN08`, `LAST_ADMIN_PROTECTED`), and `app/app_governance_test.go`.

## Scope

May create or edit:
- `app/app_governance_test.go` (create: BFF unit tests for `RedeemInvitationTicket`, `CreateEditorRequest`, `ResolveEditorRequest`, `UpdateUserRoleOrStatus` `409 LAST_ADMIN_PROTECTED`, `SubmitVote` `403 RN07`, `ResolveReport`)
- `app/frontend/src/api/contract/index.ts` (register `curation`, `governance`, `media`)
- `app/frontend/src/api/contract/auth.contract.ts` (add `updateProfile`, `changePassword`)
- `app/frontend/src/api/contract/dictionary.contract.ts` (add word/sense/example/concept authoring methods)
- `app/frontend/src/api/contract/curation.contract.ts` (create `ICurationAPI`)
- `app/frontend/src/api/contract/governance.contract.ts` (create `IGovernanceAPI`)
- `app/frontend/src/api/contract/media.contract.ts` (create `IMediaAPI` for `uploadImage`)
- `app/frontend/src/api/live/wails/wails.adapter.ts` (register `curation`, `governance`, `media`)
- `app/frontend/src/api/live/wails/auth.wails.ts` (implement `updateProfile`, `changePassword`)
- `app/frontend/src/api/live/wails/dictionary.wails.ts` (implement authoring/concept methods)
- `app/frontend/src/api/live/wails/curation.wails.ts` (create `WailsCurationAdapter`)
- `app/frontend/src/api/live/wails/governance.wails.ts` (create `WailsGovernanceAdapter`)
- `app/frontend/src/api/live/wails/media.wails.ts` (create `WailsMediaAdapter`)
- `app/frontend/src/api/mock/fixtures/governance.fixture.ts` (create: Spanish mock `SenseQuorumItem[]`, `ContentReport[]`, `EditorRequest[]`, `InvitationTicket[]`, `SemanticConcept[]`)
- `app/frontend/src/api/mock/mock.adapter.ts` (implement `MockCurationAPI`, `MockGovernanceAPI`, `MockMediaAPI`, `MockAuthAPI.updateProfile`/`changePassword`, and `MockDictionaryAPI` authoring/concepts with `localStorage` persistence)
- `.routing/API.md` (document `ICurationAPI`, `IGovernanceAPI`, `IMediaAPI`, and `IAuthAPI`/`IDictionaryAPI` additions)
- `.tickets/047-governance-curation-media-contracts-and-mock-parity/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/views/`, `app/frontend/src/components/`, `app/frontend/src/router/`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/governance_service.md](../../.routing/services/governance_service.md) (`RN02`, `RN08`, `LAST_ADMIN_PROTECTED`, `EditorRequest`, `InvitationTicket`, `UpdateUserRoleOrStatusRequest`).
- [.routing/services/curation_service.md](../../.routing/services/curation_service.md) (`RN06`, `RN07`, `RN08`, `CU07`–`CU09`, `SenseQuorumItem`, `SenseQuorumDetail`, `SubmitVoteRequest`, `AdminOverrideStateRequest`, `ContentReport`, `CreateReportRequest`, `ResolveReportRequest`).
- [.routing/services/dictionary_service.md](../../.routing/services/dictionary_service.md) & [.routing/services/media_service.md](../../.routing/services/media_service.md).
- [app/app_auth.go](../../app/app_auth.go), [app/app_dictionary.go](../../app/app_dictionary.go), [app/app_governance.go](../../app/app_governance.go), [app/app_media.go](../../app/app_media.go).
- [app/app_studio_test.go](../../app/app_studio_test.go) & [app/frontend/src/api/mock/mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts).

## Task

1. **Add `app/app_governance_test.go`:**
   - Test `RedeemInvitationTicket` (token refresh rotation), `CreateEditorRequest` (`409` duplicate pending), `UpdateUserRoleOrStatus` (`409 LAST_ADMIN_PROTECTED`), `SubmitVote` (`403 RN07`), and `ResolveReport` against `httptest.Server`.

2. **Expand Contracts (`app/frontend/src/api/contract/`):**
   - `auth.contract.ts`: add `updateProfile(req: UpdateProfileRequest): Promise<UserProfile>` and `changePassword(req: ChangePasswordRequest): Promise<void>`.
   - `dictionary.contract.ts`: add `createWord`, `updateWord`, `createSense`, `updateSense`, `deleteSense`, `createExample`, `updateExample`, `deleteExample`, `listConcepts`, `createConcept`, `linkSenseToConcept`, `unlinkSenseFromConcept`.
   - `curation.contract.ts`: `listPendingQueue(region?)`, `listMyProposals(state?)`, `getProposalDetail(senseId)`, `submitVote(senseId, req)`, `adminOverrideState(senseId, req)`, `createReport(req)`, `listReports(status?)`, `resolveReport(reportId, req)`.
   - `governance.contract.ts`: `redeemInvitationTicket(req)`, `createEditorRequest(req)`, `listMyEditorRequests()`, `listEditorRequests(status?)`, `resolveEditorRequest(id, req)`, `createInvitationTicket(req)`, `listInvitationTickets(activeOnly?)`, `revokeInvitationTicket(id)`, `listUsers(q?, role?, limit?, offset?)`, `updateUserRoleOrStatus(id, req)`.
   - `media.contract.ts`: `uploadImage(category: "avatar" | "credentials" | "word" | "sense", filename: string, bytes: number[]): Promise<ImageUploadResponse>`.
   - Register all on `IPalabrarioAPI` in `contract/index.ts`.

3. **Implement Wails Adapters (`app/frontend/src/api/live/wails/`):**
   - Implement every new method delegating to `@bindings/palabrario/app/app.js` using native `Promise<T>` return values and normalizing `null` slice outputs to `[]`.

4. **Implement Stateful Mock Parity (`governance.fixture.ts` + `mock.adapter.ts`):**
   - Seed an `ADMIN` mock account in `user.fixture.ts` or `governance.fixture.ts` (keep existing demo password `password123` consistent; add an `admin@palabrario.app` record without breaking existing tests) plus realistic Spanish `DRAFT` quorum proposals, `ContentReport[]`, `EditorRequest[]`, `InvitationTicket[]`, and `SemanticConcept[]`.
   - Enforce `requireActiveSession()` and exact role checks (`EDITOR`/`ADMIN` for curation, `ADMIN` for governance/reports/override, `RN02` one pending request, `RN06` auto-approve at 3 `APPROVE` votes, `RN07` forbid self-vote, `LAST_ADMIN_PROTECTED` on demoting/suspending sole admin).
   - Ensure `MockMediaAPI.uploadImage` generates a clean data URL / `ImageUploadResponse` so avatar/word/sense/credentials uploads work offline.

5. **Validation:**
   - Update `.routing/API.md`.
   - Run `go test -race -v ./...` in `app/` and `wails3 task check` in `app/` (both exit `0`).

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `047` for Governance, Curation, Authoring & Media contracts, Wails adapters, Mock parity, and BFF tests.
- Added `IGovernanceAPI`, `ICurationAPI`, `IMediaAPI`, `IAuthAPI` profile/password, and `IDictionaryAPI` authoring/concepts across contracts, `WailsAdapter`, and stateful `MockAdapter` (`RN02`, `RN06`–`RN08`, `LAST_ADMIN_PROTECTED`), added `app/app_governance_test.go` (`19/19` `-race` passing), updated `.routing/API.md`, and passed `wails3 task check` (`0`).
