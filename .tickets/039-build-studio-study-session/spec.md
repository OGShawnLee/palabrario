# 039 — Spec: Build SM-2 Study Session Runner (`/studio/study`)

- [ ] `app/frontend/src/router/index.ts` registers `/studio/study` (`name: "studio-study"`) with `meta.requiresAuth: true` and `Home / Studio / Study Session` breadcrumb.
- [ ] `StudyFlashcard.vue` renders full `region_name` (`badge-side`), `lemma`, `part_of_speech`, reveal toggle, `short_definition`/`definition`/`cultural_note`/`examples`, and the 4 SM-2 rating options (`1..4`) with double-submit disabled lock.
- [ ] `StudySessionView.vue` reads optional `deckId` query param, calls `api.mastery.getStudySession`, tracks `time_spent_ms`, calls `api.mastery.submitReview`, handles empty queues + errors, cleans up `Space` / `1..4` keyboard listeners on unmount, and updates `useAuth().currentUser` XP/level/streak.
- [ ] `StudySessionSummary.vue` summarizes cards reviewed, XP earned, streak, and `newly_unlocked_badges`.
- [ ] Zero `flag_emoji`, dialect codes, or `@bindings/palabrario/app/app` imports appear in the new components.
- [ ] `wails3 task check` (from `app/`) exits with code `0`.
- [ ] `git status --short` shows only files within the declared `Scope`.
- [ ] No unauthorized `git commit`, `git push`, or `git merge` was run.
