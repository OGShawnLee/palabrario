# 049 — Spec: Admin Governance Console (`/admin`)

- [x] `/admin` is registered in `router/index.ts` restricted to `AccountRole.RoleAdmin` (`Home / Admin` breadcrumb).
- [x] `AdminView.vue` renders all 4 tabs (`Reports`, `Editor Requests`, `Users & Access`, `Invitation Tickets`) via `api.curation` and `api.governance` with loading, empty, and `role="alert"` error states.
- [x] `AdminUsersTab.vue` updates roles/active state and handles `409 LAST_ADMIN_PROTECTED` gracefully.
- [x] `AdminTicketsTab.vue` supports issuing single/multi-use cohort tickets, copying codes, and revoking active tickets.
- [x] Zero `@bindings/palabrario/app/app` imports exist in views/components, zero `flag_emoji` or raw dialect codes are rendered, and `DESIGN.md` monochrome rules are respected.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/049-build-admin-governance-console/changelog.md` exists and is populated.
