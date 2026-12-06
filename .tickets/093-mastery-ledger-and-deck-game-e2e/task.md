# 093 — Studio Mastery & XP Ledger (`/studio/mastery`), Clickable Profile Milestones & Deck Game E2E

| Field | Value |
| :--- | :--- |
| **ID** | 093 |
| **Status** | active |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend & E2E Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `app/frontend/src/router/index.ts` (register `/studio/mastery`)
- `app/frontend/src/components/mastery/MasteryItemsTable.vue` (create)
- `app/frontend/src/components/mastery/XPLedgerList.vue` (create)
- `app/frontend/src/components/mastery/AchievementsGrid.vue` (create)
- `app/frontend/src/views/studio/StudioMasteryView.vue` (create)
- `app/frontend/src/components/profile/ProfileBadgesSection.vue` (fix `COMPETITION` / `DIALECT_EXPLORER` icons and wire clickable `AchievementDetailDialog`)
- `e2e/studio_test.go` (add `TestE2E_SoloDeckGameRoundAndMasteryLedger`)
- `.tickets/093-mastery-ledger-and-deck-game-e2e/changelog.md` (create)

Must not touch:
- `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `app/frontend/src/api/`, `app/frontend/src/machines/`, `app/frontend/uno.config.ts`
- `.routing/` (Router will sync `.routing/ROUTES.md` and `.routing/PROGRESS.md` on acceptance)
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/DESIGN.md](../../.routing/DESIGN.md)
- [.routing/services/mastery_service.md](../../.routing/services/mastery_service.md)
- [app/frontend/src/components/mastery/AchievementDetailDialog.vue](../../app/frontend/src/components/mastery/AchievementDetailDialog.vue)
- [app/frontend/src/components/profile/ProfileBadgesSection.vue](../../app/frontend/src/components/profile/ProfileBadgesSection.vue)
- [app/frontend/src/views/studio/StudyRoundView.vue](../../app/frontend/src/views/studio/StudyRoundView.vue)
- [app/frontend/src/components/studio/StudyRoundDossier.vue](../../app/frontend/src/components/studio/StudyRoundDossier.vue)
- [app/frontend/src/router/index.ts](../../app/frontend/src/router/index.ts)
- [e2e/studio_test.go](../../e2e/studio_test.go)
- [e2e/helpers_test.go](../../e2e/helpers_test.go)

## Task

1. **Register `/studio/mastery` in [router/index.ts](../../app/frontend/src/router/index.ts):**
   - Route `path: "studio/mastery"`, `name: "studio-mastery"`, `component: () => import("@/views/studio/StudioMasteryView.vue")`, `meta: { requiresAuth: true, breadcrumb: [{ label: "Studio", to: "/studio" }, { label: "Mastery & XP" }] }`.

2. **Create `app/frontend/src/components/mastery/MasteryItemsTable.vue` (`< 240` LOC):**
   - Props: `items: StudyCardItem[]`, `activeStage: string`, `isLoading: boolean`.
   - Emits: `selectStage(stage: string)` (`""` for All, `"LEARNING"`, `"REVIEWING"`, `"MASTERED"`).
   - Renders monochrome filter tabs (`role="tablist"`), loading/empty states, and a responsive editorial list/table of studied senses:
     - `lemma` linked to `/dictionary/word/${item.id_word}`, full `region_name` (`badge-side`, zero `flag_emoji` or raw codes), `short_definition`, `progress_stage` badge, sharp monochrome progress bar (`mastery_percentage%`), interval (`current_interval_days` days), easiness factor (`easiness_factor.toFixed(2)`), and next review label (`"Due now"` if `next_review_at <= now`, else formatted date) — all numbers using `tabular-nums`.

3. **Create `app/frontend/src/components/mastery/XPLedgerList.vue` (`< 160` LOC):**
   - Props: `transactions: XPTransactionItem[]`.
   - Renders an auditable monochrome list mapping all 5 canonical `xp_reason` values to clear English labels:
     - `QUIZ_CORRECT` → `"Study Review"`
     - `MATCH_WIN` → `"Arena Match Victory"`
     - `DAILY_STREAK` → `"Daily Streak Bonus"`
     - `DECK_COMPLETED` → `"Round Completed"`
     - `ACHIEVEMENT_UNLOCKED` → `"Achievement Milestone"`
   - Displays `+amount_xp XP` (`tabular-nums`) and formatted timestamp, plus a clean empty state when empty.

4. **Create `app/frontend/src/components/mastery/AchievementsGrid.vue` (`< 220` LOC):**
   - Props: `achievements: AchievementStatus[]`.
   - Emits: `inspect(achievement: AchievementStatus)`.
   - Category filter tabs: `All`, `Streak`, `Mastery`, `Dialect Explorer`, `Competition`.
   - Renders every achievement (unlocked & locked) as a semantic clickable `<button type="button">` card (`border border-light hover:border-main bg-white p-5 text-left cursor-pointer`):
     - Category Lucide icon (`Flame` for `STREAK`, `Award` for `MASTERY`, `Compass` for `DIALECT_EXPLORER`, `Trophy` for `COMPETITION`), tier badge (`badge-main` for Gold/Platinum/Diamond when unlocked, `badge-side` otherwise), `name`, `description`, milestone progress bar (`progress_current / nextTarget` or `"Max tier reached"`), `times_earned×` counter when unlocked, and `"Inspect milestones →"` cue.

5. **Create `app/frontend/src/views/studio/StudioMasteryView.vue` (`< 280` LOC):**
   - Loads `api.mastery.getMasteryDashboard()`, `api.mastery.listMasteryItems()`, and `api.mastery.listXPLedger(50)` with loading, retryable `role="alert"` error, and stage-filter reloading for `MasteryItemsTable`.
   - Swiss broadsheet layout:
     - Header: `Personal Workspace`, `Mastery & XP Ledger`, primary CTA `Start Study Round →` (`/studio/study`), secondary `← Back to Studio` (`/studio`).
     - 4-column hairline KPI strip (`Words Studied`, `Due Today`, `Global Retention %`, `Daily Streak` / `Best Streak`) + Level progress bar (`Level N` · `total_xp` total XP · `total_xp % 1000 / 1000 XP to Level N+1`).
     - Sharp segmented stage bar (`Learning`, `Reviewing`, `Mastered` counts).
     - Sections `01 / Achievements & Milestones` (`AchievementsGrid`), `02 / Vocabulary Mastery Ledger` (`MasteryItemsTable`), and `03 / Auditable XP Ledger` (`XPLedgerList`).
     - Mounts `<AchievementDetailDialog v-model:open="isAchievementOpen" :achievement="selectedAchievement" />`.

6. **Upgrade [ProfileBadgesSection.vue](../../app/frontend/src/components/profile/ProfileBadgesSection.vue):**
   - Fix `categoryIcon` to handle `STREAK` → `Flame`, `COMPETITION` (and fallback `"ARENA"`) → `Trophy`, `DIALECT_EXPLORER` → `Compass`, `MASTERY` → `Award`.
   - Make each unlocked badge clickable (`<button type="button">` wrapping the card or clicking the card) to open `<AchievementDetailDialog>` directly on `/u/:username`, displaying `times_earned×` when `> 1`.

7. **Add `TestE2E_SoloDeckGameRoundAndMasteryLedger` in [e2e/studio_test.go](../../e2e/studio_test.go):**
   - Signs in as learner, opens `/studio`, confirms `Start Study Round` and `Mastery & XP` links render.
   - Opens `/decks`, opens a deck detail page, clicks `Play Deck Round`, lands on `/studio/study?deckId=...` (and asserts breadcrumb rooted at `Studio`).
   - Plays through the entire round (loops up to 25 steps safely: if typed input `#study-typed-answer` is visible, clicks `Switch to 4 choices` or submits text; triggers `Show Hint` once on the first question; clicks the first available option button in the question stage; waits for Editorial Dossier review reveal; clicks `Continue` or `Finish Round & View Dossier` until the Round Dossier appears).
   - On the Round Dossier: asserts `Accuracy`, `Best Chain`, and `Words in This Round` (or `Mastery Delta`) appear; clicks an achievement or closest-milestone card to open `[role="dialog"]` (`Achievement Dossier` containing `Times Earned` and `Milestones`), closes it via `aria-label="Close"`.
   - Clicks `Open Mastery & XP Ledger` → verifies `/studio/mastery`, breadcrumb rooted at `Studio`, `Achievements & Milestones`, `Auditable XP Ledger`, and opens an achievement card to confirm `[role="dialog"]` renders `Times Earned`.
   - Verify `go vet ./...` in `e2e/` exits `0`.

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/093-mastery-ledger-and-deck-game-e2e/changelog.md` recording all files created/modified, route metadata for Router sync, component line counts, and exact verification outputs.
