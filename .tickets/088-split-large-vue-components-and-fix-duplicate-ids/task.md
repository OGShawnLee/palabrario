# Ticket 088 — Split `LexiconProposalForm.vue` & `SettingsView.vue` + Eliminate Duplicate HTML `id`s (SonarCloud)

## Context
Two high-value code quality cleanups:
1. **SonarCloud duplicate HTML `id` warnings across the entire Vue codebase:** `app/frontend/src/components/FormField.vue` names its label-target prop `id`, so every form writes `<FormField id="foo"><input id="foo" /></FormField>` — causing static HTML/Vue analyzers (SonarCloud) to flag **47 duplicate `id="..."` attributes** across 11 components. Renaming `FormField`'s prop from `id` to `fieldId` (`field-id="..."` in templates) eliminates every duplicate `id` while keeping every `<input id="...">` unchanged for accessibility and E2E selectors.
2. **Remaining 1,000+ LOC Vue files:** After Ticket `083` slimmed `EditSenseDialog.vue` (`1,182 → 434` LOC), the last two giant Vue files are:
   - `app/frontend/src/components/editor/LexiconProposalForm.vue` (`1,006` lines — 3 wizard steps)
   - `app/frontend/src/views/SettingsView.vue` (`1,002` lines — 4 independent settings sections)

## Scope
### Allowed files
- `app/frontend/src/components/FormField.vue`
- All existing Vue callers of `FormField`:
  - `app/frontend/src/components/dictionary/EditWordDialog.vue`
  - `app/frontend/src/components/dictionary/ReportContentDialog.vue`
  - `app/frontend/src/components/dictionary/SenseDetailsTab.vue`
  - `app/frontend/src/components/dictionary/SenseExamplesTab.vue`
  - `app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue`
  - `app/frontend/src/components/editor/ProposalReviewDialog.vue`
  - `app/frontend/src/components/studio/AddToDeckModal.vue`
  - `app/frontend/src/components/studio/CollectionFormDialog.vue`
  - `app/frontend/src/components/studio/DeckFormDialog.vue`
  - `app/frontend/src/views/auth/SignInView.vue`
  - `app/frontend/src/views/auth/SignUpView.vue`
- `LexiconProposalForm` split:
  - `app/frontend/src/components/editor/LexiconProposalForm.vue`
  - `app/frontend/src/components/editor/ProposalStepWordRegion.vue` (new)
  - `app/frontend/src/components/editor/ProposalStepDefinition.vue` (new)
  - `app/frontend/src/components/editor/ProposalStepMediaConcepts.vue` (new)
- `SettingsView` split:
  - `app/frontend/src/views/SettingsView.vue`
  - `app/frontend/src/components/settings/SettingsProfileSection.vue` (new)
  - `app/frontend/src/components/settings/SettingsSecuritySection.vue` (new)
  - `app/frontend/src/components/settings/SettingsTicketsSection.vue` (new)
  - `app/frontend/src/components/settings/SettingsEditorialSection.vue` (new)
- `.tickets/088-split-large-vue-components-and-fix-duplicate-ids/changelog.md`

### Out of scope
- Do NOT change any `<input id="...">`, `<textarea id="...">`, or `<select id="...">` values (E2E tests rely on them).
- Do NOT edit `core-service/`, `image-service/`, `SCHEMA_FINAL.sql`, `uno.config.ts`, or `e2e/`.
- Do NOT use `window.confirm`, `window.alert`, `uppercase`, or `font-mono` (Satoshi-only per `.routing/DESIGN.md`).
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. Fix Duplicate `id`s Everywhere via `FormField.vue`
- Update `app/frontend/src/components/FormField.vue`:
  - Replace prop `id: string` with `fieldId: string`, and bind `<label :for="fieldId">`.
- Update **every** `<FormField id="...">` / `<FormField :id="...">` across all Vue components in `app/frontend/src/` to `<FormField field-id="...">` / `<FormField :field-id="...">`.
- Ensure zero duplicate static `id="..."` attributes exist inside any `.vue` file in `app/frontend/src/` (and also ensure new extracted components never reuse the same `id` twice).

### 2. Split `LexiconProposalForm.vue` (`1,006` → `<= 400` lines)
- Extract 3 focused step components under `app/frontend/src/components/editor/`:
  - **`ProposalStepWordRegion.vue`**: Step 1 (`01 / Word & Region` — mode toggle `New Word + Initial Sense` / `Add Sense to Existing Word`, existing-word search & select, lemma/POS/gender, optional etymology/blurb/origin region, sense region).
  - **`ProposalStepDefinition.vue`**: Step 2 (`02 / Definition & Register` — short definition, full definition, CEFR level, usage frequency, primary/taboo checkboxes, cultural note).
  - **`ProposalStepMediaConcepts.vue`**: Step 3 (`03 / Examples, Media & Concepts` — dynamic examples list with add/remove, Word & Sense 16:9 image uploaders wired to `ImageCropDialog`, semantic concept search/select/create).
- Keep `LexiconProposalForm.vue` as a clean wizard shell (`<= 400` lines) owning step navigation, validation, API submission (`Save as Draft` vs `Submit Proposal` / `Publish Entry`), and preserving all existing props/emits (`submitted`).

### 3. Split `SettingsView.vue` (`1,002` → `<= 200` lines)
- Extract 4 focused section components under `app/frontend/src/components/settings/`:
  - **`SettingsProfileSection.vue`**: Section 1 (Profile, avatar upload/remove, display name, anchor dialect).
  - **`SettingsSecuritySection.vue`**: Section 2 (Change password).
  - **`SettingsTicketsSection.vue`**: Section 3 (Invitation ticket redemption).
  - **`SettingsEditorialSection.vue`**: Section 4 (Editorial access & Editor application with upload-only academic credential and safe preview guards).
- Keep `SettingsView.vue` as a clean layout shell (`<= 200` lines) mounting all 4 sections with zero behavioral, visual, or E2E regressions.

## Deliverables
- Updated `FormField.vue` + all callers with zero duplicate `id="..."` attributes.
- Slimmed `LexiconProposalForm.vue` (`<= 400` LOC) + 3 step components.
- Slimmed `SettingsView.vue` (`<= 200` LOC) + 4 section components.
- `.tickets/088-split-large-vue-components-and-fix-duplicate-ids/changelog.md` with before/after line counts and verification outputs.
