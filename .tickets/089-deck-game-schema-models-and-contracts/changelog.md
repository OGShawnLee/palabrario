# Ticket 089 — Changelog

## Files Created / Modified

- `SCHEMA_FINAL.sql`
  - Extended `achievements` with `is_repeatable` (`BOOLEAN NOT NULL DEFAULT true`) and `milestones_json` (`JSONB`).
  - Extended `user_achievements` with `times_earned`, `progress_current`, `current_tier`, `first_earned_at`, and `last_earned_at`.
  - Added `study_rounds` (`idx_study_rounds_user_status`) and `study_round_items` (`uq_study_round_sense`, `idx_study_round_items_round`).
  - Seeded all 12 canonical achievements (`primeros_pasos`, `chilango_master`, `ojo_critico`, `answer_chain_5`, `answer_chain_10`, `daily_streak`, `sense_mastered`, `clean_sweep`, `redemption_arc`, `dialect_bridge`, `polyglot_explorer`, `deck_finisher`) with `ON CONFLICT (slug) DO UPDATE`.
- `sql/migrations/003_deck_game_and_milestones.sql` (created)
  - Idempotent migration using `ADD COLUMN IF NOT EXISTS`, `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`, `ON CONFLICT (slug) DO UPDATE`.
  - Backfills `first_earned_at`, `last_earned_at`, `times_earned`, and `progress_current` on existing `user_achievements` rows.
  - Resyncs `achievements_id_achievement_seq` via `setval`.
- `pkg/models/studio.go`
  - Added `AchievementMilestone`, `RegionalEquivalentItem`, `StudyRoundMode` (`StudyModeAuto`, `StudyModeDue`, `StudyModePractice`), `StartStudyRoundRequest`, `StudyRoundQuestion`, `StudyRoundPayload`, `SubmitRoundAnswerRequest`, `RoundAnswerResult`, `RoundXPBreakdownItem`, `RoundWordDelta`, and `RoundSummaryPayload`.
  - Extended `AchievementStatus` and `StudyCardItem` with backwards-compatible `snake_case` JSON tags.
- `sql/queries/mastery.sql`
  - Extended `GetStudySessionCardsByDeck`, `GetStudySessionCardsAll`, and `ListMasteryCardsByStage` with `image_url`, `friendly_blurb`, `etymology`, `usage_frequency`, and `is_taboo_or_vulgar`.
  - Added `GetPracticeCardsByDeck`, `GetPracticeCardsAll`, `GetApprovedDeckSensePool`, `GetGlobalDistractorPool`, `GetRegionalEquivalentsForSenses`, `GetSameLemmaOtherRegionSenses`.
  - Added solo round persistence queries: `CreateStudyRound`, `GetStudyRoundByIDForUser`, `InsertStudyRoundItem`, `ListStudyRoundItems`, `GetStudyRoundItemBySense`, `UpdateStudyRoundItemAnswer`, `UpdateStudyRoundItemRedemption`, `UpdateStudyRoundProgress`, `CompleteStudyRoundRecord`, `InsertSoloQuizAttempt`.
  - Updated `ListUserAchievements` and added `GetAchievementBySlug`, `GetUserAchievementBySlug`, `UpsertUserAchievementProgress`, `CountUserMasteredSenses`, `CountUserDistinctRegionsStudied`, `GetUserTopMasteredRegionCount`, `CountUserCompletedStudyRounds`, `CountUserArenaMatchesFinished`.
- `core-service/internal/db/mastery.sql.go`, `core-service/internal/db/models.go`
  - Regenerated via `sqlc generate`.
- `core-service/internal/service/mastery_service.go`, `core-service/internal/service/identity_service.go`
  - Synced `StudyCardItem` and `AchievementStatus` mapping via shared `mapListUserAchievementRow` helper.
- `.routing/services/mastery_service.md`
  - Documented `study_rounds`, `study_round_items`, repeatable milestone `achievements` / `user_achievements`, 12 canonical achievements, new DTOs, `MasteryService` round methods (`StartStudyRound`, `SubmitRoundAnswer`, `CompleteStudyRound`), `/api/v1/studio/study-rounds*` endpoints, and new `sqlc` queries.

## Verification Outputs

- `sqlc generate` (repo root): exited `0` with no warnings or errors.
- `go build ./...` (`core-service/`): exited `0`.
- `go vet ./...` (`core-service/`): exited `0`.
- `go test -run TestCalculateSM2 ./internal/service/...` (`core-service/`): exited `0` (`ok palabrario/core-service/internal/service (cached) [no tests to run]`, ran `0.497s` uncached).
- `git status --short`: no unintended edits in `app/`, `app/frontend/`, `realtime-service/`, `image-service/`, `e2e/`, `.routing/ROUTES.md`, `.routing/PROGRESS.md`, `.routing/DESIGN.md`, or `core-service/internal/api/` (pre-existing dirty files in `app/frontend/bindings/` were untouched).
