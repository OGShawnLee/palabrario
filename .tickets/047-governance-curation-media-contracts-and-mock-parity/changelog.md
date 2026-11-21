# 047 — Changelog: Governance, Curation, Lexicon Authoring & Media Contracts + Mock Parity

## Summary of Changes

1. **BFF Unit Tests (`app/app_governance_test.go`)**
   - Added `httptest.Server` tests covering:
     - `TestRedeemInvitationTicketRotatesSessionAndReturnsPromotedProfile` (verifies `POST /api/v1/governance/tickets/redeem` followed by single-shot `POST /api/v1/auth/refresh` rotation and updated RAM/disk tokens)
     - `TestCreateAndResolveEditorRequestAndRN02DuplicateConflict` (verifies `201 Created`, `409 Conflict` duplicate pending request per `RN02`, and `PUT /api/v1/governance/editor-requests/{id}/resolve`)
     - `TestUpdateUserRoleOrStatusPreserves409LastAdminProtected` (verifies `409 LAST_ADMIN_PROTECTED` `*APIError` preservation)
     - `TestSubmitVotePreserves403RN07AndDecodesQuorumDetail` (verifies `403` `RN07` self-approval rejection and `200 OK` `SenseQuorumDetail` decoding)
     - `TestResolveReportUpdatesStatusAndReturnsContentReport` (verifies `PUT /api/v1/reports/{id}/resolve` status transition and `ContentReport` decoding)

2. **Frontend API Contracts (`app/frontend/src/api/contract/`)**
   - `auth.contract.ts`: Added `updateProfile(req: UpdateProfileRequest): Promise<UserProfile>` and `changePassword(req: ChangePasswordRequest): Promise<void>`.
   - `dictionary.contract.ts`: Added `createWord`, `updateWord`, `createSense`, `updateSense`, `deleteSense`, `createExample`, `updateExample`, `deleteExample`, `listConcepts`, `createConcept`, `linkSenseToConcept`, `unlinkSenseFromConcept`.
   - `curation.contract.ts`: Created `ICurationAPI` (`listPendingQueue`, `listMyProposals`, `getProposalDetail`, `submitVote`, `adminOverrideState`, `createReport`, `listReports`, `resolveReport`).
   - `governance.contract.ts`: Created `IGovernanceAPI` (`redeemInvitationTicket`, `createEditorRequest`, `listMyEditorRequests`, `listEditorRequests`, `resolveEditorRequest`, `createInvitationTicket`, `listInvitationTickets`, `revokeInvitationTicket`, `listUsers`, `updateUserRoleOrStatus`).
   - `media.contract.ts`: Created `IMediaAPI` (`uploadImage(category: MediaCategory, filename: string, bytes: number[]): Promise<ImageUploadResponse>`).
   - `index.ts`: Exported and registered `curation`, `governance`, and `media` on `IPalabrarioAPI`. All contracts import DTOs from `@bindings/palabrario/pkg/models/index.js` and return native `Promise<T>`.

3. **Wails Live Adapters (`app/frontend/src/api/live/wails/`)**
   - Updated `auth.wails.ts`, `dictionary.wails.ts`, and `wails.adapter.ts`.
   - Created `curation.wails.ts`, `governance.wails.ts`, and `media.wails.ts`.
   - Normalized `null` slices to `[]`, mapped `404`/not-found errors in `getProposalDetail` to `null` while preserving `403`/`409` errors, and encoded `number[]` to base64 in `WailsMediaAdapter.uploadImage` to match Wails `[]byte` bindings.

4. **Mock Fixtures & Offline Parity (`app/frontend/src/api/mock/`)**
   - Created `fixtures/governance.fixture.ts` seeding `admin@palabrario.app` (password `password123`), Spanish `DRAFT` quorum proposals (`Chamba`, `Fome`, `Aparcero`), `ContentReport[]`, `EditorRequest[]`, `InvitationTicket[]` (`PAL-UNAM-2026`, `PAL-CERVANTES-2026`), and `SemanticConcept[]`.
   - Updated `mock.adapter.ts` to merge `mockAdminAccountRecord` in `readAccountsStorage()`, persist words/concepts/proposals/reports/editor requests/tickets/redemptions in `localStorage`, and implement `MockAuthAPI.updateProfile`/`changePassword`, `MockDictionaryAPI` authoring/concepts, `MockCurationAPI`, `MockGovernanceAPI`, and `MockMediaAPI` with `requireActiveSession()`, role checks, `RN02`, `RN06` (3-vote auto-approve), `RN07` (no self-vote), `RN08`, and `LAST_ADMIN_PROTECTED`.

5. **Documentation (`.routing/API.md`)**
   - Updated directory structure, `IAuthAPI`, and added Section 10 documenting `IDictionaryAPI` authoring/concepts, `ICurationAPI`, `IGovernanceAPI`, `IMediaAPI`, and mock fixtures.

## Verification Outputs

### `go test -race -v ./...` (in `app/`)
- **Exit code:** `0`
- **Result:** All 19 top-level tests (including all 5 new tests in `app/app_governance_test.go`) passed in `5.898s`:
  - `TestRedeemInvitationTicketRotatesSessionAndReturnsPromotedProfile` — PASS
  - `TestCreateAndResolveEditorRequestAndRN02DuplicateConflict` — PASS
  - `TestUpdateUserRoleOrStatusPreserves409LastAdminProtected` — PASS
  - `TestSubmitVotePreserves403RN07AndDecodesQuorumDetail` — PASS
  - `TestResolveReportUpdatesStatusAndReturnsContentReport` — PASS
  - All existing `app_auth_test.go`, `app_arena_test.go`, and `app_studio_test.go` tests — PASS

### `wails3 task check` (in `app/`)
- **Exit code:** `0`
- **Steps:**
  - `wails3 generate bindings -clean=true -ts` — Processed 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models
  - `bun run --cwd frontend type-check` (`vue-tsc --noEmit`) — PASS
  - `bun run --cwd frontend build` (`vite build --mode production`) — built in `25.77s`
  - `go build .` — PASS
