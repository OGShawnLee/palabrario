# 092 — Verification Spec

Every check below must pass with exit code `0` before the Router accepts Ticket `092`.

1. **Typecheck, Unit Tests & Production Build:**
   - Inside `app/frontend/`: `bun x vue-tsc --noEmit` exits `0`.
   - Inside `app/frontend/`: `bun test` exits `0` (`0` failures).
   - Inside `app/frontend/`: `bun run build` exits `0`.

2. **Design System & Accessibility Static Audits (Zero Hits):**
   - Zero occurrences of `font-mono`, `monospace`, or `<code` in all files created/edited by Ticket `092`.
   - Zero occurrences of `flag_emoji` in all files created/edited by Ticket `092`.
   - Zero occurrences of `window.confirm`, `window.alert`, or `window.prompt` in all files created/edited by Ticket `092`.
   - Zero duplicate static `id="..."` attributes across `app/frontend/src/`.

3. **Modular Size & Route Wiring:**
   - Each newly created Vue component (`AchievementDetailDialog.vue`, `StudyQuestionStage.vue`, `StudyReviewReveal.vue`, `StudyRoundDossier.vue`, `StudyRoundView.vue`) is well-factored and under `420` LOC.
   - `app/frontend/src/router/index.ts` registers `/studio/study` (`name: "studio-study"`, `requiresAuth: true`).
   - `StudioView.vue`, `StudioDeckDetailView.vue`, and `DeckDetailView.vue` link to `/studio/study`.

4. **Scope Integrity:**
   - No edits in `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `app/frontend/src/api/`, `app/frontend/src/machines/`, `app/frontend/uno.config.ts`, `e2e/`, or `.routing/`.
   - `.tickets/092-solo-deck-game-ui/changelog.md` exists and documents all changes, line counts, and command outputs.
