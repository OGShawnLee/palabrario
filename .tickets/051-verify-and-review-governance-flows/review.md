# Review Report — Ticket 051: Governance, Editor, Admin & Settings Audit (`047`–`050`)

- **Verdict:** `APPROVED`
- **Reviewer Role:** Read-only Reviewer (`review`)
- **Scope Audited:** Tickets `047`, `048`, `049`, `050`
- **Source Files Modified by Reviewer:** None (only this `review.md` created; no `git commit`, `git push`, or `git merge` executed)

---

## 1. Executive Summary

All four tickets (`047`–`050`) satisfy their acceptance specifications, `DESIGN.md` monochrome and regional naming ground rules, RBAC route/UI isolation, and backend/frontend contract parity. Both `go test -race` suites (`app` and `core-service` against live PostgreSQL on `:5433`) and `wails3 task check` (`bindings` -> `vue-tsc --noEmit` -> `vite build` -> `go build .`) exited with code `0`. Four minor/non-blocking observations are documented in Section 5 for future polish.

---

## 2. Automated Verification & Command Results (Verbatim)

### 2.1 `app/` Go Race Suite (`go test -race -v ./...`)
- **Exit Code:** `0` (`4.211s`)
- **Observed Output:**
```text
=== RUN   TestConnectArenaRoom_404And403ErrorMapping
=== RUN   TestConnectArenaRoom_404And403ErrorMapping/404_room_unavailable
=== RUN   TestConnectArenaRoom_404And403ErrorMapping/403_forbidden_origin_or_access
--- PASS: TestConnectArenaRoom_404And403ErrorMapping (0.12s)
    --- PASS: TestConnectArenaRoom_404And403ErrorMapping/404_room_unavailable (0.07s)
    --- PASS: TestConnectArenaRoom_404And403ErrorMapping/403_forbidden_origin_or_access (0.04s)
=== RUN   TestConnectArenaRoom_401RefreshAndRetrySuccess
--- PASS: TestConnectArenaRoom_401RefreshAndRetrySuccess (0.08s)
=== RUN   TestConnectArenaRoom_401EvictsSessionWhenRefreshSucceedsButRoomStillRejects
--- PASS: TestConnectArenaRoom_401EvictsSessionWhenRefreshSucceedsButRoomStillRejects (0.13s)
=== RUN   TestFindMatchRoom_ListMatchHistory_And_GetMatchReplay
--- PASS: TestFindMatchRoom_ListMatchHistory_And_GetMatchReplay (0.05s)
=== RUN   TestSignInPersistsRefreshTokenAndSignOutClears
--- PASS: TestSignInPersistsRefreshTokenAndSignOutClears (0.04s)
=== RUN   TestRestartRecoveryGetMeRefreshesPersistedSession
--- PASS: TestRestartRecoveryGetMeRefreshesPersistedSession (0.04s)
=== RUN   TestGetMeUnauthenticatedAndCorruptFileAndTransientError
--- PASS: TestGetMeUnauthenticatedAndCorruptFileAndTransientError (0.03s)
=== RUN   TestSingleFlightAutoRefreshAcrossConcurrentRequestsAndUploadImage
--- PASS: TestSingleFlightAutoRefreshAcrossConcurrentRequestsAndUploadImage (0.04s)
=== RUN   TestSuspendedAccountAndFailedRefreshEvictSession
=== RUN   TestSuspendedAccountAndFailedRefreshEvictSession/403_ACCOUNT_SUSPENDED_clears_RAM_and_deletes_session.json
=== RUN   TestSuspendedAccountAndFailedRefreshEvictSession/Failed_401_refresh_clears_RAM_and_deletes_session.json
--- PASS: TestSuspendedAccountAndFailedRefreshEvictSession (0.04s)
    --- PASS: TestSuspendedAccountAndFailedRefreshEvictSession/403_ACCOUNT_SUSPENDED_clears_RAM_and_deletes_session.json (0.02s)
    --- PASS: TestSuspendedAccountAndFailedRefreshEvictSession/Failed_401_refresh_clears_RAM_and_deletes_session.json (0.02s)
=== RUN   TestUpdateProfileAndRedeemTicketRotateAccessToken
--- PASS: TestUpdateProfileAndRedeemTicketRotateAccessToken (0.03s)
=== RUN   TestConnectArenaRoomUsesAuthorizationBearerHeader
--- PASS: TestConnectArenaRoomUsesAuthorizationBearerHeader (0.02s)
=== RUN   TestFindMatchRoomUsesAPIErrorNotFoundAndNetworkErrorSanitized
--- PASS: TestFindMatchRoomUsesAPIErrorNotFoundAndNetworkErrorSanitized (0.01s)
=== RUN   TestRedeemInvitationTicketRotatesSessionAndReturnsPromotedProfile
--- PASS: TestRedeemInvitationTicketRotatesSessionAndReturnsPromotedProfile (0.03s)
=== RUN   TestCreateAndResolveEditorRequestAndRN02DuplicateConflict
--- PASS: TestCreateAndResolveEditorRequestAndRN02DuplicateConflict (0.02s)
=== RUN   TestUpdateUserRoleOrStatusPreserves409LastAdminProtected
--- PASS: TestUpdateUserRoleOrStatusPreserves409LastAdminProtected (0.04s)
=== RUN   TestSubmitVotePreserves403RN07AndDecodesQuorumDetail
--- PASS: TestSubmitVotePreserves403RN07AndDecodesQuorumDetail (0.03s)
=== RUN   TestResolveReportUpdatesStatusAndReturnsContentReport
--- PASS: TestResolveReportUpdatesStatusAndReturnsContentReport (0.02s)
=== RUN   TestListMasteryItemsDecodesStudyCardItemsWithMasteryAndExamples
--- PASS: TestListMasteryItemsDecodesStudyCardItemsWithMasteryAndExamples (0.02s)
=== RUN   TestGetDeckPreserves404And403APIErrors
--- PASS: TestGetDeckPreserves404And403APIErrors (0.01s)
PASS
ok  	palabrario/app	4.211s
```

### 2.2 `core-service/` Service Race Suite (`go test -race -count=1 ./internal/service/...`)
- **Exit Code:** `0` (`64.115s` against live Vagrant PostgreSQL on `127.0.0.1:5433`)
- **Observed Output:**
```text
ok  	palabrario/core-service/internal/service	64.115s
```

### 2.3 `app/` Full Bindings, Type-Check, Bundle & Go Build (`wails3 task check`)
- **Exit Code:** `0`
- **Observed Output Summary:**
```text
task: [bindings] wails3 generate bindings -clean=true -ts
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 26.3757621s.
task: [check] bun run --cwd frontend type-check ($ vue-tsc --noEmit)
task: [check] bun run --cwd frontend build ($ vite build --mode production)
✓ 2563 modules transformed.
✓ built in 11.03s
task: [check] go build .
WAILS_CHECK_EXIT=0
```

### 2.4 Static Grep Hygiene Checks
- **`@bindings/palabrario/app/app` in `views/`, `components/`, `composables/`:**
```text
app/frontend/src/components/WindowBar.vue:2:import { OnClose, OnMaximize, OnMinimize } from "@bindings/palabrario/app/app.js"
```
  - Zero domain API imports from `@bindings/palabrario/app/app` in `views/`, `composables/`, or any `047`–`050` component (only pre-existing `WindowBar.vue` desktop window controls).
- **`flag_emoji|flagEmoji|FlagEmoji` in `views/` and `components/`:** `0` matches.
- **`region_code|dialect_code|anchor_dialect` in `views/` and `components/`:** Only internal state/filter bindings and `REGIONS` lookups (`EditorView.vue:277,358`, `ProposalReviewDialog.vue:257`, `LexiconProposalForm.vue:73,79,114,255,257,285,312,507,548-550`, `AdminUsersTab.vue:249`, `SettingsView.vue:23,37,48,128,531-535`). Zero raw dialect codes (`MX`, `CO`, `CU`, `CL`, etc.) rendered to users.
- **ALL-CAPS enum display labels in `048`–`050` views/components:** Zero raw ALL-CAPS enum codes rendered in UI templates; all states, frequencies, report reasons, target types, review decisions, and roles map through explicit human-readable formatters (`formatStateLabel`, `formatFrequencyLabel`, `formatCefrLabel`, `formatDecisionLabel`, `formatTargetType`, `formatReason`, `formatStatus`, `formatRoleLabel`, `formatRequestStatus`, `REPORT_REASONS`).

---

## 3. Contract & BFF Parity Audit (`047`)

| Contract | File | DTO Source | `WailsAdapter` | `MockAdapter` | Parity Verdict |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `IPalabrarioAPI` | [index.ts](../../app/frontend/src/api/contract/index.ts#L19-L28) | `@bindings/palabrario/pkg/models/index.js` | [wails.adapter.ts](../../app/frontend/src/api/live/wails/wails.adapter.ts#L11-L20) | [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts#L3506-L3515) | **PASS** |
| `IGovernanceAPI` | [governance.contract.ts](../../app/frontend/src/api/contract/governance.contract.ts#L12-L23) | `pkg/models` | [governance.wails.ts](../../app/frontend/src/api/live/wails/governance.wails.ts#L14-L77) | [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts#L3111-L3459) | **PASS** |
| `ICurationAPI` | [curation.contract.ts](../../app/frontend/src/api/contract/curation.contract.ts#L12-L21) | `pkg/models` | [curation.wails.ts](../../app/frontend/src/api/live/wails/curation.wails.ts#L26-L81) | [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts#L2779-L3109) | **PASS** |
| `IMediaAPI` | [media.contract.ts](../../app/frontend/src/api/contract/media.contract.ts#L5-L11) | `pkg/models` | [media.wails.ts](../../app/frontend/src/api/live/wails/media.wails.ts#L16-L28) | [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts#L3461-L3504) | **PASS** |
| `IAuthAPI` | [auth.contract.ts](../../app/frontend/src/api/contract/auth.contract.ts#L10-L19) | `pkg/models` | [auth.wails.ts](../../app/frontend/src/api/live/wails/auth.wails.ts#L20-L82) | [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts#L762-L1016) | **PASS** |
| `IDictionaryAPI` | [dictionary.contract.ts](../../app/frontend/src/api/contract/dictionary.contract.ts#L16-L33) | `pkg/models` | [dictionary.wails.ts](../../app/frontend/src/api/live/wails/dictionary.wails.ts#L18-L110) | [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts#L1075-L1646) | **PASS** |

- **Native Promises & Null Normalization:** All contract methods return native `Promise<T>`. `WailsGovernanceAdapter`, `WailsCurationAdapter`, and `WailsDictionaryAdapter` normalize Go `nil` slices to `[]`, and `WailsCurationAdapter.getProposalDetail` ([curation.wails.ts:35-44](../../app/frontend/src/api/live/wails/curation.wails.ts#L35-L44)) maps `404`/not-found errors to `null` while rethrowing `403`/`409`/network errors.
- **Session Rotation on Role/Profile Mutation:** [app_governance.go:16-25](../../app/app_governance.go#L16-L25) (`RedeemInvitationTicket`) and [app_auth.go:95-104](../../app/app_auth.go#L95-L104) (`UpdateProfile`) call `a.refreshSession(a.context())` after success so JWT claims stay aligned; verified by `TestRedeemInvitationTicketRotatesSessionAndReturnsPromotedProfile` and `TestUpdateProfileAndRedeemTicketRotateAccessToken` in [app_governance_test.go](../../app/app_governance_test.go#L18-L77).
- **Mock Fixtures:** [governance.fixture.ts](../../app/frontend/src/api/mock/fixtures/governance.fixture.ts#L17-L324) seeds `admin@palabrario.app` (`RoleAdmin`), Spanish `DRAFT` proposals (`Chamba`, `Fome`, `Aparcero`), `ContentReport[]`, `EditorRequest[]`, `InvitationTicket[]` (`PAL-UNAM-2026`, `PAL-CERVANTES-2026`), and `SemanticConcept[]`.

---

## 4. RBAC, Business Rules & Role Matrix Audit (`048`–`050`)

### 4.1 Role Access Matrix Verification

| Actor | `/editor` | `/admin` | `/settings` | `TopBar` Links | Content Reporting |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Anonymous** | Redirects to `/auth/sign-in?redirect=/editor` ([router/index.ts:209-211](../../app/frontend/src/router/index.ts#L209-L211)) | Redirects to `/auth/sign-in?redirect=/admin` | Redirects to `/auth/sign-in?redirect=/settings` | Only `Sign In` / `Sign Up` ([TopBarDesktopStatus.vue:30-33](../../app/frontend/src/components/TopBarDesktopStatus.vue#L30-L33), [TopBarMobileMenu.vue:70-79](../../app/frontend/src/components/TopBarMobileMenu.vue#L70-L79)) | `"Report Sense"` & `"Report Word"` redirect to `/auth/sign-in?redirect=...` ([WordOfTheDayCard.vue:53-92](../../app/frontend/src/components/dictionary/WordOfTheDayCard.vue#L53-L92)) |
| **`RoleLearner`** | Redirected to `/dictionary` by `meta.allowedRoles` ([router/index.ts:159,215-220](../../app/frontend/src/router/index.ts#L215-L220)) | Redirected to `/dictionary` by `meta.allowedRoles` ([router/index.ts:169,215-220](../../app/frontend/src/router/index.ts#L215-L220)) | Allowed (`Home / Settings` breadcrumb) | `Profile`, `Settings`, `Sign Out` (no `Editor` or `Admin`) | Opens `ReportContentDialog` for `SENSE` / `WORD` |
| **`RoleEditor`** | Allowed (`Home / Editor` breadcrumb) | Redirected to `/dictionary` by `meta.allowedRoles` | Allowed; shows Editorial Privileges card linking to `/editor` ([SettingsView.vue:728-752](../../app/frontend/src/views/SettingsView.vue#L728-L752)) | Shows `Editor`, hides `Admin` ([TopBarDesktopStatus.vue:15-20,49-50](../../app/frontend/src/components/TopBarDesktopStatus.vue#L15-L20)) | Opens `ReportContentDialog` |
| **`RoleAdmin`** | Allowed + sees `Admin override` (`RN08`) in [ProposalReviewDialog.vue:433-491](../../app/frontend/src/components/editor/ProposalReviewDialog.vue#L433-L491) | Allowed (`Home / Admin` breadcrumb) | Allowed; shows `/editor` + `/admin` links | Shows both `Editor` and `Admin` | Opens `ReportContentDialog` |

### 4.2 Business Rules & Contract Alignment
- **`RN02` (Single Pending Editor Request):** Enforced in Go ([governance_service.go:71-93](../../core-service/internal/service/governance_service.go#L71-L93)), Mock ([mock.adapter.ts:3169-3190](../../app/frontend/src/api/mock/mock.adapter.ts#L3169-L3190)), and UI ([SettingsView.vue:250-252,837-842](../../app/frontend/src/views/SettingsView.vue#L837-L842) hides the form when `hasPendingRequest` is true).
- **`RN06` (Quorum of 3 Approvals):** Enforced in PostgreSQL trigger (`TestCurationService_RN06_QuorumThreeVotesAutoApprove`), Mock ([mock.adapter.ts:2944-2952](../../app/frontend/src/api/mock/mock.adapter.ts#L2944-L2952)), and displayed as `approvals_count / 3` (`tabular-nums`) in [EditorView.vue:288-290](../../app/frontend/src/views/EditorView.vue#L288-L290) and [ProposalReviewDialog.vue:275-285](../../app/frontend/src/components/editor/ProposalReviewDialog.vue#L275-L285).
- **`RN07` (No Self-Approval):** Enforced in Go ([curation_service.go:228-231](../../core-service/internal/service/curation_service.go#L228-L231)), Mock ([mock.adapter.ts:2909-2913](../../app/frontend/src/api/mock/mock.adapter.ts#L2909-L2913)), and UI ([ProposalReviewDialog.vue:107-110,365-370](../../app/frontend/src/components/editor/ProposalReviewDialog.vue#L365-L370) replaces voting form with `"You cannot vote on your own proposal (RN07)."`). Feedback notes are required for `REQUEST_CHANGES` and `REJECT` ([ProposalReviewDialog.vue:114-123](../../app/frontend/src/components/editor/ProposalReviewDialog.vue#L114-L123)).
- **`RN08` (Admin Override & Ticket Issuance):** `AdminOverrideState` restricted to `RoleAdmin` in [router.go:205-209](../../core-service/internal/api/router.go#L205-L209), Mock ([mock.adapter.ts:2964-2965](../../app/frontend/src/api/mock/mock.adapter.ts#L2964-L2965)), and [ProposalReviewDialog.vue:112,434](../../app/frontend/src/components/editor/ProposalReviewDialog.vue#L434). Ticket creation/listing/revocation restricted to `RoleAdmin` and verified in [AdminTicketsTab.vue](../../app/frontend/src/components/admin/AdminTicketsTab.vue).
- **`LAST_ADMIN_PROTECTED` (`409` Handling):** Enforced in Go ([governance_service.go:275-287](../../core-service/internal/service/governance_service.go#L275-L287)), verified in [app_governance_test.go:172-197](../../app/app_governance_test.go#L172-L197), enforced in Mock ([mock.adapter.ts:3420-3429](../../app/frontend/src/api/mock/mock.adapter.ts#L3420-L3429)), and surfaced in `role="alert"` with select rollback in [AdminUsersTab.vue:53-61,125-128,161-174](../../app/frontend/src/components/admin/AdminUsersTab.vue#L53-L61).
- **`SPAM_OR_VANDALISM` Report Reason Alignment:** [ReportContentDialog.vue:10-43](../../app/frontend/src/components/dictionary/ReportContentDialog.vue#L10-L43) submits exact backend enum values (`INACCURATE`, `OFFENSIVE_UNMARKED`, `SPAM_OR_VANDALISM`, `DUPLICATE`, `OTHER`) matching [curation_service.go:354-360](../../core-service/internal/service/curation_service.go#L354-L360), and [AdminReportsTab.vue:52-68](../../app/frontend/src/components/admin/AdminReportsTab.vue#L52-L68) maps them to human-readable labels.
- **Session Sync (`useAuth().setUser`):** [SettingsView.vue:131,217](../../app/frontend/src/views/SettingsView.vue#L131) calls `setUser(updatedUser)` from [useAuth.ts:81-84](../../app/frontend/src/composables/useAuth.ts#L81-L84) after both `updateProfile` and `redeemInvitationTicket`, immediately refreshing `TopBar` role links and `router.beforeEach` access without page reload.
- **Breadcrumbs & Sign-Out Cleanup:** `/editor`, `/admin`, and `/settings` define `Home / Editor`, `Home / Admin`, and `Home / Settings` in [router/index.ts:154-181](../../app/frontend/src/router/index.ts#L154-L181). All views that mutate `breadcrumbLeafLabel` reset it on unmount, and [TopBar.vue:24-34](../../app/frontend/src/components/TopBar.vue#L24-L34) checks `route.meta.requiresAuth` on sign-out so signing out from `/editor`, `/admin`, or `/settings` cleanly redirects to `/`.

---

## 5. Non-Blocking Observations & Follow-Up Notes

1. **External `credentials_url` vs. Backend `RN12` Validation ([SettingsView.vue:884-897](../../app/frontend/src/views/SettingsView.vue#L884-L897) & [helpers.go:74-117](../../core-service/internal/service/helpers.go#L74-L117)):**
   - `SettingsView.vue` invites learners to `"Paste a verification URL (faculty profile, ORCID) or upload an image of your academic credentials (max 5 MB)"` with `placeholder="https://..."`.
   - However, `core-service` `GovernanceService.CreateEditorRequest` calls `ValidateInternalMediaURL(req.CredentialsURL)`, which rejects any URL whose path does not start with `/uploads/{avatar|avatars|credentials|word|sense}/` (blocking external `https://orcid.org/...` links on the live backend, while uploaded credentials images `/uploads/credentials/...` succeed). Either `ValidateInternalMediaURL` should be scoped to uploaded media / allow `https://` for `credentials_url`, or the `SettingsView.vue` field should be restricted to image upload only in a follow-up ticket.
2. **Mock Credentials Image Preview in Admin Console ([AdminEditorRequestsTab.vue:58-62,205-215](../../app/frontend/src/components/admin/AdminEditorRequestsTab.vue#L58-L62)):**
   - `isSafeExternalUrl` allows `https://`, `http://`, and `/`, which works for live `image-service` paths (`/uploads/credentials/...`) but omits `data:image/...` previews produced by `MockMediaAPI` in offline mock mode (unlike [SettingsView.vue:295-298,811-817](../../app/frontend/src/views/SettingsView.vue#L295-L298), which checks `isImageDataUrl`).
3. **Pre-Read File Size Check in Proposal Wizard ([LexiconProposalForm.vue:160-192](../../app/frontend/src/components/editor/LexiconProposalForm.vue#L160-L192)):**
   - Unlike `SettingsView.vue:80-89`, `LexiconProposalForm.vue` reads `file.arrayBuffer()` before checking `file.size === 0 || file.size > 5 * 1024 * 1024`, so oversized files are copied into memory before `api.media.uploadImage` rejects them.
4. **Pre-Existing `WindowBar.vue` Binding Import ([WindowBar.vue:2](../../app/frontend/src/components/WindowBar.vue#L2)):**
   - `WindowBar.vue` retains its pre-existing `OnClose, OnMaximize, OnMinimize` import from `@bindings/palabrario/app/app.js` for frameless desktop window controls; zero domain views, components, or composables import `@bindings/palabrario/app/app`.
