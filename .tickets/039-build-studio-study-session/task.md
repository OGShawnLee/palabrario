# 039 — Build SM-2 Study Session Runner (`/studio/study`) [DEFERRED]

| Field | Value |
| :--- | :--- |
| **ID** | 039 |
| **Status** | deferred |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Deferral Note (2026-11-16):**
> Intentionally deferred by the user before Studio UI build (`036`–`042`). The spaced-repetition algorithm (currently SM-2 in `mastery_service.go`) will be redesigned into a more engaging mechanic before building `/studio/study` and `/studio/mastery`. Backend/contract/mock parity from `035` remains ready when revisited.
>
> **Specification Note:**
> Deferred ticket (depends on `036` + future spaced-repetition redesign). Implements the interactive spaced repetition flashcard session at `/studio/study` (`CU12`, `RN09`, `RN11`), supporting All Studio or deck-scoped sessions (`?deckId=`), keyboard grading (`1..4`), XP/streak/badge feedback, and session completion summary.

## Scope

May create or edit:
- `app/frontend/src/router/index.ts`
- `app/frontend/src/views/studio/StudySessionView.vue` (create)
- `app/frontend/src/components/studio/StudyFlashcard.vue` (create)
- `app/frontend/src/components/studio/StudySessionSummary.vue` (create)
- `.tickets/039-build-studio-study-session/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/api/`
- Any file outside the above scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md).
- [.routing/services/mastery_service.md](../../.routing/services/mastery_service.md) (`StudySessionPayload`, `StudyCardItem`, `SubmitReviewRequest`, `CardReviewResult`, SM-2 scale `1..4`).
- [app/frontend/src/composables/useAuth.ts](../../app/frontend/src/composables/useAuth.ts) (`currentUser`, `setUser`).
- [app/frontend/src/api/contract/mastery.contract.ts](../../app/frontend/src/api/contract/mastery.contract.ts).

## Task

1. **Register `/studio/study` in [router/index.ts](../../app/frontend/src/router/index.ts):**
   - Route name `studio-study`, `meta: { requiresAuth: true, breadcrumb: [{ label: "Home", to: "/" }, { label: "Studio", to: "/studio" }, { label: "Study Session" }] }`, component `StudySessionView.vue`.

2. **Create `StudyFlashcard.vue`:**
   - Displays card progress (`index + 1 / total`), full `region_name` (`badge-side`), `part_of_speech`, `current_mastery?.progress_stage ?? "NEW"` (`badge`), and large `lemma`. Never renders `flag_emoji` or dialect codes.
   - Front state: prompts active recall (`Reveal Answer` button or `Space` shortcut).
   - Revealed state: shows `short_definition`, `definition`, optional `cultural_note`, and `examples` (with `sentence` + `source`), plus the 4 SM-2 rating buttons:
     - `1` **Again** (`quality_rating: 1`)
     - `2` **Hard** (`quality_rating: 2`)
     - `3` **Good** (`quality_rating: 3`)
     - `4` **Easy** (`quality_rating: 4`)
   - Disables rating buttons while a review request is in flight to prevent double submission.

3. **Create `StudySessionSummary.vue`:**
   - Shows completed cards count, correct vs. again breakdown, total XP earned during the session, current streak, new level (`new_level`) / XP (`new_total_xp`), any `newly_unlocked_badges`, and navigation back to `/studio`, `/studio/mastery`, or starting another batch if `total_due > session_cards.length`.

4. **Create `StudySessionView.vue` (`/studio/study`):**
   - Reads optional positive integer `route.query.deckId`; calls `api.mastery.getStudySession(deckId, 20)`.
   - Handles empty due queue (`session_cards.length === 0`) cleanly with options to go back to `/studio` or open `/decks`.
   - Tracks `time_spent_ms` per card (`performance.now()`), submits `api.mastery.submitReview({ id_sense, quality_rating, time_spent_ms })`, surfaces brief non-blocking feedback (`+XP`, next review interval `current_interval_days`), syncs `currentUser` (`total_xp`, `current_level`, `current_streak`) via `useAuth().setUser`, and registers/cleans up keyboard listeners (`Space` to reveal, `1`–`4` to rate when revealed).

5. **Verify:**
   - Run `wails3 task check` in `app/` and confirm exit code `0`.

## Verification

- Run all checks in [spec.md](spec.md).

## Change log

- Create `.tickets/039-build-studio-study-session/changelog.md` recording components created, keyboard shortcut behavior, user XP sync, and `wails3 task check` output.
