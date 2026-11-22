# 050 — Spec: Settings Route (`/settings`), Editor Applications, Ticket Redemption & Content Reporting

- [x] `/settings` (`SettingsView.vue`, `Home / Settings` breadcrumb) replaces the placeholder with Profile & Avatar upload, Anchor Dialect (`REGIONS` full names), Password Change, Ticket Redemption (`CU04` refreshing `currentUser` role), and Editor Application (`CU02`/`RN02`).
- [x] `ReportContentDialog.vue` submits `WORD`/`SENSE`/`EXAMPLE` reports via `api.curation.createReport`, and both `"Report Sense"` and `"Report Word"` in `WordOfTheDayCard.vue` trigger it (or redirect guests to `/auth/sign-in?redirect=...`).
- [x] Zero `@bindings/palabrario/app/app` imports exist in views/components, zero `flag_emoji` or raw dialect codes are rendered, and `DESIGN.md` monochrome rules are respected.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/050-build-settings-and-learner-governance-flows/changelog.md` exists and is populated.
