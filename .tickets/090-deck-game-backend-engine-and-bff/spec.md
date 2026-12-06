# 090 — Verification Spec

Every check below must pass with exit code `0` before the Router accepts Ticket `090`.

1. **Core Service Build, Vet & Race Tests:**
   - Inside `core-service/`: `go build ./...` exits `0`.
   - Inside `core-service/`: `go vet ./...` exits `0`.
   - Inside `core-service/`: `go test -race -v ./internal/service/...` runs and passes all unit tests (including `TestMasteryService_CalculateSM2_MathematicalPrecision` and all new `mastery_round_engine_test.go` tests: normalization, all 4 stage modalities + small-deck fallback, practice-safe SM-2 non-inflation, milestone crossing idempotency, closest milestone).
   - Inside `core-service/`: `go test -race ./internal/api/...` exits `0`.

2. **Router & Handler Wiring:**
   - `core-service/internal/api/router.go` registers `POST /study-rounds`, `POST /study-rounds/{roundId}/answer`, and `POST /study-rounds/{roundId}/complete` inside `/api/v1/studio` with `RequireAuth`.
   - `core-service/internal/api/handlers/mastery_handler.go` implements `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound`.

3. **Wails BFF & Generated Bindings:**
   - `app/app_studio.go` exposes `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound`.
   - `app/app_studio_test.go` includes unit tests for the 3 new BFF methods and `go test -race ./...` inside `app/` exits `0`.
   - `wails3 task bindings` in `app/` exits `0` and `app/frontend/bindings/palabrario/app/app.ts` exports `StartStudyRound`, `SubmitRoundAnswer`, `CompleteStudyRound`, while `app/frontend/bindings/palabrario/pkg/models/models.ts` exports classes (NOT `export type`) for `StudyRoundPayload`, `RoundAnswerResult`, `RoundSummaryPayload`, and `AchievementMilestone`.

4. **Frontend Typecheck Still Green:**
   - `bun run --cwd app/frontend typecheck` (or `vue-tsc --noEmit`) exits `0` with the newly generated Wails bindings (confirming backwards compatibility with existing frontend files).

5. **Scope Integrity:**
   - No edits in `app/frontend/src/`, `SCHEMA_FINAL.sql`, `sql/`, `realtime-service/`, `image-service/`, `e2e/`, `.routing/ROUTES.md`, `.routing/PROGRESS.md`, or `.routing/DESIGN.md`.
   - `.tickets/090-deck-game-backend-engine-and-bff/changelog.md` exists and documents all changes and outputs.
