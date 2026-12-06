# 089 — Verification Spec

Every check below must pass with exit code `0` (and expected counts) before the Router accepts Ticket `089`.

1. **Schema & Migration Completeness:**
   - `SCHEMA_FINAL.sql` defines `study_rounds`, `study_round_items`, `achievements.is_repeatable`, `achievements.milestones_json`, `user_achievements.times_earned`, `user_achievements.progress_current`, `user_achievements.current_tier`, `user_achievements.first_earned_at`, `user_achievements.last_earned_at`, and seeds all 12 canonical achievement slugs (`primeros_pasos`, `chilango_master`, `ojo_critico`, `answer_chain_5`, `answer_chain_10`, `daily_streak`, `sense_mastered`, `clean_sweep`, `redemption_arc`, `dialect_bridge`, `polyglot_explorer`, `deck_finisher`).
   - `sql/migrations/003_deck_game_and_milestones.sql` exists, uses idempotent DDL (`ADD COLUMN IF NOT EXISTS`, `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`, `ON CONFLICT (slug) DO UPDATE`), backfills `first_earned_at` / `last_earned_at` on existing `user_achievements`, and resyncs `achievements_id_achievement_seq`.

2. **`sqlc` Codegen Clean:**
   - Running `sqlc generate` in the repository root exits `0` with zero warnings or errors and produces matching typed Go code in `core-service/internal/db/`.

3. **Shared Models & Core Service Compilation:**
   - `pkg/models/studio.go` compiles cleanly and defines `AchievementMilestone`, `RegionalEquivalentItem`, `StartStudyRoundRequest`, `StudyRoundQuestion`, `StudyRoundPayload`, `SubmitRoundAnswerRequest`, `RoundAnswerResult`, `RoundXPBreakdownItem`, `RoundWordDelta`, `RoundSummaryPayload`, and extended `AchievementStatus` / `StudyCardItem` with strict `snake_case` JSON tags.
   - `go build ./...` inside `core-service/` exits `0`.
   - `go vet ./...` inside `core-service/` exits `0`.
   - `go test -run TestCalculateSM2 ./internal/service/...` inside `core-service/` exits `0` (existing unit tests unbroken).

4. **Contract Documentation Synced:**
   - `.routing/services/mastery_service.md` documents the new tables, DTOs, `MasteryService` round methods, and `/api/v1/studio/study-rounds*` endpoints with zero invented fields vs. `pkg/models/studio.go`.

5. **Scope Integrity:**
   - `git status --short` shows no unintended edits in `app/`, `app/frontend/`, `realtime-service/`, `image-service/`, `e2e/`, `.routing/ROUTES.md`, `.routing/PROGRESS.md`, or `.routing/DESIGN.md`.
   - `.tickets/089-deck-game-schema-models-and-contracts/changelog.md` exists and records all changed files and command outputs.
