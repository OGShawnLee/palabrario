# 090 — Polycentric Deck Game Backend Engine, Milestone Evaluator, Handlers, Wails BFF & Go Tests

| Field | Value |
| :--- | :--- |
| **ID** | 090 |
| **Status** | active |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Backend & BFF Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `core-service/internal/service/mastery_service.go`
- `core-service/internal/service/mastery_round_engine.go` (create)
- `core-service/internal/service/achievement_evaluator.go` (create)
- `core-service/internal/service/mastery_round_engine_test.go` (create)
- `core-service/internal/service/arena_catalog_service.go` (wire repeatable `ojo_critico` milestone evaluation into `ConsolidateMatch`)
- `core-service/internal/api/handlers/mastery_handler.go`
- `core-service/internal/api/router.go`
- `app/app_studio.go`
- `app/app_studio_test.go`
- `app/frontend/bindings/` (regenerated via `wails3 task bindings` in `app/`)
- `.tickets/090-deck-game-backend-engine-and-bff/changelog.md` (create)

Must not touch:
- `SCHEMA_FINAL.sql`, `sql/`, `pkg/models/` (unless a tiny compile bug is found — do not invent new JSON fields)
- `app/frontend/src/` (adapters, state machine, and Vue components belong to Tickets `091`–`093`)
- `realtime-service/`, `image-service/`, `e2e/`
- `.routing/ROUTES.md`, `.routing/PROGRESS.md`, `.routing/DESIGN.md`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/DOMAIN.md](../../.routing/DOMAIN.md)
- [.routing/services/mastery_service.md](../../.routing/services/mastery_service.md)
- [pkg/models/studio.go](../../pkg/models/studio.go)
- [sql/queries/mastery.sql](../../sql/queries/mastery.sql)
- [core-service/internal/db/mastery.sql.go](../../core-service/internal/db/mastery.sql.go)
- [core-service/internal/service/mastery_service.go](../../core-service/internal/service/mastery_service.go)
- [core-service/internal/service/arena_catalog_service.go](../../core-service/internal/service/arena_catalog_service.go) (lines 136–319 for distractor/visual pool conventions, lines 585–680 for consolidation)
- [core-service/internal/api/handlers/mastery_handler.go](../../core-service/internal/api/handlers/mastery_handler.go)
- [core-service/internal/api/router.go](../../core-service/internal/api/router.go)
- [app/app_studio.go](../../app/app_studio.go)
- [app/app_studio_test.go](../../app/app_studio_test.go)

## Task

1. **Create `core-service/internal/service/achievement_evaluator.go`:**
   - Pure helper `EvaluateMilestoneProgress(milestones []models.AchievementMilestone, prevProgress int, newProgress int, isRepeatable bool) (crossed []models.AchievementMilestone, currentTier string, totalBonusXP int)` that:
     - Parses/evaluates sorted milestone thresholds (`target`, `tier`, `xp_bonus`).
     - Computes `crossed` milestones where `prevProgress < m.Target && newProgress >= m.Target` so XP is NEVER double-granted on retries.
     - Returns the highest reached `currentTier` (defaulting to the first milestone's tier).
   - Pure helper `FindClosestMilestone(achievements []models.AchievementStatus) *models.AchievementStatus` selecting the single achievement with an unreached next milestone that has the highest completion ratio (`progress_current / nextTarget`), preferring achievements with `progress_current > 0`.
   - Transactional helper `recordAchievementProgress(ctx, txQueries, userUUID, slug, newProgress, incrementTimesEarnedBy int) (*models.AchievementStatus, int, error)`:
     - Reads current `GetUserAchievementBySlug`.
     - Computes `nextTimesEarned` (increments by `incrementTimesEarnedBy`, or sets to `newProgress` for cumulative counters when `newProgress > prev`).
     - Only upserts `user_achievements` once `newProgress >= firstMilestoneTarget` (or if already unlocked and `newProgress > prevProgress` or `incrementTimesEarnedBy > 0`), so locked achievements stay `is_unlocked = false` until their first milestone target is met!
     - Wait: for progress display on locked achievements (`e.g. 2 / 3 days` on `daily_streak` or `3 / 5 mastered` on `chilango_master`), compute dynamic live progress in `GetMasteryDashboard` / `CompleteStudyRound` for cumulative badges (`daily_streak`, `sense_mastered`, `chilango_master`, `polyglot_explorer`, `deck_finisher`, `ojo_critico`) when not yet unlocked so the UI can show real progress toward Bronze without falsely marking `is_unlocked = true`!
     - Whenever one or more milestones are newly crossed, inserts an `xp_transactions` row with `reason = ACHIEVEMENT_UNLOCKED`, `metadata_id = "achievement:<slug>:<tier>"`, and updates `users` XP via `AddUserXPAndUpdateStreak`.
   - Wire `recordAchievementProgress` for `ojo_critico` inside `ArenaCatalogService.ConsolidateMatch` (using `CountUserArenaMatchesFinished`) and replace the hardcoded achievement ID `1` in `MasteryService.SubmitReview` with real `primeros_pasos` / `sense_mastered` / `daily_streak` / `polyglot_explorer` / `chilango_master` evaluation.

2. **Create `core-service/internal/service/mastery_round_engine.go`:**
   - Pure helper `NormalizeSpanishAnswer(raw string) string`: trims, lowercases, collapses inner whitespace, strips acute/diaeresis/grave/circumflex accents (`áàäâ→a`, `éèëê→e`, `íìïî→i`, `óòöô→o`, `úùüû→u`) while preserving `ñ`.
   - Pure helper `BuildStudyQuestion(card models.StudyCardItem, deckPool []DistractorCandidate, globalPool []DistractorCandidate, sameLemmaTraps []SameLemmaTrap, visualPool []string) BuiltStudyQuestion`:
     - Selects modality deterministically from `card.CurrentMastery.ProgressStage`:
       - `NEW`: `WORD_TO_IMAGE` if `card.ImageURL != nil && *card.ImageURL != "" && len(visualPool) >= 4`, else `WORD_TO_DEFINITION` (injecting up to 1 same-lemma other-region false-friend trap distractor first!).
       - `LEARNING`: `SENTENCE_COMPLETION` if any `card.Examples` sentence contains `card.Lemma` (case/accent-insensitive word match; mask occurrence with `_____`), else `DEFINITION_TO_WORD`.
       - `REVIEWING`: `REGIONAL_EQUIVALENT` if `len(card.RegionalEquivalents) > 0` (prompt: `"In <card.RegionName>, «<card.Lemma>» means \"<card.ShortDefinition>\". How is it called in <eq.RegionName>?"`, correct answer = `eq.Lemma`), else `SENTENCE_COMPLETION`, else `DEFINITION_TO_WORD`.
       - `MASTERED`: `DEFINITION_TO_WORD` with `AcceptsTypedInput = true` (4 lemma choices still populated so mobile users can tap "Switch to choices").
     - Pulls up to 3 unique distractors excluding `correct_answer`, prioritizing `deckPool` then `globalPool`, never panicking even when total distractors `< 3`.
     - Generates a spoiler-free `HintText` (first letter + character count + region for lemma answers; region + part of speech + usage frequency/snippet for definition/image answers).
     - Generates clear English `Explanation` incorporating `lemma`, `region_name`, `part_of_speech`, and `short_definition`.
   - Pure helper `DeriveSM2Quality(isCorrect bool, usedHint bool, timeSpentMs int) int`:
     - `!isCorrect` → `1` (`Again`)
     - `usedHint` → `2` (`Hard`)
     - `timeSpentMs > 0 && timeSpentMs <= 6000` → `4` (`Easy`)
     - otherwise → `3` (`Good`)
   - Pure helper `ApplyPracticeSafeSM2(prev *models.UserMastery, qualityRating int, wasDue bool, now time.Time) (models.UserMastery, int)`:
     - When `wasDue` or `qualityRating == 1` (missed): delegates directly to `CalculateSM2(prev, qualityRating, now)` (practice XP stays `10` if `!wasDue && qualityRating >= 2`, `5` if missed).
     - When `!wasDue && qualityRating >= 2`: increments `TimesReviewed`, updates `LastReviewedAt = now`, preserves existing `ProgressStage`, `MasteryPercentage`, `ConsecutiveCorrect`, `EasinessFactor`, `CurrentIntervalDays`, and `NextReviewAt` (no premature SM-2 interval inflation!), and returns `10` practice XP.

3. **Implement `StartStudyRound`, `SubmitRoundAnswer`, and `CompleteStudyRound` in `MasteryService` (`mastery_service.go` / `mastery_round_engine.go`):**
   - Extend `MasteryService` interface with:
     - `StartStudyRound(ctx context.Context, userID string, userRole models.AccountRole, req models.StartStudyRoundRequest) (*models.StudyRoundPayload, error)`
     - `SubmitRoundAnswer(ctx context.Context, userID string, roundID string, req models.SubmitRoundAnswerRequest) (*models.RoundAnswerResult, error)`
     - `CompleteStudyRound(ctx context.Context, userID string, roundID string) (*models.RoundSummaryPayload, error)`
   - **`StartStudyRound`:**
     - Clamps `Limit` (`default 10`, `min 1`, `max 20`); normalizes `Mode` (`AUTO` default, `DUE`, `PRACTICE`).
     - If `req.IDDeck != nil && *req.IDDeck > 0`: verifies deck exists and enforces `RN04` (`IsPublic || owner || RoleAdmin`), captures `deckTitle`.
     - Loads due cards first (`AUTO`/`DUE`); if `AUTO` finds 0 due cards, falls back to `PRACTICE` (`GetPracticeCardsByDeck` / `GetPracticeCardsAll`).
     - If 0 approved cards exist at all, returns `StudyRoundPayload{IDRound: "", Mode: resolvedMode, TotalDue: 0, Questions: []}` (no DB row inserted when empty).
     - Hydrates examples (`GetExamplesForSenses`), regional equivalents (`GetRegionalEquivalentsForSenses`), same-lemma traps (`GetSameLemmaOtherRegionSenses`), deck pool (`GetApprovedDeckSensePool` when deck-scoped), and global fallback pool (`GetGlobalDistractorPool`).
     - Inside a single ACID transaction, creates `study_rounds` + `study_round_items` (storing `prev_stage` and `prev_mastery_percentage` for accurate end-of-round deltas) and returns `StudyRoundPayload`.
   - **`SubmitRoundAnswer`:**
     - Validates `roundID` (UUID), `req.IDSense > 0`, non-empty `req.SelectedOption`.
     - Enforces round ownership (`GetStudyRoundByIDForUser`), `status == "IN_PROGRESS"`, and double-submit / redemption guards (`ErrConflict`).
     - Checks correctness via exact case-insensitive match OR `NormalizeSpanishAnswer` match (for typed/lemma modalities).
     - Inside an ACID transaction:
       - Computes SM-2 via `ApplyPracticeSafeSM2` (for first-try answers) or records redemption (`8` XP on correct redemption, `0` XP on failed redemption without double-penalizing SM-2).
       - Updates `user_mastery` (first-try), inserts `quiz_attempts` (`InsertSoloQuizAttempt`), updates `study_round_items` and `study_rounds` (`correct_first_try`, `current_chain`, `best_chain`, `redeemed_count`), writes `xp_transactions` (`QUIZ_CORRECT`, `metadata_id = "round:<roundID>:sense:<id>"`), calls `AddUserXPAndUpdateStreak`.
       - Evaluates instant achievements (`answer_chain_5` when first-try hits `current_chain == 5`, `answer_chain_10` when `current_chain == 10`, `sense_mastered` when newly promoted to `MASTERED`, `dialect_bridge` when `REGIONAL_EQUIVALENT` answered correctly first-try, `redemption_arc` when redeemed).
     - Returns `RoundAnswerResult` including `Card` dossier, `PreviousMastery`, `UpdatedMastery`, `CurrentChain`, `BestChain`, and `NewlyUnlockedBadges`.
   - **`CompleteStudyRound`:**
     - Validates `roundID` & ownership. If already `COMPLETED`, builds and returns the idempotent `RoundSummaryPayload` without granting duplicate XP.
     - Inside an ACID transaction:
       - Marks `study_rounds.status = 'COMPLETED'`.
       - Awards itemized round bonuses into `xp_transactions` + `AddUserXPAndUpdateStreak`:
         - Chain bonus (`best_chain >= 3` → `best_chain * 5` XP, reason `QUIZ_CORRECT`, `metadata_id = "round:<id>:chain"`).
         - Round completion bonus (`DECK_COMPLETED`, `25` XP if accuracy >= 60%, `15` XP otherwise, `metadata_id = "round:<id>"`).
       - Evaluates end-of-round achievements: `primeros_pasos`, `deck_finisher`, `clean_sweep` (if `total_questions >= 5 && correct_first_try == total_questions`), `daily_streak`, `polyglot_explorer`, `chilango_master`, `sense_mastered`.
       - Builds `RoundSummaryPayload` with `XPBreakdown`, `WordDeltas`, `RoundAchievements` (achievements unlocked/progressed during this round), and `ClosestMilestone`.

4. **Wire HTTP Handlers, Router & Wails BFF + Regenerate Bindings:**
   - Add `StartStudyRound`, `SubmitRoundAnswer`, `CompleteStudyRound` to [mastery_handler.go](../../core-service/internal/api/handlers/mastery_handler.go) using `response.ErrorWithCode` / `response.JSON`.
   - Register under `/api/v1/studio` (`RequireAuth`) in [router.go](../../core-service/internal/api/router.go):
     - `POST /study-rounds`
     - `POST /study-rounds/{roundId}/answer`
     - `POST /study-rounds/{roundId}/complete`
   - Add `StartStudyRound`, `SubmitRoundAnswer`, `CompleteStudyRound` to [app/app_studio.go](../../app/app_studio.go) and add BFF HTTP mock tests in [app/app_studio_test.go](../../app/app_studio_test.go).
   - Run `wails3 task bindings` in `app/` to regenerate `app/frontend/bindings/`.

5. **Write Thorough Go Unit Tests (`core-service/internal/service/mastery_round_engine_test.go`):**
   - Test `NormalizeSpanishAnswer` (accents, uppercase, whitespace, `ñ` preservation).
   - Test `BuildStudyQuestion` across all 4 stages (`NEW` visual & false-friend trap fallback, `LEARNING` cloze & definition-to-word fallback, `REVIEWING` regional equivalent & fallback, `MASTERED` typed recall + choices), plus small-deck (`1` sense) graceful fallback with zero panics and zero duplicate options.
   - Test `DeriveSM2Quality` and `ApplyPracticeSafeSM2` (verifying practice correct does NOT inflate `CurrentIntervalDays` / `NextReviewAt`, while practice miss DOES trigger SM-2 lapse).
   - Test `EvaluateMilestoneProgress` (first unlock, multi-tier jump, no double XP on repeat checks) and `FindClosestMilestone`.
   - Run `go test -race ./...` in `core-service/` and `go test -race ./...` in `app/`!

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/090-deck-game-backend-engine-and-bff/changelog.md` recording all files created/modified, route bindings, Wails bindings output, and test outputs.
