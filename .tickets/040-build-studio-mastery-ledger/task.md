# 040 — Build Studio Mastery, Vocabulary Stages & XP Ledger (`/studio/mastery`) [DEFERRED]

| Field | Value |
| :--- | :--- |
| **ID** | 040 |
| **Status** | deferred |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Deferral Note (2026-11-16):**
> Intentionally deferred by the user before Studio UI build (`036`–`042`). Mastery stages and ledger UI will follow the redesigned spaced-repetition algorithm alongside `039`. Backend/contract/mock parity from `035` remains intact.
>
> **Specification Note:**
> Deferred ticket (depends on `036` + future spaced-repetition redesign). Implements `/studio/mastery` (`CU13`, `RN09`, `RN11`) with stage-filtered vocabulary progress (`listMasteryItems`), the auditable XP ledger (`listXPLedger`), and the full achievement showcase (`AchievementStatus[]`).

## Scope

May create or edit:
- `app/frontend/src/router/index.ts`
- `app/frontend/src/views/studio/StudioMasteryView.vue` (create)
- `app/frontend/src/components/studio/MasteryItemsTable.vue` (create)
- `app/frontend/src/components/studio/XPLedgerList.vue` (create)
- `app/frontend/src/components/studio/AchievementsGrid.vue` (create)
- `.tickets/040-build-studio-mastery-ledger/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/api/`
- Any file outside the above scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md).
- [.routing/services/mastery_service.md](../../.routing/services/mastery_service.md) (`MasteryDashboard`, `StudyCardItem`, `UserMastery`, `XPTransactionItem`, `AchievementStatus`).
- [app/frontend/src/components/profile/ProfileBadgesSection.vue](../../app/frontend/src/components/profile/ProfileBadgesSection.vue) (monochrome badge tier conventions).
- [app/frontend/src/api/contract/mastery.contract.ts](../../app/frontend/src/api/contract/mastery.contract.ts).

## Task

1. **Register `/studio/mastery` in [router/index.ts](../../app/frontend/src/router/index.ts):**
   - Route name `studio-mastery`, `meta: { requiresAuth: true, breadcrumb: [{ label: "Home", to: "/" }, { label: "Studio", to: "/studio" }, { label: "Mastery & XP" }] }`, component `StudioMasteryView.vue`.

2. **Create `MasteryItemsTable.vue`:**
   - Tabs/filters for `All`, `NEW`, `LEARNING`, `REVIEWING`, `MASTERED` (fetching via `api.mastery.listMasteryItems(stage)`).
   - Displays `lemma` (linked to `/dictionary/word/${item.id_word}`), `region_name` (`badge-side`, never `flag_emoji` or codes), `short_definition`, `progress_stage`, `mastery_percentage`, `current_interval_days`, `easiness_factor`, and `next_review_at` (formatted cleanly, showing `"Due now"` when `next_review_at <= now`).

3. **Create `XPLedgerList.vue`:**
   - Renders `XPTransactionItem[]` from `api.mastery.listXPLedger(50)` with human-readable English labels for all 5 canonical reasons:
     - `QUIZ_CORRECT` → `"SM-2 Review"`
     - `MATCH_WIN` → `"Arena Match Victory"`
     - `DAILY_STREAK` → `"Daily Streak Bonus"`
     - `DECK_COMPLETED` → `"Deck Completed"`
     - `ACHIEVEMENT_UNLOCKED` → `"Achievement Unlocked"`
   - Displays `+amount_xp XP` (`tabular-nums`) and formatted timestamp.

4. **Create `AchievementsGrid.vue`:**
   - Renders all `AchievementStatus[]` entries (both unlocked and locked) using monochrome tier tags (`BRONZE`, `SILVER`, `GOLD`, `PLATINUM`, `DIAMOND`), `name`, `description`, `xp_reward`, and `unlocked_at` date when unlocked.

5. **Create `StudioMasteryView.vue` (`/studio/mastery`):**
   - Loads `getMasteryDashboard()`, `listMasteryItems()`, and `listXPLedger(50)` with loading, retryable `role="alert"` error, and empty states.
   - Displays stage breakdown bar/metrics (`count_new`, `count_learning`, `count_reviewing`, `count_mastered`), global retention %, level & XP progress to next level (`1000` XP per level), and integrates `MasteryItemsTable`, `XPLedgerList`, and `AchievementsGrid`.

6. **Verify:**
   - Run `wails3 task check` in `app/` and confirm exit code `0`.

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/040-build-studio-mastery-ledger/changelog.md` recording components created, XP reason mapping, and `wails3 task check` output.
