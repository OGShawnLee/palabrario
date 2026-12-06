# 092 — Solo Deck Game UI (`/studio/study`), Editorial Dossier Reveal, Round Dossier & `AchievementDetailDialog`

| Field | Value |
| :--- | :--- |
| **ID** | 092 |
| **Status** | active |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend UI Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `app/frontend/src/router/index.ts` (register `/studio/study` route only; `/studio/mastery` belongs to Ticket `093`)
- `app/frontend/src/components/mastery/AchievementDetailDialog.vue` (create)
- `app/frontend/src/components/studio/StudyQuestionStage.vue` (create)
- `app/frontend/src/components/studio/StudyReviewReveal.vue` (create)
- `app/frontend/src/components/studio/StudyRoundDossier.vue` (create)
- `app/frontend/src/views/studio/StudyRoundView.vue` (create)
- `app/frontend/src/views/StudioView.vue` (add `Start Study Round` and `Mastery & XP` links in header)
- `app/frontend/src/views/studio/StudioDeckDetailView.vue` (add `Play Deck Round` CTA when `deck.item_count > 0`)
- `app/frontend/src/views/DeckDetailView.vue` (add `Play Deck Round` CTA when `deck.item_count > 0`)
- `.tickets/092-solo-deck-game-ui/changelog.md` (create)

Must not touch:
- `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `app/frontend/src/api/`, `app/frontend/src/machines/`, `app/frontend/uno.config.ts`, `e2e/`
- `.routing/` (log route addition in `changelog.md` for Router sync)
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/DESIGN.md](../../.routing/DESIGN.md) (strict monochrome Swiss-broadsheet invariants: `rounded-none`, Satoshi-only — ZERO `font-mono`/`monospace`/`<code>`, use `tabular-nums`, full region names only — ZERO `flag_emoji` or raw codes, Sentence case eyebrows, no `window.confirm`/`window.alert`)
- [app/frontend/src/components/ui/AppDialog.vue](../../app/frontend/src/components/ui/AppDialog.vue)
- [app/frontend/src/machines/studyRound.machine.ts](../../app/frontend/src/machines/studyRound.machine.ts)
- [app/frontend/src/api/contract/mastery.contract.ts](../../app/frontend/src/api/contract/mastery.contract.ts)
- [app/frontend/src/api/config.ts](../../app/frontend/src/api/config.ts) (`resolveMediaUrl` for `WORD_TO_IMAGE` tiles)
- [app/frontend/src/composables/useAuth.ts](../../app/frontend/src/composables/useAuth.ts) (`currentUser`, `setUser`)
- [app/frontend/src/router/index.ts](../../app/frontend/src/router/index.ts)
- [app/frontend/src/views/StudioView.vue](../../app/frontend/src/views/StudioView.vue)
- [app/frontend/src/views/studio/StudioDeckDetailView.vue](../../app/frontend/src/views/studio/StudioDeckDetailView.vue)
- [app/frontend/src/views/DeckDetailView.vue](../../app/frontend/src/views/DeckDetailView.vue)

## Task

1. **Create Reusable `app/frontend/src/components/mastery/AchievementDetailDialog.vue` (`< 260` LOC):**
   - Props: `open` (`defineModel<boolean>("open")`), `achievement: AchievementStatus | null`.
   - Wraps `AppDialog` (`size="lg"`, `title="Achievement Dossier"`).
   - **Monochrome Swiss Hero Band (`bg-main text-white p-6 border border-main`):**
     - Sharp square emblem (`w-14 h-14 border border-white/30 bg-white/10 flex items-center justify-center`) rendering category icon (`Flame` for `STREAK`, `Award` for `MASTERY`, `Compass` for `DIALECT_EXPLORER`, `Trophy` for `COMPETITION`).
     - Eyebrow (`Achievement · <CategoryLabel>`), bold `achievement.name`, `achievement.description`, tier badge, and bonus XP pill (`+N XP Bonus`, `tabular-nums`).
   - **3-Column Stats Strip (`grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-light border border-light bg-white`):**
     - `Times Earned`: `achievement.times_earned` (with `tabular-nums`, or `0` if locked)
     - `Last Earned`: formatted date (`achievement.last_earned_at ?? achievement.unlocked_at`) or `"Not yet earned"`
     - `First Earned`: formatted date (`achievement.first_earned_at ?? achievement.unlocked_at`) or `"Not yet earned"`
   - **Stepped Milestone Track (`Milestones for this achievement`):**
     - Renders `achievement.milestones` horizontally (scrollable/responsive grid on small viewports) with a sharp monochrome connecting track (`bg-main` for reached segments, `bg-light` for unreached segments).
     - Each milestone step shows:
       - Sharp square node (`bg-main text-white border-main` when `is_reached`; `bg-ground text-dull border-light` when locked) with target count (`1×`, `5×`, `25×`, `100×`, or `3d`, `7d`, `30d`, `100d` for `daily_streak`),
       - Tier label (`Bronze`, `Silver`, `Gold`, `Platinum`, `Diamond`),
       - `+xp_bonus XP` (`tabular-nums`).
     - Shows current progress badge (`Current: N`) and explicit progress bar + caption toward the next unreached milestone (`"N / Target toward <Tier> (+Bonus XP)"`), or `"All milestones completed"` when maxed.

2. **Create `app/frontend/src/components/studio/StudyQuestionStage.vue` (`< 320` LOC):**
   - Props: `question: StudyRoundQuestion`, `state: StudyRoundState`, `isSubmitting: boolean`.
   - Emits: `selectOption(option: string)`, `submitTyped()`, `updateTyped(value: string)`, `useHint()`, `switchToChoices()`.
   - Renders:
     - **Top Telemetry & Progress Bar:** Numbered sharp segments for each primary question (`1..N`) indicating answered-correct (`bg-main text-white`), missed (`bg-ground border-main line-through`), active (`border-2 border-main font-bold`), or upcoming (`border-light text-dull`), plus `"Redemption Pass"` badge when `state.inRedemptionPass`, mode badge (`Due Review` vs. `Practice Mode`), and active chain pill (`Chain ×N` with `Flame` icon when `state.currentChain >= 2`).
     - **Question Surface (`border border-main bg-white p-6 sm:p-8`):**
       - Metadata row: human-readable modality label (`Visual Match`, `Meaning Check`, `Context Cloze`, `Word Recall`, `Regional Equivalent`, `Mastery Recall`), full `question.card.region_name` (`badge-side`, never `flag_emoji` or code), `question.card.part_of_speech`, and current mastery stage badge (`NEW` / `LEARNING` / `REVIEWING` / `MASTERED`).
       - Prompt headline (cleanly highlights `_____` blank in `SENTENCE_COMPLETION`).
       - **Hint Action:** Button `Show Hint` (with `H` keycap) when `!state.hintRevealed` and `question.hint_text`; reveals `question.hint_text` in a `bg-ground border border-light p-3 text-sm` panel noting `"Hint active · Rating capped at Hard"`.
       - **Answer Area:**
         - `WORD_TO_IMAGE`: 2×2 grid of `aspect-video` buttons (`rounded-none border border-light hover:border-main`) displaying `<img :src="resolveMediaUrl(opt)" class="w-full h-full object-cover" />` with keycap `1`–`4` overlay.
         - `question.accepts_typed_input && !state.preferChoicesOverTyped`: `<form>` with unique `id="study-typed-answer"` `<input class="field w-full" autocomplete="off" ... />`, `Submit Answer` (`button-main`) button, and secondary `Switch to 4 choices` (`button-side`) button.
         - Default 4-choice grid: crisp full-width stacked or 2-column buttons (`border border-light hover:border-main bg-white p-4 text-left`) with `binding` keycaps `1`–`4`, disabled while `isSubmitting`.

3. **Create `app/frontend/src/components/studio/StudyReviewReveal.vue` (`< 320` LOC):**
   - Props: `result: RoundAnswerResult`, `question: StudyRoundQuestion`, `isLastStep: boolean`, `inRedemptionPass: boolean`, `isCompleting: boolean`.
   - Emits: `next()`, `inspectAchievement(badge: AchievementStatus)`.
   - Two-column Swiss editorial layout (`grid-cols-1 lg:grid-cols-12 gap-6`):
     - **Left column (`lg:col-span-5`):**
       - High-contrast verdict banner (`Correct` / `Redeemed` in `bg-main text-white`; `Needs Review — queued for redemption` in `bg-ground border-2 border-main text-main`).
       - `result.explanation` + comparison of `Correct answer` (rendering `<img>` preview cleanly if `question.modality === "WORD_TO_IMAGE"`, text otherwise).
       - XP & Chain strip (`+result.xp_awarded XP`, `Chain ×result.current_chain`, `Best ×result.best_chain`, `tabular-nums`).
       - Instant unlocked/progressed badge buttons (`result.newly_unlocked_badges`) — clicking any badge emits `inspectAchievement(badge)`.
     - **Right column (`lg:col-span-7`):** **Lexical Editorial Dossier (`border border-light bg-white p-6`):**
       - `result.card.lemma` (linked to `/dictionary/word/${result.card.id_word}`), `result.card.region_name` (`badge-side`), `result.card.part_of_speech`, and taboo/register note if `is_taboo_or_vulgar`.
       - **Mastery Delta Strip:** Shows `prevStage (prev%) → updatedStage (updated%)` with sharp monochrome bar (`bg-main` fill) and next review interval (`Next review in X days` or `Due tomorrow`).
       - `friendly_blurb` (or `definition`), `cultural_note` (if present), `etymology` (if present), up to 2 `examples`, and `regional_equivalents` (`"Across the Spanish-speaking world"` pills showing `lemma · region_name`).
     - **Primary Continue CTA:** `Continue →` (or `Finish Round & View Dossier →` when `isLastStep`, disabled while `isCompleting`) with `Enter` keycap.

4. **Create `app/frontend/src/components/studio/StudyRoundDossier.vue` (`< 360` LOC):**
   - Props: `summary: RoundSummaryPayload`.
   - Emits: `playAgain(mode: "AUTO" | "PRACTICE")`, `inspectAchievement(badge: AchievementStatus)`.
   - Renders the 4-band monochrome Swiss Round Dossier:
     - **Band 1 — Headline, Telemetry & Itemized XP:**
       - Dynamic headline (`Clean Sweep.` at 100%, `Sharp Session.` at >= 80%, `Solid Progress.` at >= 60%, `Keep Building.` otherwise), mode badge (`Due Review` / `Practice Mode`), optional `deck_title`.
       - 4 KPI tiles (`Accuracy %`, `Best Chain`, `Avg Pace`, `Daily Streak` — all `tabular-nums`).
       - **Itemized XP Breakdown** (`summary.xp_breakdown` rows + bold `Total Earned +N XP` + Level progress bar `Level N` → `new_total_xp % 1000 / 1000 XP`).
     - **Band 2 — Round Achievements & Closest Next Milestone (Clickable!):**
       - Grid of clickable `<button>` cards for `summary.round_achievements` (icon, title, tier badge, `times_earned×`, `+xp_reward XP`, `"Inspect →"`), or clean `"Keep building chains and mastering senses to unlock milestone bonuses"` note if none triggered this round.
       - Separate `"Closest Next Milestone"` clickable card for `summary.closest_milestone` showing progress bar (`progress_current / nextTarget`) and XP bonus awaiting.
     - **Band 3 — Mastery Delta Ledger (`Words in This Round`):**
       - Clean hairline list of `summary.word_deltas`: `lemma` (linked to `/dictionary/word/:id`), `region_name` (`badge-side`), `short_definition`, before→after stage & percentage (`LEARNING 40% → REVIEWING 75%`), sharp monochrome progress bar, status indicator (`First-try`, `Redeemed`, or `Missed`), next interval (`+Nd`), and `+xp_awarded XP`.
     - **Band 4 — Actions:**
       - `Play Next Round` (`playAgain("AUTO")`),
       - `Drill Missed Words` (shown when `summary.word_deltas.some((w) => !w.first_try_correct)`, emits `playAgain("PRACTICE")`),
       - `Open Mastery & XP Ledger` (`RouterLink to="/studio/mastery"`),
       - `Back to Deck` (`RouterLink to="/studio/decks/${summary.deck_id}"` when `deck_id` present) or `Back to Studio` (`/studio`).

5. **Create `app/frontend/src/views/studio/StudyRoundView.vue` (`< 280` LOC) & Register Route + Entry Points:**
   - Register `/studio/study` (`name: "studio-study"`, `requiresAuth: true`, breadcrumb `[{ label: "Studio", to: "/studio" }, { label: "Study Round" }]`) in [router/index.ts](../../app/frontend/src/router/index.ts).
   - `StudyRoundView.vue`:
     - Reads optional `?deckId=` (positive int) and `?mode=` (`AUTO` | `DUE` | `PRACTICE`) from `useRoute().query`.
     - Drives `studyRoundReducer` with `api.mastery.startStudyRound`, `submitRoundAnswer`, and `completeStudyRound`.
     - Syncs `currentUser` (`total_xp`, `current_level`, `current_streak`) via `useAuth().setUser` after answer and completion responses.
     - Keyboard handler (`window.addEventListener("keydown", ...)` cleaned up on `onUnmounted`): ignores events when `AchievementDetailDialog` is open or when target is an `<input>`/`<textarea>`; supports `1`–`4` (select MCQ option in `QUESTION`), `H` (reveal hint in `QUESTION`), and `Enter` (continue in `REVIEW_REVEAL`).
     - Handles `LOADING`, `EMPTY` (offers `Practice Anyway` if `mode === "DUE"`, plus `Browse Decks` & `Back to Studio`), and retryable `role="alert"` `ERROR` states.
     - Mounts `<AchievementDetailDialog v-model:open="isAchievementModalOpen" :achievement="selectedAchievement" />`.
   - Add clean navigation entry points:
     - [StudioView.vue](../../app/frontend/src/views/StudioView.vue): add `Start Study Round →` (`/studio/study`, `button-main button--small`) and `Mastery & XP →` (`/studio/mastery`, `button-side button--small`) in the Studio header action strip.
     - [StudioDeckDetailView.vue](../../app/frontend/src/views/studio/StudioDeckDetailView.vue): add `Play Deck Round →` (`/studio/study?deckId=${deck.id_deck}`) button in header actions whenever `deck.item_count > 0`.
     - [DeckDetailView.vue](../../app/frontend/src/views/DeckDetailView.vue): add `Play Deck Round →` (`/studio/study?deckId=${deck.id_deck}`) button in header actions whenever `deck.item_count > 0`.

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/092-solo-deck-game-ui/changelog.md` recording all files created/modified, route metadata for Router sync, component line counts, and verification outputs.
