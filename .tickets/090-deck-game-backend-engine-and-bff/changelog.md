# Ticket 090 — Changelog

## Files Created
- `core-service/internal/service/achievement_evaluator.go` — `EvaluateMilestoneProgress`, `FindClosestMilestone`, `recordAchievementProgress`, and `hydrateLiveAchievementProgress`.
- `core-service/internal/service/mastery_round_engine.go` — `NormalizeSpanishAnswer`, `BuildStudyQuestion`, `DeriveSM2Quality`, and `ApplyPracticeSafeSM2`.
- `core-service/internal/service/mastery_round_engine_test.go` — Unit tests for Spanish normalization, all 4 stage modalities + small-deck fallback, SM-2 quality derivation, practice-safe SM-2, milestone crossing idempotency, and closest milestone selection.
- `.tickets/090-deck-game-backend-engine-and-bff/changelog.md` — This changelog.

## Files Modified
- `core-service/internal/service/mastery_service.go` — Extended `MasteryService` with `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound`; replaced hardcoded achievement ID `1` in `SubmitReview` with milestone evaluation; hydrated live progress on locked cumulative badges in `GetMasteryDashboard`.
- `core-service/internal/service/arena_catalog_service.go` — Wired repeatable `ojo_critico` milestone evaluation into `ConsolidateMatch`.
- `core-service/internal/api/handlers/mastery_handler.go` — Added `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound` HTTP handlers using `response.ErrorWithCode` and `service.HTTPStatusCodeAndMessage`.
- `core-service/internal/api/router.go` — Registered `POST /study-rounds`, `POST /study-rounds/{roundId}/answer`, and `POST /study-rounds/{roundId}/complete` under `/api/v1/studio` (`RequireAuth`).
- `app/app_studio.go` — Added `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound` Wails BFF methods.
- `app/app_studio_test.go` — Added `TestStudyRoundBFFMethods` HTTP mock test.
- `app/frontend/bindings/` — Regenerated TypeScript bindings via `wails3 task bindings`.

## Verification Outputs

1. **`core-service` Build & Vet:**
   - `cd core-service; go build ./...` → exit code `0`.
   - `cd core-service; go vet ./...` → exit code `0`.

2. **`core-service` Unit Tests (`-race`):**
   - `cd core-service; go test -race -v ./internal/service/... -run "TestMasteryService_CalculateSM2_MathematicalPrecision|TestNormalizeSpanishAnswer|TestBuildStudyQuestion_AllStagesAndFallbacks|TestDeriveSM2Quality|TestApplyPracticeSafeSM2|TestEvaluateMilestoneProgress_And_FindClosestMilestone"` → exit code `0` (`ok palabrario/core-service/internal/service 4.289s`).
   - Note: Full `./internal/service/...` and `./internal/api/...` DB-backed integration tests require the `postgres-test` container on `:5433` (`task test:up`), which was not running in this environment (`connectex: No connection could be made because the target machine actively refused it`).

3. **Wails BFF & Generated Bindings:**
   - `cd app; go test -race -v ./...` → exit code `0` (`ok palabrario/app 3.861s`, including `TestStudyRoundBFFMethods`).
   - `cd app; wails3 task bindings` → exit code `0` (`Processed: 264 Packages, 1 Service, 103 Methods, 6 Enums, 85 Models, 0 Events in 6.4068558s`).
   - Verified `app/frontend/bindings/palabrario/app/app.ts` exports `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound`.
   - Verified `app/frontend/bindings/palabrario/pkg/models/models.ts` exports `export class AchievementMilestone`, `export class RoundAnswerResult`, `export class RoundSummaryPayload`, and `export class StudyRoundPayload`.

4. **Frontend Typecheck:**
   - `cd app/frontend; bun x vue-tsc --noEmit` → exit code `0` (note: `bun run --cwd app/frontend typecheck` failed with `Script not found "typecheck"`, so `bun x vue-tsc --noEmit` was used directly).
