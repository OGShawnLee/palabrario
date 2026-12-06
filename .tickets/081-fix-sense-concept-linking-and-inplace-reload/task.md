# Ticket 081 — Fix `EditSenseDialog` Semantic Concepts UX, `concept_ids` Hydration & In-Place Reload

## Context
Two bugs affect editing semantic concepts (and examples) inside `EditSenseDialog.vue`:
1. Clicking a concept emits `saved` → `WordDetailView.vue`'s `load()` sets `isLoading.value = true` → `v-if="isLoading"` unmounts `<WordOfTheDayCard>` and `<EditSenseDialog>`, immediately closing the modal!
2. `SenseDetail` and `SenseQuorumItem` do not include `concept_ids`, so `EditSenseDialog.vue` always resets `selectedConceptIds = []` on open and cannot show which concepts are already linked or provide clear unlink vs link actions.

## Scope
### Allowed files
- `sql/queries/dictionary.sql`
- `core-service/internal/db/*.go` (via `sqlc generate`)
- `pkg/models/dictionary.go`
- `pkg/models/curation.go`
- `core-service/internal/service/dictionary_service.go`
- `core-service/internal/service/curation_service.go`
- `app/frontend/bindings/**` (via `wails3 task bindings`)
- `app/frontend/src/api/mock/mock.adapter.ts`
- `app/frontend/src/views/WordDetailView.vue`
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue` (if needed to keep `senseToEdit` synced after background reload)
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `.tickets/081-fix-sense-concept-linking-and-inplace-reload/changelog.md`

### Out of scope
- Do NOT edit `SCHEMA_FINAL.sql`, `app/frontend/uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT touch `.github/workflows/deploy.yml` (already updated by Router).
- Do NOT use `window.confirm`, `window.alert`, or `uppercase` CSS classes.
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. Hydrate `concept_ids` in Backend, `sqlc`, Bindings & Mock
- In `sql/queries/dictionary.sql`:
  - Add `GetConceptIDsBySenseID :many`:
    ```sql
    SELECT id_concept
    FROM concept_mappings
    WHERE id_sense = $1
    ORDER BY id_concept ASC;
    ```
  - Add `GetConceptMappingsByWordID :many`:
    ```sql
    SELECT cm.id_sense, cm.id_concept
    FROM concept_mappings cm
    JOIN senses s ON s.id_sense = cm.id_sense
    WHERE s.id_word = $1
    ORDER BY cm.id_sense ASC, cm.id_concept ASC;
    ```
  - Run `sqlc generate` from repo root.
- In `pkg/models/dictionary.go` (`SenseDetail`) and `pkg/models/curation.go` (`SenseQuorumItem`):
  - Add `ConceptIDs []int \`json:"concept_ids,omitempty"\``.
- In `core-service/internal/service/dictionary_service.go`:
  - Populate `ConceptIDs` in `GetWordDetail` (via `GetConceptMappingsByWordID`) and `getSenseDetailByID` (via `GetConceptIDsBySenseID`). Always initialize to `[]int{}` (non-nil) or `[]int` cleanly.
- In `core-service/internal/service/curation_service.go`:
  - Populate `ConceptIDs` on `Proposal` in `GetProposalDetail` (via `GetConceptIDsBySenseID`).
- Regenerate Wails TypeScript bindings via `wails3 task bindings` from `app/`.
- In `app/frontend/src/api/mock/mock.adapter.ts`:
  - Track linked `concept_ids` on mock senses/proposals when `createWord`, `createSense`, `linkSenseToConcept`, and `unlinkSenseFromConcept` are called, and return `concept_ids` in `getWordById` / `getProposalDetail`.

### 2. In-Place Reload in `WordDetailView.vue` (Never Unmount Open Modals)
- In `app/frontend/src/views/WordDetailView.vue`:
  - Only set `isLoading.value = true` on initial load or when switching to a different word ID (`const isInitialOrDifferentWord = !word.value || word.value.id_word !== id`).
  - When `@updated="load"` refreshes the **same** word in the background, update `word.value` in place without toggling `isLoading` so `<WordOfTheDayCard>` and `<EditSenseDialog>` stay mounted and open!
- In `WordOfTheDayCard.vue`:
  - Ensure `senseToEdit` stays synced with the latest `props.word.senses` item if `props.word` refreshes while `isEditSenseOpen` is `true` (e.g., store `senseToEditId = ref<number | null>(null)` and derive `senseToEdit = computed(() => ...)`).

### 3. Clear Linked vs Available Semantic Concepts UX in `EditSenseDialog.vue`
- Hydrate `selectedConceptIds` from `effectiveSense.value.concept_ids ?? []` when the dialog opens (and do **not** wipe form state or close the dialog on background `word` refreshes while `open.value` remains `true`).
- Replace the ambiguous single button list with two explicit, unmistakable monochrome sections (`rounded-none`, Sentence case):
  1. **Linked concepts (`N`)**:
     - Shows each linked concept as a solid black badge/row (`bg-main text-white`) displaying `concept_key` + description (or `#id` fallback while loading) with an explicit **`×`** unlink button (`aria-label="Unlink concept"`).
     - Quiet empty text (`No concepts linked yet.`) when empty.
  2. **Available concepts**:
     - Search input (`Search concepts...`) + `Search` button + `+ New concept` toggle.
     - Lists unlinked matching concepts as hairline-bordered rows (`bg-white border border-light`) showing `concept_key`, `universal_description`, and an explicit **`+ Link`** button (`button-side button--small`).
- Clicking **`+ Link`** or **`×`** mutates immediately in edit mode (updating `selectedConceptIds` and emitting `saved` without closing the dialog!), or toggles `selectedConceptIds` in create mode.

## Deliverables
- Updated SQL, `sqlc`, Go services, Wails bindings, MockAdapter, and Vue components in scope.
- `.tickets/081-fix-sense-concept-linking-and-inplace-reload/changelog.md`.
