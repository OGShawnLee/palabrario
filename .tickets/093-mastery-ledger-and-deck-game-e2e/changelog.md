# 093 — Changelog

## Summary of Changes

Implemented the Studio Mastery & XP Ledger (`/studio/mastery`), upgraded `ProfileBadgesSection.vue` with `COMPETITION`/`DIALECT_EXPLORER` Lucide icons and clickable `AchievementDetailDialog` inspection, and added the `TestE2E_SoloDeckGameRoundAndMasteryLedger` chromedp E2E test.

### Files Created
- `app/frontend/src/components/mastery/MasteryItemsTable.vue` (145 LOC) — Monochrome SM-2 mastery ledger table with stage filter tabs (`All`, `Learning`, `Reviewing`, `Mastered`), full region names (`badge-side`), progress bar, interval, SM-2 easiness factor (`tabular-nums`), and next review label.
- `app/frontend/src/components/mastery/XPLedgerList.vue` (54 LOC) — Auditable XP transaction ledger mapping all 5 canonical `xp_reason` values (`QUIZ_CORRECT`, `MATCH_WIN`, `DAILY_STREAK`, `DECK_COMPLETED`, `ACHIEVEMENT_UNLOCKED`) to English labels with `+amount_xp XP` (`tabular-nums`) and formatted timestamps.
- `app/frontend/src/components/mastery/AchievementsGrid.vue` (163 LOC) — Category-filterable (`All`, `Streak`, `Mastery`, `Dialect Explorer`, `Competition`) monochrome grid of semantic `<button type="button">` achievement cards with Lucide category icons, tier badges, milestone progress bars, `times_earned×` counters, and `"Inspect milestones →"` cue.
- `app/frontend/src/views/studio/StudioMasteryView.vue` (260 LOC) — Studio Mastery & XP Ledger view loading `getMasteryDashboard()`, `listMasteryItems()`, and `listXPLedger(50)` with loading/retryable `role="alert"` error states, 4-column KPI strip, level progress bar, segmented stage distribution bar, sections `01`–`03`, and `AchievementDetailDialog`.
- `.tickets/093-mastery-ledger-and-deck-game-e2e/changelog.md` — This changelog.

### Files Modified
- `app/frontend/src/router/index.ts` (235 LOC) — Registered `/studio/mastery` (`name: "studio-mastery"`, `requiresAuth: true`, breadcrumb `[{ label: "Studio", to: "/studio" }, { label: "Mastery & XP" }]`).
- `app/frontend/src/components/profile/ProfileBadgesSection.vue` (90 LOC) — Mapped `STREAK` → `Flame`, `COMPETITION` / `ARENA` → `Trophy`, `DIALECT_EXPLORER` → `Compass`, `MASTERY` → `Award`; converted unlocked badge cards to semantic `<button type="button">` elements opening `AchievementDetailDialog` and showing `times_earned×` when `> 1`.
- `e2e/studio_test.go` (413 LOC) — Added `TestE2E_SoloDeckGameRoundAndMasteryLedger` covering `/studio` links, `/decks/:id` → `Play Deck Round` → `/studio/study?deckId=...` full round play-through with hint & answer selection, Round Dossier & `Achievement Dossier` inspection, and `/studio/mastery` ledger + achievement modal verification.

## Route Metadata for Router Sync
- Path: `/studio/mastery`
- Name: `studio-mastery`
- Component: `app/frontend/src/views/studio/StudioMasteryView.vue`
- Meta: `requiresAuth: true`, `breadcrumb: [{ label: "Studio", to: "/studio" }, { label: "Mastery & XP" }]`

## Verification Outputs

1. **Frontend Typecheck, Unit Tests & Production Build (`app/frontend/`):**
   - `bun x vue-tsc --noEmit`: exited `0` (`vue-tsc=True`)
   - `bun test`: exited `0` — `73 pass`, `0 fail`, `434 expect() calls` across 10 files (`20.18s`)
   - `bun run build`: exited `0` — `vite v8.3.5 building client environment for production... ✓ 2630 modules transformed. ✓ built in 5.64s`

2. **Design System & Accessibility Static Audits:**
   - Forbidden pattern scan (`font-mono`, `monospace`, `<code`, `flag_emoji`, `window.confirm`, `window.alert`, `window.prompt`) across all 7 created/edited files: `ZERO HITS`
   - Component LOC limits (`< 350` LOC):
     - `MasteryItemsTable.vue`: 145 LOC
     - `XPLedgerList.vue`: 54 LOC
     - `AchievementsGrid.vue`: 163 LOC
     - `StudioMasteryView.vue`: 260 LOC

3. **E2E Compilation & Vet (`e2e/`, `GOWORK=off`):**
   - `go vet ./...`: exited `0` (`vet=0`)
   - `go test -c ./...`: exited `0` (`compile=0`); generated `e2e.test.exe` removed after verification.
