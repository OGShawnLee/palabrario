# Ticket 092 Changelog — Solo Deck Game UI

## Files Created

| File | LOC | Purpose |
| :--- | :---: | :--- |
| `app/frontend/src/components/mastery/AchievementDetailDialog.vue` | 202 | Reusable monochrome Swiss achievement dossier modal wrapping `AppDialog`, displaying hero band, 3-column stats strip, and stepped milestone track. |
| `app/frontend/src/components/studio/StudyQuestionStage.vue` | 274 | Study round question stage with numbered progress segments, mode/chain telemetry, hint action (`H`), `WORD_TO_IMAGE` 2×2 tile grid, typed-input form (`id="study-typed-answer"`), and 4-choice grid (`1`–`4`). |
| `app/frontend/src/components/studio/StudyReviewReveal.vue` | 242 | Two-column editorial dossier reveal with verdict banner, answer comparison, XP/chain strip, clickable unlocked achievement badges, mastery delta bar, examples, and regional equivalents. |
| `app/frontend/src/components/studio/StudyRoundDossier.vue` | 287 | 4-band round summary dossier with dynamic headline, 4 KPI tiles, itemized XP breakdown, clickable round achievements and closest milestone, word delta ledger, and round actions. |
| `app/frontend/src/views/studio/StudyRoundView.vue` | 304 | `/studio/study` view driving `studyRoundReducer`, syncing `useAuth().setUser`, handling keyboard shortcuts (`1`–`4`, `H`, `Enter`), loading/empty/error states, and `AchievementDetailDialog`. |

## Files Modified

| File | Summary of Change |
| :--- | :--- |
| `app/frontend/src/router/index.ts` | Registered `/studio/study` (`name: "studio-study"`, `requiresAuth: true`, breadcrumb `Studio > Study Round`). |
| `app/frontend/src/views/StudioView.vue` | Added `Start Study Round →` (`/studio/study`) and `Mastery & XP →` (`/studio/mastery`) CTAs in the Studio header action strip. |
| `app/frontend/src/views/studio/StudioDeckDetailView.vue` | Added `Play Deck Round →` (`/studio/study?deckId=${deck.id_deck}`) CTA in header actions when `deck.item_count > 0`. |
| `app/frontend/src/views/DeckDetailView.vue` | Added `Play Deck Round →` (`/studio/study?deckId=${deck.id_deck}`) CTA in header actions when `deck.item_count > 0`. |

## Route Metadata for Router Sync

- Path: `/studio/study`
- Name: `studio-study`
- Component: `@/views/studio/StudyRoundView.vue`
- Meta: `{ requiresAuth: true, breadcrumb: [{ label: "Studio", to: "/studio" }, { label: "Study Round" }] }`
- Optional query params: `deckId` (positive integer), `mode` (`AUTO` | `DUE` | `PRACTICE`)

## Verification Outputs

- `bun x vue-tsc --noEmit` (in `app/frontend/`): exit `0`
- `bun test` (in `app/frontend/`): exit `0` (`73 pass`, `0 fail`, `434 expect() calls` across 10 files)
- `bun run build` (in `app/frontend/`): exit `0` (`vite build --mode production`, 2622 modules transformed, built in 4.72s)
- Static audits on all Ticket 092 files:
  - `font-mono` / `monospace` / `<code`: `0` hits
  - `flag_emoji`: `0` hits
  - `window.confirm` / `window.alert` / `window.prompt`: `0` hits
  - `id="study-typed-answer"` uniqueness across `app/frontend/src/`: `1` occurrence (`StudyQuestionStage.vue:229`)
  - All 5 new Vue components are under `420` LOC (max `304` LOC).
  - Scope integrity: no edits in `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `app/frontend/src/api/`, `app/frontend/src/machines/`, `app/frontend/uno.config.ts`, `e2e/`, or `.routing/`.
