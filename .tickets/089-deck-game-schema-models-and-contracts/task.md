# 089 — Deck Game & Milestone Achievements Schema, Migration, `sqlc`, Models & Contract

| Field | Value |
| :--- | :--- |
| **ID** | 089 |
| **Status** | active |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Backend Schema & Contract Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `.routing/services/mastery_service.md`
- `SCHEMA_FINAL.sql`
- `sql/migrations/003_deck_game_and_milestones.sql` (create)
- `sql/queries/mastery.sql`
- `core-service/internal/db/` (regenerated via `sqlc generate`)
- `pkg/models/studio.go`
- `core-service/internal/service/mastery_service.go` (minimal compile-compatibility sync only — full round engine & achievement evaluator live in Ticket `090`)
- `core-service/internal/service/identity_service.go` (minimal compile-compatibility sync for updated `ListUserAchievements` row shape)
- `.tickets/089-deck-game-schema-models-and-contracts/changelog.md` (create)

Must not touch:
- `app/`, `app/frontend/`, `realtime-service/`, `image-service/`, `e2e/`
- `.routing/ROUTES.md`, `.routing/PROGRESS.md`, `.routing/DESIGN.md`
- `core-service/internal/api/` (handlers & router endpoints belong to Ticket `090`)
- Any file outside the above scope
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/DOMAIN.md](../../.routing/DOMAIN.md)
- [.routing/services/mastery_service.md](../../.routing/services/mastery_service.md)
- [SCHEMA_FINAL.sql](../../SCHEMA_FINAL.sql) (especially lines 42–55, 233–243, 402–529, 612–645)
- [sql/migrations/002_add_proposed_review_state.sql](../../sql/migrations/002_add_proposed_review_state.sql) (idempotency pattern)
- [sql/queries/mastery.sql](../../sql/queries/mastery.sql)
- [sqlc.yaml](../../sqlc.yaml)
- [pkg/models/studio.go](../../pkg/models/studio.go)
- [core-service/internal/service/mastery_service.go](../../core-service/internal/service/mastery_service.go)
- [core-service/internal/service/identity_service.go](../../core-service/internal/service/identity_service.go) (lines 560–595)

## Task

1. **Extend `SCHEMA_FINAL.sql` and create idempotent `sql/migrations/003_deck_game_and_milestones.sql`:**
   - **Achievements repeatable milestones:**
     - Add columns to `achievements`:
       - `is_repeatable BOOLEAN NOT NULL DEFAULT true`
       - `milestones_json JSONB NOT NULL DEFAULT '[{"target":1,"tier":"BRONZE","xp_bonus":100}]'::jsonb`
     - Add columns to `user_achievements`:
       - `times_earned INTEGER NOT NULL DEFAULT 1 CHECK (times_earned >= 0)`
       - `progress_current INTEGER NOT NULL DEFAULT 1 CHECK (progress_current >= 0)`
       - `current_tier achievement_tier NOT NULL DEFAULT 'BRONZE'`
       - `first_earned_at TIMESTAMPTZ NOT NULL DEFAULT now()`
       - `last_earned_at TIMESTAMPTZ NOT NULL DEFAULT now()`
     - In `003_deck_game_and_milestones.sql`, use `ADD COLUMN IF NOT EXISTS` and backfill existing `user_achievements` rows (`first_earned_at = unlocked_at`, `last_earned_at = unlocked_at`, `times_earned = GREATEST(times_earned, 1)`, `progress_current = GREATEST(progress_current, 1)`).
   - **Seed 12 canonical achievements** in both `SCHEMA_FINAL.sql` and `003_deck_game_and_milestones.sql` (using `ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, badge_icon_url = EXCLUDED.badge_icon_url, xp_reward = EXCLUDED.xp_reward, tier = EXCLUDED.tier, category = EXCLUDED.category, is_repeatable = EXCLUDED.is_repeatable, milestones_json = EXCLUDED.milestones_json` so existing IDs `1`, `2`, `3` and their slugs `primeros_pasos`, `chilango_master`, `ojo_critico` stay intact without FK breakage):
     1. `(1, 'primeros_pasos', 'First Steps', 'Complete your first solo study round or lexical review.', 'badge_steps', 50, 'BRONZE', 'MASTERY', false, '[{"target":1,"tier":"BRONZE","xp_bonus":50}]')`
     2. `(2, 'chilango_master', 'Regional Specialist', 'Master senses within a single Spanish-speaking region.', 'badge_region', 100, 'BRONZE', 'DIALECT_EXPLORER', true, '[{"target":5,"tier":"BRONZE","xp_bonus":100},{"target":15,"tier":"SILVER","xp_bonus":250},{"target":40,"tier":"GOLD","xp_bonus":500},{"target":100,"tier":"DIAMOND","xp_bonus":1200}]')`
     3. `(3, 'ojo_critico', 'Arena Contender', 'Complete live multiplayer matches in the Arena.', 'badge_arena', 150, 'BRONZE', 'COMPETITION', true, '[{"target":1,"tier":"BRONZE","xp_bonus":150},{"target":5,"tier":"SILVER","xp_bonus":300},{"target":15,"tier":"GOLD","xp_bonus":600},{"target":50,"tier":"DIAMOND","xp_bonus":1500}]')`
     4. `('answer_chain_5', 'Sharp Chain', 'Hit a chain of 5 consecutive correct answers in a study round.', 'badge_chain_5', 75, 'BRONZE', 'STREAK', true, '[{"target":1,"tier":"BRONZE","xp_bonus":75},{"target":5,"tier":"SILVER","xp_bonus":175},{"target":25,"tier":"GOLD","xp_bonus":450},{"target":100,"tier":"DIAMOND","xp_bonus":1000}]')`
     5. `('answer_chain_10', 'Unbroken Run', 'Hit a chain of 10 consecutive correct answers in a study round.', 'badge_chain_10', 150, 'SILVER', 'STREAK', true, '[{"target":1,"tier":"SILVER","xp_bonus":150},{"target":5,"tier":"GOLD","xp_bonus":350},{"target":20,"tier":"PLATINUM","xp_bonus":750},{"target":50,"tier":"DIAMOND","xp_bonus":1500}]')`
     6. `('daily_streak', 'Daily Discipline', 'Maintain consecutive days of active study or Arena play.', 'badge_daily_streak', 100, 'BRONZE', 'STREAK', true, '[{"target":3,"tier":"BRONZE","xp_bonus":100},{"target":7,"tier":"SILVER","xp_bonus":250},{"target":30,"tier":"GOLD","xp_bonus":750},{"target":100,"tier":"DIAMOND","xp_bonus":2000}]')`
     7. `('sense_mastered', 'Wordsmith', 'Promote lexical senses to the MASTERED stage.', 'badge_mastery', 100, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":100},{"target":10,"tier":"SILVER","xp_bonus":250},{"target":50,"tier":"GOLD","xp_bonus":600},{"target":150,"tier":"DIAMOND","xp_bonus":1500}]')`
     8. `('clean_sweep', 'Clean Sweep', 'Complete a study round of at least 5 questions with 100% first-try accuracy.', 'badge_clean_sweep', 100, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":100},{"target":5,"tier":"SILVER","xp_bonus":250},{"target":20,"tier":"GOLD","xp_bonus":600},{"target":50,"tier":"PLATINUM","xp_bonus":1200}]')`
     9. `('redemption_arc', 'Second Wind', 'Redeem missed senses correctly before the round ends.', 'badge_redemption', 60, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":60},{"target":10,"tier":"SILVER","xp_bonus":180},{"target":30,"tier":"GOLD","xp_bonus":450},{"target":100,"tier":"PLATINUM","xp_bonus":900}]')`
     10. `('dialect_bridge', 'Dialect Bridge', 'Solve cross-regional equivalent challenges linking two Spanish varieties.', 'badge_dialect_bridge', 100, 'BRONZE', 'DIALECT_EXPLORER', true, '[{"target":1,"tier":"BRONZE","xp_bonus":100},{"target":5,"tier":"SILVER","xp_bonus":250},{"target":20,"tier":"GOLD","xp_bonus":550},{"target":50,"tier":"DIAMOND","xp_bonus":1200}]')`
     11. `('polyglot_explorer', 'Pan-Hispanic Atlas', 'Study senses spanning distinct Spanish-speaking regions.', 'badge_atlas', 100, 'BRONZE', 'DIALECT_EXPLORER', true, '[{"target":2,"tier":"BRONZE","xp_bonus":100},{"target":4,"tier":"SILVER","xp_bonus":250},{"target":6,"tier":"GOLD","xp_bonus":500},{"target":8,"tier":"DIAMOND","xp_bonus":1000}]')`
     12. `('deck_finisher', 'Deck Finisher', 'Finish complete solo study rounds.', 'badge_deck_finisher', 75, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":75},{"target":5,"tier":"SILVER","xp_bonus":200},{"target":25,"tier":"GOLD","xp_bonus":500},{"target":100,"tier":"DIAMOND","xp_bonus":1200}]')`
     - Resync `achievements_id_achievement_seq` at the end of `003_deck_game_and_milestones.sql`.
   - **Add server-authoritative solo study round tables** (`CREATE TABLE IF NOT EXISTS` in migration `003`, standard `CREATE TABLE` in `SCHEMA_FINAL.sql`):
     - `study_rounds`:
       - `id_round UUID PRIMARY KEY DEFAULT gen_random_uuid()`
       - `id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE`
       - `id_deck INTEGER REFERENCES decks(id_deck) ON DELETE SET NULL`
       - `mode VARCHAR(20) NOT NULL DEFAULT 'DUE' CHECK (mode IN ('DUE', 'PRACTICE'))`
       - `total_questions INTEGER NOT NULL CHECK (total_questions >= 1)`
       - `correct_first_try INTEGER NOT NULL DEFAULT 0`
       - `current_chain INTEGER NOT NULL DEFAULT 0`
       - `best_chain INTEGER NOT NULL DEFAULT 0`
       - `redeemed_count INTEGER NOT NULL DEFAULT 0`
       - `status VARCHAR(20) NOT NULL DEFAULT 'IN_PROGRESS' CHECK (status IN ('IN_PROGRESS', 'COMPLETED'))`
       - `started_at TIMESTAMPTZ NOT NULL DEFAULT now()`
       - `completed_at TIMESTAMPTZ`
     - `study_round_items`:
       - `id_round UUID NOT NULL REFERENCES study_rounds(id_round) ON DELETE CASCADE`
       - `item_order SMALLINT NOT NULL CHECK (item_order >= 1)`
       - `id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE`
       - `modality question_type NOT NULL`
       - `prompt TEXT NOT NULL`
       - `options_json JSONB NOT NULL DEFAULT '[]'::jsonb`
       - `correct_answer TEXT NOT NULL`
       - `accepts_typed_input BOOLEAN NOT NULL DEFAULT false`
       - `hint_text TEXT NOT NULL DEFAULT ''`
       - `explanation TEXT NOT NULL DEFAULT ''`
       - `was_due BOOLEAN NOT NULL DEFAULT true`
       - `prev_stage mastery_stage NOT NULL DEFAULT 'NEW'`
       - `prev_mastery_percentage REAL NOT NULL DEFAULT 0.0`
       - `is_answered BOOLEAN NOT NULL DEFAULT false`
       - `answered_correctly BOOLEAN NOT NULL DEFAULT false`
       - `used_hint BOOLEAN NOT NULL DEFAULT false`
       - `was_redeemed BOOLEAN NOT NULL DEFAULT false`
       - `time_spent_ms INTEGER NOT NULL DEFAULT 0`
       - `xp_awarded INTEGER NOT NULL DEFAULT 0`
       - `PRIMARY KEY (id_round, item_order)`
       - `CONSTRAINT uq_study_round_sense UNIQUE (id_round, id_sense)`
     - Indexes: `idx_study_rounds_user_status ON study_rounds(id_user, status, started_at DESC)` and `idx_study_round_items_round ON study_round_items(id_round, item_order)`.

2. **Update `pkg/models/studio.go` (Strict `snake_case`, backwards-compatible):**
   - Add `AchievementMilestone`:
     - `Target int`, `Tier string`, `XPBonus int`, `IsReached bool`
   - Extend `AchievementStatus` (preserving all existing fields):
     - `IsRepeatable bool`, `TimesEarned int`, `ProgressCurrent int`, `FirstEarnedAt *time.Time`, `LastEarnedAt *time.Time`, `Milestones []AchievementMilestone`
   - Add `RegionalEquivalentItem`:
     - `IDSense int`, `IDWord int`, `Lemma string`, `RegionCode string`, `RegionName string`, `ShortDefinition string`
   - Extend `StudyCardItem` (preserving all existing fields):
     - `ImageURL *string`, `FriendlyBlurb *string`, `Etymology *string`, `UsageFrequency string`, `IsTabooOrVulgar bool`, `RegionalEquivalents []RegionalEquivalentItem`
   - Add solo deck game DTOs:
     - `StudyRoundMode` (`StudyModeAuto = "AUTO"`, `StudyModeDue = "DUE"`, `StudyModePractice = "PRACTICE"`)
     - `StartStudyRoundRequest` (`IDDeck *int`, `Limit int`, `Mode string`)
     - `StudyRoundQuestion` (`ItemOrder int`, `IDSense int`, `Modality string`, `Prompt string`, `Options []string`, `AcceptsTypedInput bool`, `HintText string`, `WasDue bool`, `Card StudyCardItem`)
     - `StudyRoundPayload` (`IDRound string`, `DeckID *int`, `DeckTitle *string`, `Mode string`, `TotalDue int`, `Questions []StudyRoundQuestion`)
     - `SubmitRoundAnswerRequest` (`IDSense int`, `SelectedOption string`, `UsedHint bool`, `IsRedemption bool`, `TimeSpentMs int`)
     - `RoundAnswerResult` (`IDSense int`, `IsCorrect bool`, `CorrectAnswer string`, `Explanation string`, `WasRedemption bool`, `PreviousMastery *UserMastery`, `UpdatedMastery UserMastery`, `XPAwarded int`, `CurrentChain int`, `BestChain int`, `NewTotalXP int`, `NewLevel int`, `CurrentStreak int`, `Card StudyCardItem`, `NewlyUnlockedBadges []AchievementStatus`)
     - `RoundXPBreakdownItem` (`Reason string`, `Label string`, `AmountXP int`)
     - `RoundWordDelta` (`IDSense int`, `IDWord int`, `Lemma string`, `RegionName string`, `ShortDefinition string`, `PreviousStage MasteryStage`, `PreviousMasteryPercent float32`, `UpdatedStage MasteryStage`, `UpdatedMasteryPercent float32`, `NextIntervalDays int`, `FirstTryCorrect bool`, `WasRedeemed bool`, `XPAwarded int`)
     - `RoundSummaryPayload` (`IDRound string`, `DeckID *int`, `DeckTitle *string`, `Mode string`, `TotalQuestions int`, `CorrectFirstTry int`, `RedeemedCount int`, `AccuracyPercent float32`, `BestChain int`, `AvgTimeMs int`, `CurrentStreak int`, `LongestStreak int`, `TotalXPEarned int`, `NewTotalXP int`, `NewLevel int`, `XPBreakdown []RoundXPBreakdownItem`, `WordDeltas []RoundWordDelta`, `RoundAchievements []AchievementStatus`, `ClosestMilestone *AchievementStatus`)

3. **Update `sql/queries/mastery.sql` & run `sqlc generate`:**
   - Extend `GetStudySessionCardsByDeck`, `GetStudySessionCardsAll`, and `ListMasteryCardsByStage` to also select `s.image_url`, `w.friendly_blurb`, `w.etymology`, `s.usage_frequency::TEXT AS usage_frequency`, `s.is_taboo_or_vulgar`.
   - Add practice-mode card fetchers (when `due == 0` or `mode == 'PRACTICE'`):
     - `GetPracticeCardsByDeck :many` (all `APPROVED` senses in deck, ordered by due/lowest mastery/oldest reviewed first)
     - `GetPracticeCardsAll :many` (all `APPROVED` senses in user's own + saved decks, ordered similarly)
   - Add distractor & heteronym helpers:
     - `GetApprovedDeckSensePool :many` (all `APPROVED` senses in a deck with `id_sense`, `id_word`, `lemma`, `part_of_speech`, `region_code`, `region_name`, `short_definition`, `definition`, `image_url`, `usage_frequency::TEXT`, `is_taboo_or_vulgar`)
     - `GetGlobalDistractorPool :many` (fallback `APPROVED` senses excluding given IDs, limit `40`)
     - `GetRegionalEquivalentsForSenses :many` (via `concept_mappings` self-join returning sibling `APPROVED` senses sharing a `id_concept` in a different `id_region`!)
     - `GetSameLemmaOtherRegionSenses :many` (other `APPROVED` senses of the same `id_word` in a different `id_region`, for polysemous false-friend traps!)
   - Add solo round persistence queries:
     - `CreateStudyRound :one`, `GetStudyRoundByIDForUser :one`, `InsertStudyRoundItem :one`, `ListStudyRoundItems :many`, `GetStudyRoundItemBySense :one`, `UpdateStudyRoundItemAnswer :one`, `UpdateStudyRoundItemRedemption :one`, `UpdateStudyRoundProgress :one`, `CompleteStudyRoundRecord :one`, `InsertSoloQuizAttempt :exec`
   - Extend achievement queries:
     - Update `ListUserAchievements :many` to return `a.is_repeatable`, `a.milestones_json`, `coalesce(ua.times_earned, 0)::INT AS times_earned`, `coalesce(ua.progress_current, 0)::INT AS progress_current`, `coalesce(ua.current_tier::TEXT, a.tier::TEXT) AS current_tier`, `ua.first_earned_at`, `ua.last_earned_at` (keeping `is_unlocked` and `unlocked_at`).
     - Add `GetAchievementBySlug :one`, `GetUserAchievementBySlug :one`, `UpsertUserAchievementProgress :one` (atomically sets/updates `times_earned`, `progress_current`, `current_tier`, `last_earned_at`, preserving `first_earned_at` & `unlocked_at`), `CountUserMasteredSenses :one`, `CountUserDistinctRegionsStudied :one`, `GetUserTopMasteredRegionCount :one`, `CountUserCompletedStudyRounds :one`, `CountUserArenaMatchesFinished :one`.
   - Run `sqlc generate` and apply minimal compile-compatibility fixes in `mastery_service.go` and `identity_service.go` so `go test ./internal/db/... ./internal/service/...` compiles cleanly.

4. **Update `.routing/services/mastery_service.md`:**
   - Document the updated tables (`achievements`, `user_achievements`, `study_rounds`, `study_round_items`), the 12 canonical achievements, the new `StudyRound*` / `AchievementMilestone` DTOs, the new `MasteryService` methods (`StartStudyRound`, `SubmitRoundAnswer`, `CompleteStudyRound`), and the 3 new HTTP endpoints (`POST /api/v1/studio/study-rounds`, `POST /api/v1/studio/study-rounds/{roundId}/answer`, `POST /api/v1/studio/study-rounds/{roundId}/complete`).

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/089-deck-game-schema-models-and-contracts/changelog.md` summarizing schema changes, migration idempotency, DTO additions, `sqlc` queries generated, and verification results.
