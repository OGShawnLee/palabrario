# Ticket 073 — Editorial Word, Sense & Example Editing on Public Entries

## Context
Palabrario's Go backend (`core-service`) and all three frontend API adapters (`HTTPAdapter`, `WailsAdapter`, `MockAdapter`) already implement full editorial CRUD for published entries (`updateWord`, `createSense`, `updateSense`, `deleteSense`, `createExample`, `updateExample`, `deleteExample`) under `RequireRole(EDITOR, ADMIN)`. However, no Vue component currently exposes these actions on `/dictionary/word/:id`, so editors and admins cannot fix typos or add regional senses to a published word from its public page.

## Scope
### Allowed files
- `app/frontend/src/views/WordDetailView.vue`
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue`
- `app/frontend/src/components/dictionary/EditWordDialog.vue` (new)
- `app/frontend/src/components/dictionary/EditSenseDialog.vue` (new)
- `app/frontend/src/api/mock/dictionary.mock.ts` or whichever mock dictionary file implements `IDictionaryAPI` (ONLY if a mock method is missing or buggy during testing; check first)
- `.tickets/073-editorial-public-word-sense-editing/changelog.md`

### Out of scope
- Do NOT edit `core-service/`, `app/app.go`, `app/frontend/uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT show editorial edit buttons on `/dictionary` home (`WordOfTheDayCard` default `editable = false`).
- Do NOT use `window.confirm` or `window.alert`.

## Requirements

### 1. Role-gated editing on `/dictionary/word/:id`
- In `WordDetailView.vue`:
  - Read `currentUser` from `useAuth()`.
  - Compute `canEdit` as `currentUser.value?.role === AccountRole.RoleEditor || currentUser.value?.role === AccountRole.RoleAdmin`.
  - Pass `:editable="canEdit"` to `<WordOfTheDayCard>` and handle `@updated="load"` so any edit/add/delete immediately re-fetches canonical `WordDetail` from `api.dictionary.getWordById(id)`.
- In `WordOfTheDayCard.vue`:
  - Add optional prop `editable?: boolean` (default `false`) and emit `updated: []`.
  - When `editable` is `true`:
    - On each sense card action row (alongside `Add to Studio` and `Report Sense`), render a subtle monochrome `Edit Sense` button (`button-side button--small`) opening `EditSenseDialog` in `"edit"` mode for that sense.
    - Above the senses grid (or in the entry action bar), render a `+ Add Sense` button (`button-side button--small`) opening `EditSenseDialog` in `"create"` mode.
    - In the action footer (alongside `Report Word`), render an `Edit Word` button (`button-side`) opening `EditWordDialog`.
  - When `editable` is `false` (unauthenticated, `LEARNER`, or `/dictionary` Word of the Day), none of these buttons or dialogs are rendered/triggered.

### 2. `EditWordDialog.vue` (`api.dictionary.updateWord`)
- Built with `AppDialog` (`size="md"`, `title="Edit Word"`), matching `ReportContentDialog.vue` and `DESIGN.md` (strict monochrome, `rounded-none`, Sentence case labels, inline `role="alert"` error banner, disabled buttons while saving).
- Loads regions via `api.dictionary.listRegions()` when opened (cached/safe against errors).
- Editable fields matching `UpdateWordRequest` (`pkg/models/dictionary.go`):
  - `lemma` (required text input)
  - `part_of_speech` (required select/input matching existing POS values: `sustantivo`, `verbo`, `adjetivo`, `adverbio`, `modismo`, `interjección`, `expresión` — allow preserving any existing custom POS value too)
  - `gender` (`MALE`, `FEMALE`, `NEUTRAL`, `AMBIGUOUS`)
  - `origin_region_code` (optional select from `listRegions()`, displaying region name only — zero `flag_emoji` or raw codes)
  - `etymology` (optional textarea)
  - `friendly_blurb` (optional textarea)
- Submits `api.dictionary.updateWord(word.id_word, payload)`, emits `saved`, and closes the dialog.

### 3. `EditSenseDialog.vue` (`createSense`, `updateSense`, `deleteSense`, and inline Examples)
- Built with `AppDialog` (`size="lg"`), supports `mode: "edit" | "create"`.
- Loads regions via `api.dictionary.listRegions()` (displaying region `name`, never `flag_emoji` or raw codes).
- Core fields matching `UpdateSenseRequest` / `CreateSenseRequest`:
  - `region_code` (required select from regions)
  - `short_definition` (required text input, max 255 chars)
  - `definition` (required textarea)
  - `cultural_note` (optional textarea)
  - `cefr_level` (`A1`, `A2`, `B1`, `B2`, `C1`, `C2`, `NATIVO`)
  - `usage_frequency` (`EVERYDAY`, `COMMON`, `SLANG`, `RARE`, `ARCHAIC`)
  - `is_primary` (checkbox)
  - `is_taboo_or_vulgar` (checkbox)
- **In `mode="create"`:**
  - Optional initial example inputs (`sentence` + `source`, sent in `examples` array if `sentence.trim().length >= 5`).
  - Calls `api.dictionary.createSense(wordId, payload)`, emits `saved`, closes dialog.
- **In `mode="edit"`:**
  - Saving core sense fields calls `api.dictionary.updateSense(sense.id_sense, payload)`, emits `saved`, closes dialog.
  - **Inline Examples section** (hairline-separated below the sense form):
    - Lists existing `sense.examples` with editable `sentence` and `source` inputs, per-example `Save` (`api.dictionary.updateExample`) and `Remove` (`api.dictionary.deleteExample`) buttons.
    - Inline `Add Example` row (`sentence` min 5 chars + optional `source` + `Add` button calling `api.dictionary.createExample`).
    - Any example mutation updates the local list immediately and emits `saved` so `WordDetailView` stays synced.
  - **Delete Sense section** (hairline-separated at bottom):
    - Two-step inline confirmation (`Delete Sense` → `Confirm Delete` / `Cancel`, calling `api.dictionary.deleteSense(sense.id_sense)`).
    - If `totalSenses <= 1`, disable the delete button with a clear quiet note (`A word must keep at least one sense.`).
    - On successful delete, emits `saved` and closes dialog.

## Deliverables
- New and updated Vue components in scope.
- `.tickets/073-editorial-public-word-sense-editing/changelog.md` summarizing changes and verification output.
