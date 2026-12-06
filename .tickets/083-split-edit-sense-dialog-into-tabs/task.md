# Ticket 083 — Split `EditSenseDialog.vue` into Modular Tab Components

## Context
`app/frontend/src/components/dictionary/EditSenseDialog.vue` has grown to **1,182 lines** — the largest Vue component in the repository. It already has 3 clean, distinct tabs (`01 Details`, `02 Examples`, `03 Media & Concepts`). Splitting those 3 tabs into dedicated sibling components reduces `EditSenseDialog.vue` to a readable ~250–350 line shell while keeping 100% of existing behavior, state machine guards, cropper wiring, and concept linking identical.

## Scope
### Allowed files
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `app/frontend/src/components/dictionary/SenseDetailsTab.vue` (new)
- `app/frontend/src/components/dictionary/SenseExamplesTab.vue` (new)
- `app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue` (new)
- `.tickets/083-split-edit-sense-dialog-into-tabs/changelog.md`

### Out of scope
- Do NOT change any external props or emits of `EditSenseDialog.vue` (`open`, `wordId`, `mode`, `sense`, `proposal`, `totalSenses`, `saved`).
- Do NOT edit `WordOfTheDayCard.vue`, `ProposalReviewDialog.vue`, `uno.config.ts`, `core-service/`, or `e2e/e2e_test.go`.
- Do NOT use `window.confirm`, `window.alert`, `uppercase`, or `font-mono` (Satoshi-only per `.routing/DESIGN.md`).
- Do NOT run `git commit` or `git push`.

## Requirements
1. **Extract `SenseDetailsTab.vue`:**
   - Owns the `01 Details` form template (Region select, Short definition, Detailed definition, Cultural note, CEFR level, Usage frequency, Primary & Taboo checkboxes).
   - Uses clean `defineModel` / typed props + emits (no mutated prop objects).
2. **Extract `SenseExamplesTab.vue`:**
   - Owns the `02 Examples` UI for both `mode === "create"` (initial example sentence + source inputs) and `mode === "edit"` (existing examples inline edit/save/remove + add new example form + error banner).
3. **Extract `SenseMediaConceptsTab.vue`:**
   - Owns the `03 Media & Concepts` UI:
     - Sense 16:9 image preview (`aspect-video object-cover`), upload/replace trigger (wired to `ImageCropDialog`), remove button + `"Image marked for removal — save changes to apply."` notice, and media error banner.
     - Semantic concepts (heteronyms): explicit **Linked concepts (`N`)** with `×` (`aria-label="Unlink concept"`) and **Available concepts** with search + `+ Link` + `+ New concept` inline form.
4. **Slim `EditSenseDialog.vue` shell (`<= 450` lines):**
   - Retains the `AppDialog` shell, tab bar (`01 Details`, `02 Examples`, `03 Media & Concepts`), typed `SenseEditorOperation` state machine, region/concept data loading, `handleSubmit` (`createSense` / `updateSense`), two-step inline `Delete Sense`, and persistent footer.
   - Zero behavioral regressions (in-place refresh preservation, tab reset on open, validation tab-switching to `details`).

## Deliverables
- Refactored `EditSenseDialog.vue` (`<= 450` lines) + 3 new tab components.
- `.tickets/083-split-edit-sense-dialog-into-tabs/changelog.md` including before/after line counts.
