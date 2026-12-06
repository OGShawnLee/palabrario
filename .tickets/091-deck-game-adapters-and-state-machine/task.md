# 091 — Deck Game 3-Way Frontend Adapters, Mock Milestones & Pure `studyRound.machine.ts`

| Field | Value |
| :--- | :--- |
| **ID** | 091 |
| **Status** | active |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Architecture & Testing Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `app/frontend/src/api/contract/mastery.contract.ts`
- `app/frontend/src/api/live/http/mastery.http.ts`
- `app/frontend/src/api/live/wails/mastery.wails.ts`
- `app/frontend/src/api/mock/fixtures/user.fixture.ts`
- `app/frontend/src/api/mock/fixtures/mastery.fixture.ts`
- `app/frontend/src/api/mock/mock.adapter.ts`
- `app/frontend/src/machines/studyRound.machine.ts` (create)
- `app/frontend/src/machines/__tests__/studyRound.machine.spec.ts` (create)
- `app/frontend/src/api/mock/__tests__/mastery_rounds.spec.ts` (create)
- `.tickets/091-deck-game-adapters-and-state-machine/changelog.md` (create)

Must not touch:
- `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `e2e/`
- `app/frontend/src/views/`, `app/frontend/src/components/`, `app/frontend/src/router/`, `app/frontend/uno.config.ts` (UI views and components belong to Tickets `092`–`093`)
- `.routing/`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/services/mastery_service.md](../../.routing/services/mastery_service.md)
- [app/frontend/bindings/palabrario/app/app.ts](../../app/frontend/bindings/palabrario/app/app.ts) (new `StartStudyRound`, `SubmitRoundAnswer`, `CompleteStudyRound` bindings)
- [app/frontend/bindings/palabrario/pkg/models/models.ts](../../app/frontend/bindings/palabrario/pkg/models/models.ts) (new `StudyRoundPayload`, `RoundAnswerResult`, `RoundSummaryPayload`, `AchievementMilestone`, etc.)
- [app/frontend/src/api/contract/mastery.contract.ts](../../app/frontend/src/api/contract/mastery.contract.ts)
- [app/frontend/src/api/live/http/mastery.http.ts](../../app/frontend/src/api/live/http/mastery.http.ts)
- [app/frontend/src/api/live/wails/mastery.wails.ts](../../app/frontend/src/api/live/wails/mastery.wails.ts)
- [app/frontend/src/api/mock/fixtures/user.fixture.ts](../../app/frontend/src/api/mock/fixtures/user.fixture.ts)
- [app/frontend/src/api/mock/fixtures/mastery.fixture.ts](../../app/frontend/src/api/mock/fixtures/mastery.fixture.ts)
- [app/frontend/src/api/mock/mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts)
- [app/frontend/src/machines/arenaRoom.machine.ts](../../app/frontend/src/machines/arenaRoom.machine.ts) (style & pure reducer conventions)

## Task

1. **Extend `IMasteryAPI` and Live Adapters (`HTTP` & `Wails`):**
   - In [mastery.contract.ts](../../app/frontend/src/api/contract/mastery.contract.ts), add:
     - `startStudyRound(req: StartStudyRoundRequest): Promise<StudyRoundPayload>`
     - `submitRoundAnswer(roundId: string, req: SubmitRoundAnswerRequest): Promise<RoundAnswerResult>`
     - `completeStudyRound(roundId: string): Promise<RoundSummaryPayload>`
   - In [mastery.http.ts](../../app/frontend/src/api/live/http/mastery.http.ts):
     - `startStudyRound`: `POST /api/v1/studio/study-rounds` with JSON body, normalizing `questions: payload.questions ?? []`.
     - `submitRoundAnswer`: `POST /api/v1/studio/study-rounds/${encodeURIComponent(roundId)}/answer` with JSON body, normalizing `newly_unlocked_badges: result.newly_unlocked_badges ?? []`.
     - `completeStudyRound`: `POST /api/v1/studio/study-rounds/${encodeURIComponent(roundId)}/complete`, normalizing array fields (`xp_breakdown`, `word_deltas`, `round_achievements`).
   - In [mastery.wails.ts](../../app/frontend/src/api/live/wails/mastery.wails.ts):
     - Delegate to `Wails.StartStudyRound(req)`, `Wails.SubmitRoundAnswer(roundId, req)`, and `Wails.CompleteStudyRound(roundId)` with null-guards matching existing methods.

2. **Upgrade Mock Fixtures & `MockMasteryAPI` to Full Backend Parity:**
   - In [user.fixture.ts](../../app/frontend/src/api/mock/fixtures/user.fixture.ts):
     - Replace the 4 legacy mock achievements with all **12 canonical backend achievements** (`primeros_pasos`, `chilango_master`, `ojo_critico`, `answer_chain_5`, `answer_chain_10`, `daily_streak`, `sense_mastered`, `clean_sweep`, `redemption_arc`, `dialect_bridge`, `polyglot_explorer`, `deck_finisher`) matching the exact titles, descriptions, categories (`STREAK`, `MASTERY`, `DIALECT_EXPLORER`, `COMPETITION`), `is_repeatable`, and `milestones` arrays from `SCHEMA_FINAL.sql` / migration `003`.
     - Update `mockUnlockedCodesByUser` to use canonical slugs (e.g. `camila_rojas: ["primeros_pasos", "ojo_critico", "daily_streak"]`, `valentina_ospina: ["primeros_pasos", "ojo_critico", "daily_streak", "sense_mastered", "answer_chain_5"]`) with realistic `times_earned`, `progress_current`, `first_earned_at`, and `last_earned_at`.
   - In [mastery.fixture.ts](../../app/frontend/src/api/mock/fixtures/mastery.fixture.ts):
     - Hydrate `image_url`, `friendly_blurb`, `etymology`, `usage_frequency`, `is_taboo_or_vulgar`, and `regional_equivalents` (derived from shared `concept_ids` across `mockWords` in different regions!) inside `buildStudyCardItem` and `mockStudyCardCatalog`.
   - In [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts):
     - Update achievement storage to track `{ code, unlocked_at, first_earned_at, last_earned_at, times_earned, progress_current, current_tier }` per user and hydrate `milestones` (`is_reached = progress_current >= m.target`) in both `getPublicProfileByUsername` and `getMasteryDashboard`.
     - Implement `startStudyRound`, `submitRoundAnswer`, and `completeStudyRound` in `MockMasteryAPI`:
       - Support `AUTO` (due first, fallback to `PRACTICE`), `DUE`, and `PRACTICE` modes, plus deck privacy (`RN04`) when `id_deck` is set.
       - Mirror backend adaptive modality generation (`NEW` → `WORD_TO_IMAGE` / `WORD_TO_DEFINITION` with false-friend traps; `LEARNING` → `SENTENCE_COMPLETION` / `DEFINITION_TO_WORD`; `REVIEWING` → `REGIONAL_EQUIVALENT` / fallback; `MASTERED` → `DEFINITION_TO_WORD` with `accepts_typed_input: true`), spoiler-free `hint_text`, and non-duplicate distractors even for 1-card decks.
       - Implement accent-tolerant Spanish normalization (`áàäâ→a`, `éèëê→e`, `íìïî→i`, `óòöô→o`, `úùüû→u`, preserving `ñ`), practice-safe SM-2 (no interval inflation on practice correct; lapse on miss), double-submit / redemption guards, chain tracking, itemized `xp_transactions` (`QUIZ_CORRECT`, `DECK_COMPLETED`, `ACHIEVEMENT_UNLOCKED`), milestone achievement evaluation (unlocking/incrementing `primeros_pasos`, `answer_chain_5`, `answer_chain_10`, `sense_mastered`, `clean_sweep`, `redemption_arc`, `dialect_bridge`, `polyglot_explorer`, `chilango_master`, `daily_streak`, `deck_finisher`), and idempotent `completeStudyRound` returning `RoundSummaryPayload` with `xp_breakdown`, `word_deltas`, `round_achievements`, and `closest_milestone`.
     - Keep existing `getStudySession`, `submitReview`, `getMasteryDashboard`, `listMasteryItems`, and `listXPLedger` working cleanly (updating `submitReview`'s old `"PURE_CONSISTENCY"` reference to canonical slugs!).

3. **Create Pure State Machine `app/frontend/src/machines/studyRound.machine.ts`:**
   - Zero Vue/DOM dependencies (pure TypeScript types & transition functions matching `arenaRoom.machine.ts` quality).
   - Phases: `"IDLE" | "LOADING" | "EMPTY" | "QUESTION" | "SUBMITTING" | "REVIEW_REVEAL" | "COMPLETING" | "ROUND_DOSSIER" | "ERROR"`.
   - Core state fields:
     - `roundId`, `deckId`, `deckTitle`, `mode`, `totalDue`
     - `questions: StudyRoundQuestion[]` (initial round queue)
     - `redemptionQueue: StudyRoundQuestion[]` (missed first-try questions appended for end-of-round redemption!)
     - `currentIndex: number` (index within active queue; transitions cleanly from primary queue into redemption pass when primary finishes!)
     - `inRedemptionPass: boolean`
     - `hintRevealed: boolean`, `eliminatedOptions: string[]` (for optional 50/50 hint — removes up to 2 wrong options locally when `options.length === 4`, or simply reveals `hint_text` without leaking the answer!)
       - Note: since the frontend does NOT know `correct_answer` before submission (server-authoritative!), `USE_HINT` reveals `currentQuestion.hint_text` and sets `usedHintForCurrent = true` (which downgrades SM-2 quality to `Hard (2)` on the server). Do NOT try to guess which option is wrong client-side!
     - `preferChoicesOverTyped: boolean` (for `accepts_typed_input` cards: starts `false` so user sees typed input, can toggle `SWITCH_TO_CHOICES` to reveal the 4 multiple-choice options!)
     - `selectedOption: string | null`, `typedAnswer: string`
     - `lastAnswerResult: RoundAnswerResult | null`
     - `currentChain: number`, `bestChain: number`, `answeredCount: number`, `firstTryCorrectCount: number`, `redeemedCount: number`
     - `questionStartedAtMs: number`
     - `summary: RoundSummaryPayload | null`
     - `errorMessage: string | null`
   - Pure transition actions (`studyRoundReducer(state, event)`):
     - `LOAD_START`, `LOAD_SUCCESS`, `LOAD_ERROR`
     - `USE_HINT`, `SWITCH_TO_CHOICES`, `SET_TYPED_ANSWER`
     - `SUBMIT_START` (ignores if not in `QUESTION` phase — guarantees 0 double submissions!)
     - `SUBMIT_SUCCESS` (records `lastAnswerResult`, updates `currentChain`/`bestChain`, queues missed first-try question into `redemptionQueue`, transitions to `REVIEW_REVEAL`)
     - `SUBMIT_ERROR` (returns to `QUESTION` with `errorMessage` so user can retry without losing progress)
     - `NEXT_QUESTION` (advances within primary queue → enters `redemptionQueue` if non-empty → else signals ready to complete `COMPLETING`)
     - `COMPLETE_START`, `COMPLETE_SUCCESS` (`ROUND_DOSSIER`), `COMPLETE_ERROR`
   - Helper selectors: `getCurrentQuestion(state)`, `getProgressLabel(state)`, `hasMoreQuestions(state)`, `getRemainingMissedCount(state)`.

4. **Write Comprehensive `bun test` Unit Suites:**
   - `app/frontend/src/machines/__tests__/studyRound.machine.spec.ts`:
     - Verify loading → empty, loading → question, hint activation (`hintRevealed: true`), typed-to-choices switch, double-submit guard during `SUBMITTING`, correct answer chain increment, miss → `redemptionQueue` enqueue + chain reset, redemption pass execution (correct redemption increments `redeemedCount` without re-queuing; second miss does NOT loop infinitely!), and `NEXT_QUESTION` → `COMPLETING` → `ROUND_DOSSIER`.
   - `app/frontend/src/api/mock/__tests__/mastery_rounds.spec.ts`:
     - Verify `startStudyRound` (`AUTO` due vs `PRACTICE` fallback, private deck `RN04` rejection, all 12 canonical achievements present with milestones).
     - Verify `submitRoundAnswer` (exact & accent-tolerant answer matching, double-submit rejection, hint → `Hard (2)` downgrade, practice correct does NOT inflate interval, miss → lapse + redemption flow).
     - Verify `completeStudyRound` (idempotent second call does NOT double-award XP, `xp_breakdown` matches ledger delta, `word_deltas` capture before→after mastery, `round_achievements` & `closest_milestone` populated).

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/091-deck-game-adapters-and-state-machine/changelog.md` recording all files created/modified and verification outputs.
