# 040 — Spec: Build Studio Mastery, Vocabulary Stages & XP Ledger (`/studio/mastery`)

- [ ] `app/frontend/src/router/index.ts` registers `/studio/mastery` (`name: "studio-mastery"`) with `meta.requiresAuth: true` and `Home / Studio / Mastery & XP` breadcrumb.
- [ ] `MasteryItemsTable.vue` filters `api.mastery.listMasteryItems(stage)` across `ALL`/`NEW`/`LEARNING`/`REVIEWING`/`MASTERED`, links lemmas to `/dictionary/word/:id`, and renders full `region_name` without `flag_emoji` or dialect codes.
- [ ] `XPLedgerList.vue` loads `api.mastery.listXPLedger(50)` and maps all 5 `XPReason*` constants to readable English labels.
- [ ] `AchievementsGrid.vue` displays both unlocked and locked `AchievementStatus` items with monochrome tier tags and unlock dates.
- [ ] `StudioMasteryView.vue` handles loading, error (`role="alert"` + Retry), and empty states cleanly.
- [ ] Zero `flag_emoji`, dialect codes, or `@bindings/palabrario/app/app` imports appear in the new components.
- [ ] `wails3 task check` (from `app/`) exits with code `0`.
- [ ] `git status --short` shows only files within the declared `Scope`.
- [ ] No unauthorized `git commit`, `git push`, or `git merge` was run.
