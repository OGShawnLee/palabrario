# Changelog — Ticket 102: Resolve Final 24 Real SonarCloud Code Smells

## Summary
Resolved all 24 remaining actionable SonarCloud Code Smells across Go, Vue, and TypeScript strictly within the 12 scoped files, preserving `ModelBindingsBridge` in `app/app.go:489`, all exported API/HTTP/Wails signatures, and all existing tests and E2E DOM behavior.

## Changes by File

1. **`app/app.go`**
   - `SetContext` (`go:S1186`): Added an explanatory comment inside the intentionally empty method body noting that context is not retained on `App` (`go:S8242`) and calls use `context.Background()` via `a.context()`. Kept `ModelBindingsBridge` at line 489 untouched.

2. **`app/frontend/src/api/mock/mock.adapter.ts`**
   - `evaluateAnswerBadges` (`typescript:S107`): Replaced the 9 positional parameters with a single typed `EvaluateAnswerBadgesInput` object parameter and updated its call site in `submitRoundAnswer`.
   - `MockMasteryAPI.completeStudyRound` (`typescript:S3776`): Extracted `computeRoundCompletionStats`, `buildRoundXPBreakdown`, `findWordAndSenseForItem`, `buildRoundWordDeltas`, and `awardRoundCompletionBadges` to reduce Cognitive Complexity well below 15.

3. **`app/frontend/src/components/SearchModal.vue`**
   - Result items (`Web:S6845`): Replaced clickable `<div tabindex="0">` elements in the Live Dictionary Results, Matching Collections, and Matching Study Decks sections with semantic `<button type="button">` elements (`w-full text-left ...`), preserving all existing classes, hover/focus highlighting, and click behavior without `tabindex="0"`.

4. **`app/frontend/src/components/dictionary/DictionaryCollectionsSection.vue`**
   - Spotlight deck lists (`Web:S6845`): Replaced `tabindex="0"` + click/keydown handlers on `<li>` elements in both Spotlight 1 and Spotlight 2 with semantic `<button type="button" class="w-full text-left ...">` elements inside `<li>`, preserving layout and navigation behavior.

5. **`core-service/internal/service/achievement_evaluator.go`**
   - `hydrateLiveAchievementProgress` (`go:S3776`): Extracted `achievementMetricNeeds`, `collectNeededAchievementMetrics`, `queryAchievementMetric`, and `fetchAchievementMetrics` to reduce Cognitive Complexity below 15.

6. **`core-service/internal/service/arena_catalog_service.go`**
   - `persistPreparedMatch` (`go:S107`): Grouped the 8 non-context parameters into `persistPreparedMatchInput` (`(ctx context.Context, in persistPreparedMatchInput)`) and updated the caller in `PrepareMatch`.

7. **`core-service/internal/service/arena_service_test.go`**
   - `assertReplayRoundAnswers` (`go:S3776`): Extracted `assertSingleReplayRound` to reduce Cognitive Complexity below 15.

8. **`core-service/internal/service/mastery_service.go`**
   - `SubmitReview` (`go:S3776`): Extracted `evaluateReviewAchievements`.
   - `GetStudySession` (`go:S3776`): Extracted `loadDeckStudySession` and `loadAllStudySession`.
   - `SubmitRoundAnswer` (`go:S3776`): Extracted `recordRoundAnswerXP` and `evaluateRoundAnswerBadges` (with `roundAnswerBadgeInput`).
   - `CompleteStudyRound` (`go:S3776`): Extracted `buildRoundXPBreakdown` and `buildRoundWordDeltas`.
   - `persistStudyRound` (`go:S107`): Grouped parameters into `persistStudyRoundInput`.
   - `applyNormalRoundAnswer` (`go:S107`): Grouped parameters into `normalRoundAnswerInput`.
   - `applyRedemptionRoundAnswer` (`go:S107`): Grouped parameters into `redemptionRoundAnswerInput`.
   - `finalizeStudyRoundRewards` (`go:S107`): Grouped parameters into `studyRoundRewardsInput`.

9. **`core-service/internal/service/service_test.go`**
   - `assertWaitingMatchesListResult` (`go:S3776`): Extracted `assertPublicMatchMetadata` to reduce Cognitive Complexity below 15.

10. **`core-service/internal/service/studio_mastery_test.go`**
    - `assertSM2Step` (`go:S107`): Grouped expected assertion fields into `sm2Expectation`.
    - `verifyPopulatedCollectionRegions` (`go:S107`): Grouped input fields into `populatedCollectionCheck`.

11. **`image-service/internal/api/middleware/auth_middleware_test.go`**
    - `assertAuthMiddlewareRejected` (`go:S8209`): Grouped consecutive string parameters as `authHeader, wantCode string`.

12. **`realtime-service/internal/service/service_test.go`**
    - `playVerifiedRound` (`go:S107`): Grouped parameters into `verifiedRoundInput` (`(t *testing.T, in verifiedRoundInput)`).

## Verification Results
- `go vet ./core-service/... ./realtime-service/... ./image-service/...` and `(cd app && go vet ./...)`: exited 0.
- `go test -race -count=1 ./realtime-service/... ./image-service/...` and `(cd app && go test -race -count=1 ./...)`: exited 0 (all packages passed).
- `go test -run '^$' ./core-service/...`: exited 0 (compiled cleanly with 0 errors).
- `bun run --cwd app/frontend type-check` and `bun test --cwd app/frontend`: exited 0 (73 pass, 0 fail across 10 files).
- `SearchModal.vue` and `DictionaryCollectionsSection.vue`: verified 0 occurrences of `tabindex="0"`.
