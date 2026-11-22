# 049 — Build Admin Governance Console (`/admin`)

| Field | Value |
| :--- | :--- |
| **ID** | 049 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 3 of 5 for the Editor, Admin & Settings suite (`047`–`051`; depends on `047` and `048`). Builds the `ADMIN`-only governance console (`/admin`) covering Content Report Moderation (`CU09`), Editor Promotion Requests (`CU02`/`CU03`), User Role & Suspension Management (`LAST_ADMIN_PROTECTED`), and Institutional Invitation Ticket Issuance/Revocation (`CU04`, `RN08`).

## Scope

May create or edit:
- `app/frontend/src/router/index.ts` (register `/admin` with `requiresAuth: true` and `allowedRoles: [AccountRole.RoleAdmin]`)
- `app/frontend/src/views/AdminView.vue` (create: 4-tab Admin Governance Console)
- `app/frontend/src/components/admin/AdminReportsTab.vue` (create: `ContentReport[]` queue + resolve modal/inline panel)
- `app/frontend/src/components/admin/AdminEditorRequestsTab.vue` (create: `EditorRequest[]` queue + approve/reject resolution)
- `app/frontend/src/components/admin/AdminUsersTab.vue` (create: searchable/filterable user access table with `LAST_ADMIN_PROTECTED` error handling)
- `app/frontend/src/components/admin/AdminTicketsTab.vue` (create: issue single/multi-use `InvitationTicket`, copy code, revoke active tickets)
- `.tickets/049-build-admin-governance-console/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/api/`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/governance_service.md](../../.routing/services/governance_service.md) and [.routing/services/curation_service.md](../../.routing/services/curation_service.md).
- [app/frontend/src/data/regions.ts](../../app/frontend/src/data/regions.ts), [app/frontend/src/components/ui/AppDialog.vue](../../app/frontend/src/components/ui/AppDialog.vue).

## Task

1. **Register `/admin` in [router/index.ts](../../app/frontend/src/router/index.ts):**
   - Route name `admin`, `meta: { requiresAuth: true, allowedRoles: [AccountRole.RoleAdmin], breadcrumb: [{ label: "Home", to: "/" }, { label: "Admin" }] }`.

2. **Build `AdminView.vue` & 4 Soft-Card Governance Tabs (`border-light` / `divide-light`):**
   - **Label & Input Hygiene (`DESIGN.md`):** Use natural Title/Sentence case labels on all tabs, badges, statuses, reasons, and roles (`Pending`, `Approved`, `Rejected`, `Hidden`, `Amended`, `Dismissed`, `Learner`, `Editor`, `Admin`, `Inaccurate`, `Unmarked offensive content`, `Spam or vandalism`) — never render literal ALL-CAPS enum codes (`RESOLVED_HIDDEN`, `OFFENSIVE_UNMARKED`, `PENDING`, `ADMIN`) directly in UI chrome. Use `field-sizing: content` on multi-line resolution/review notes `<textarea>` fields.
   - **`AdminReportsTab.vue` (`CU09`):** Status filter (`PENDING`, `RESOLVED_HIDDEN`, `RESOLVED_AMENDED`, `DISMISSED`, `All`) via `api.curation.listReports`. Shows `target_type`, `target_preview`, `reason`, `details`, `@reporter_user_name`, and for `PENDING` items lets admin pick `RESOLVED_HIDDEN`, `RESOLVED_AMENDED`, or `DISMISSED` with optional `resolution_notes` (`api.curation.resolveReport`).
   - **`AdminEditorRequestsTab.vue` (`CU02`/`CU03`):** Status filter (`PENDING`, `APPROVED`, `REJECTED`, `All`) via `api.governance.listEditorRequests`. Shows `@user_name`, `user_email`, `institution_name`, `justification`, `credentials_url` link/preview, and `Approve` / `Reject` actions with `review_notes` (`api.governance.resolveEditorRequest`).
   - **`AdminUsersTab.vue` (`CU03`):** Search input (`q`) + role filter (`All`, `LEARNER`, `EDITOR`, `ADMIN`) via `api.governance.listUsers`. Displays `@user_name`, full name, mapped region (`REGIONS`), role selector (`Learner` / `Editor` / `Admin`), and explicit `Suspend` (`{ is_active: false }`) / `Reactivate` (`{ is_active: true }`) buttons (`api.governance.updateUserRoleOrStatus`), surfacing `409 LAST_ADMIN_PROTECTED` or self-lock errors in `role="alert"`. Note: `UserProfile` does not include an `is_active` field, so do not read `user.is_active` directly.
   - **`AdminTicketsTab.vue` (`CU04`, `RN08`):** Active-only toggle via `api.governance.listInvitationTickets`, `"Issue Ticket"` dialog (`CreateTicketRequest`: optional custom code, `granted_role` `LEARNER` | `EDITOR`, `institution_name`, `max_uses`, optional `expires_at`), copy-code button, and `"Revoke"` (`api.governance.revokeInvitationTicket`) with confirmation.

3. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `049` for the `/admin` governance console.
- Updated `AdminUsersTab.vue` instructions to avoid reading `user.is_active` (absent on `UserProfile`).
- Implemented `/admin` (`router/index.ts`, `AdminView.vue`, `AdminReportsTab.vue`, `AdminEditorRequestsTab.vue`, `AdminUsersTab.vue`, `AdminTicketsTab.vue`), passed `wails3 task check` (`0`), and verified all tabs and role guards end-to-end in the live browser.
