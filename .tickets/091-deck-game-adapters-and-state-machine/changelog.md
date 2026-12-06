# 091 — Changelog

## Summary of Changes

### Modified
- `app/frontend/src/api/contract/mastery.contract.ts`: Extended `IMasteryAPI` with `startStudyRound`, `submitRoundAnswer`, and `completeStudyRound`.
- `app/frontend/src/api/live/http/mastery.http.ts`: Implemented `startStudyRound` (`POST /api/v1/studio/study-rounds`), `submitRoundAnswer` (`POST /api/v1/studio/study-rounds/{roundId}/answer`), and `completeStudyRound` (`POST /api/v1/studio/study-rounds/{roundId}/complete`) with array normalizations.
- `app/frontend/src/api/live/wails/mastery.wails.ts`: Implemented `startStudyRound`, `submitRoundAnswer`, and `completeStudyRound` delegating to `Wails.StartStudyRound`, `Wails.SubmitRoundAnswer`, and `Wails.CompleteStudyRound` with null guards and array normalizations.
- `app/frontend/src/api/mock/fixtures/user.fixture.ts`: Replaced the 4 legacy mock achievements with all 12 canonical backend achievements (`primeros_pasos`, `chilango_master`, `ojo_critico`, `answer_chain_5`, `answer_chain_10`, `daily_streak`, `sense_mastered`, `clean_sweep`, `redemption_arc`, `dialect_bridge`, `polyglot_explorer`, `deck_finisher`) with exact titles, descriptions, categories, `is_repeatable`, and `milestones`, plus `mockUnlockedCodesByUser` and `mockInitialAchievementProgressByUser`.
- `app/frontend/src/api/mock/fixtures/mastery.fixture.ts`: Hydrated `image_url`, `friendly_blurb`, `etymology`, `usage_frequency`, `is_taboo_or_vulgar`, and `regional_equivalents` (derived from shared `concept_ids` across regions) in `buildStudyCardItem` and `mockStudyCardCatalog`; updated `mockXPLedgerByUser` to canonical achievement slugs.
- `app/frontend/src/api/mock/mock.adapter.ts`: Upgraded achievement storage & hydration (`times_earned`, `progress_current`, `first_earned_at`, `last_earned_at`, `current_tier`, `milestones`) in `getPublicProfileByUsername` and `getMasteryDashboard`; updated `submitReview` to canonical slugs; implemented `startStudyRound`, `submitRoundAnswer`, and `completeStudyRound` in `MockMasteryAPI` with `AUTO`/`DUE`/`PRACTICE` modes, `RN04` private deck guard, adaptive modalities, accent-tolerant Spanish answer normalization, practice-safe SM-2, double-submit/redemption guards, milestone evaluation, and idempotent round completion with `xp_breakdown`, `word_deltas`, `round_achievements`, and `closest_milestone`.

### Created
- `app/frontend/src/machines/studyRound.machine.ts`: Pure TypeScript state machine (`studyRoundReducer`, `createInitialStudyRoundState`, `getCurrentQuestion`, `getProgressLabel`, `hasMoreQuestions`, `getRemainingMissedCount`) with zero `vue`, `vue-router`, or DOM imports.
- `app/frontend/src/machines/__tests__/studyRound.machine.spec.ts`: Unit tests covering `EMPTY`, hint activation, typed-to-choices toggle, double-submit guard, `SUBMIT_ERROR` recovery, `redemptionQueue` enqueue/execution without infinite loop, and `ROUND_DOSSIER` completion.
- `app/frontend/src/api/mock/__tests__/mastery_rounds.spec.ts`: Unit tests covering all 12 canonical achievements & milestones, `RN04` private deck guard, `AUTO` due vs `PRACTICE` fallback, accent-tolerant grading, double-submit guard, hint `Hard (2)` downgrade, practice-safe SM-2, redemption flow, and idempotent `completeStudyRound`.

## Verification Results

### 1. `bun x vue-tsc --noEmit` (in `app/frontend/`)
- **Exit Code:** `0`
- **Output:** `(no output — 0 type errors)`

### 2. `bun test` (in `app/frontend/`)
- **Exit Code:** `0`
- **Output:**
  - `73 pass`
  - `0 fail`
  - `434 expect() calls`
  - `Ran 73 tests across 10 files. [20.84s]`

### 3. `bun run build` (in `app/frontend/`)
- **Exit Code:** `0`
- **Output:**
  - `$ vite build --mode production`
  - `✓ 2611 modules transformed.`
  - `✓ built in 5.12s`
