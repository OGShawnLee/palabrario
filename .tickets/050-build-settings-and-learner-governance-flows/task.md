# 050 — Build Settings Route (`/settings`), Editor Applications, Ticket Redemption & Content Reporting

| Field | Value |
| :--- | :--- |
| **ID** | 050 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 4 of 5 for the Editor, Admin & Settings suite (`047`–`051`; depends on `047`). Replaces the `/settings` placeholder with a complete account settings view (profile, avatar upload, anchor dialect, password change, Redeem Invitation Ticket `CU04`, and Apply for Editor `CU02`/`RN02`), and wires `"Report Word"` / `"Report Sense"` in `WordOfTheDayCard.vue` to a reusable `ReportContentDialog.vue` (`CU09`).

## Scope

May create or edit:
- `app/frontend/src/router/index.ts` (add `Home / Settings` breadcrumb on `/settings`)
- `app/frontend/src/views/SettingsView.vue` (replace placeholder with full Settings & Governance Application sections)
- `app/frontend/src/components/dictionary/ReportContentDialog.vue` (create: modal for `WORD` / `SENSE` / `EXAMPLE` reports via `api.curation.createReport`)
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue` (wire `"Report Sense"` and `"Report Word"` buttons to `ReportContentDialog`, gating anonymous users to `/auth/sign-in?redirect=...`)
- `.tickets/050-build-settings-and-learner-governance-flows/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/api/`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/governance_service.md](../../.routing/services/governance_service.md) (`CreateEditorRequestDTO`, `EditorRequest`, `RedeemTicketRequest`, `RN02`), [.routing/services/curation_service.md](../../.routing/services/curation_service.md) (`CreateReportRequest`), [.routing/services/identity_service.md](../../.routing/services/identity_service.md) (`UpdateProfileRequest`, `ChangePasswordRequest`).
- [app/frontend/src/composables/useAuth.ts](../../app/frontend/src/composables/useAuth.ts), [app/frontend/src/data/regions.ts](../../app/frontend/src/data/regions.ts), [app/frontend/src/components/ui/AppDialog.vue](../../app/frontend/src/components/ui/AppDialog.vue).
- [app/frontend/src/components/dictionary/WordOfTheDayCard.vue](../../app/frontend/src/components/dictionary/WordOfTheDayCard.vue).

## Task

1. **Build `SettingsView.vue` (`/settings`, `Home / Settings` breadcrumb):**
   - **Profile & Anchor Dialect:** Edit `name`, `anchor_dialect` (using `REGIONS` full names), and upload avatar (`api.media.uploadImage("avatar", ...)` -> `api.auth.updateProfile`), displaying `@currentUser.user_name` and `email` read-only (`UpdateProfileRequest` has `{ name, anchor_dialect, avatar_url }` only). Call `setUser(updatedUser)` from `useAuth()` on save (do not rely on `init()`, which returns early after initialization).
   - **Password:** Change password form (`current_password`, `new_password`, `api.auth.changePassword`) with inline validation & confirmation.
   - **Invitation Ticket Redemption (`CU04`):** Input code + `"Redeem Ticket"` (`api.governance.redeemInvitationTicket`), calling `setUser(updatedUser)` from `useAuth()` so an instant `EDITOR` promotion immediately unlocks `/editor` in `TopBar` and `router`.
   - **Apply for Editor (`CU02`, `RN02`):** For `LEARNER` accounts, show past requests (`api.governance.listMyEditorRequests()`) with human-readable `Pending` / `Approved` / `Rejected` badges (no ALL-CAPS raw enum strings) and `review_notes`; if no pending request exists, render the application form (`institution_name`, auto-growing `justification` `<textarea>` using `field-sizing: content` `>= 20` chars, optional `credentials_url` or credentials image upload via `api.media.uploadImage("credentials", ...)`). For `EDITOR`/`ADMIN`, show a calm status card noting current editorial privileges and a direct link to `/editor`.

2. **Wire Content Reporting (`ReportContentDialog.vue` + `WordOfTheDayCard.vue`):**
   - Build `ReportContentDialog.vue` on `AppDialog.vue` accepting `targetType: "WORD" | "SENSE" | "EXAMPLE"`, `wordId?: number | null`, `senseId?: number | null`, `exampleId?: number | null`, and `targetLabel: string`.
   - Select `reason` using exact backend values (`"INACCURATE"`, `"OFFENSIVE_UNMARKED"`, `"SPAM_OR_VANDALISM"`, `"DUPLICATE"`, `"OTHER"`) with human-readable labels (`Inaccurate`, `Unmarked offensive content`, `Spam or vandalism`, `Duplicate`, `Other`) and auto-growing `details` `<textarea>` (`field-sizing: content`, min 10 chars), submitting via `api.curation.createReport`.
   - Wire `"Report Sense"` (`targetType: "SENSE"`, `wordId: word.id_word`, `senseId: sense.id_sense`) and `"Report Word"` (`targetType: "WORD"`, `wordId: word.id_word`) in `WordOfTheDayCard.vue` (redirecting anonymous visitors to `/auth/sign-in?redirect=${route.fullPath}`).

3. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `050` for `/settings` (profile, password, ticket redemption, editor application) and dictionary `ReportContentDialog`.
- Updated `SettingsView.vue` instructions to keep `@user_name`/`email` read-only, use `setUser(...)` from `useAuth()`, and align `ReportContentDialog.vue` reason codes with `curation_service.go` (`SPAM_OR_VANDALISM`).
- Implemented `/settings`, `ReportContentDialog.vue`, and `WordOfTheDayCard.vue` wiring, passed `wails3 task check` (`0`), and verified all flows end-to-end in the live browser.
