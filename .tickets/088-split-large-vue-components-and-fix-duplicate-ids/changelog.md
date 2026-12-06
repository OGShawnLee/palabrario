# Ticket 088 Changelog — Split `LexiconProposalForm.vue` & `SettingsView.vue` + Eliminate Duplicate HTML `id`s

## Summary of Changes

### 1. Eliminated Duplicate HTML `id="..."` Attributes (`FormField.vue` + 11 Callers)
- Updated [`app/frontend/src/components/FormField.vue`](../../app/frontend/src/components/FormField.vue): renamed prop `id: string` to `fieldId: string` and bound `<label :for="fieldId">`.
- Updated all 47 `<FormField id="...">` / `<FormField :id="...">` usages to `field-id="..."` / `:field-id="..."` across all 11 caller components while leaving every underlying `<input id="...">`, `<textarea id="...">`, and `<select id="...">` untouched:
  - [`EditWordDialog.vue`](../../app/frontend/src/components/dictionary/EditWordDialog.vue)
  - [`ReportContentDialog.vue`](../../app/frontend/src/components/dictionary/ReportContentDialog.vue)
  - [`SenseDetailsTab.vue`](../../app/frontend/src/components/dictionary/SenseDetailsTab.vue)
  - [`ProposalReviewDialog.vue`](../../app/frontend/src/components/editor/ProposalReviewDialog.vue)
  - [`AddToDeckModal.vue`](../../app/frontend/src/components/studio/AddToDeckModal.vue)
  - [`CollectionFormDialog.vue`](../../app/frontend/src/components/studio/CollectionFormDialog.vue)
  - [`DeckFormDialog.vue`](../../app/frontend/src/components/studio/DeckFormDialog.vue)
  - [`SignInView.vue`](../../app/frontend/src/views/auth/SignInView.vue)
  - [`SignUpView.vue`](../../app/frontend/src/views/auth/SignUpView.vue)
  - Extracted step/section components from `LexiconProposalForm.vue` and `SettingsView.vue`

### 2. Split `LexiconProposalForm.vue` (`1,006` → `223` LOC)
- Extracted 3 wizard step components under `app/frontend/src/components/editor/`:
  - [`ProposalStepWordRegion.vue`](../../app/frontend/src/components/editor/ProposalStepWordRegion.vue) (`300` LOC)
  - [`ProposalStepDefinition.vue`](../../app/frontend/src/components/editor/ProposalStepDefinition.vue) (`152` LOC)
  - [`ProposalStepMediaConcepts.vue`](../../app/frontend/src/components/editor/ProposalStepMediaConcepts.vue) (`455` LOC)
- Slimmed [`LexiconProposalForm.vue`](../../app/frontend/src/components/editor/LexiconProposalForm.vue) to `223` LOC (`<= 400` target), preserving step navigation, validation, `Save as Draft` / `Submit Proposal` / `Publish Entry` submission, and `submitted` emit.

### 3. Split `SettingsView.vue` (`1,002` → `53` LOC)
- Extracted 4 section components under `app/frontend/src/components/settings/`:
  - [`SettingsProfileSection.vue`](../../app/frontend/src/components/settings/SettingsProfileSection.vue) (`259` LOC)
  - [`SettingsSecuritySection.vue`](../../app/frontend/src/components/settings/SettingsSecuritySection.vue) (`155` LOC)
  - [`SettingsTicketsSection.vue`](../../app/frontend/src/components/settings/SettingsTicketsSection.vue) (`101` LOC)
  - [`SettingsEditorialSection.vue`](../../app/frontend/src/components/settings/SettingsEditorialSection.vue) (`495` LOC)
- Slimmed [`SettingsView.vue`](../../app/frontend/src/views/SettingsView.vue) to `53` LOC (`<= 200` target).

## Verification Results

| Check | Result | Notes |
| :--- | :--- | :--- |
| 1a. Duplicate static `id="..."` in `app/frontend/src/**/*.vue` | **PASS (`0`)** | Reduced from 11 files / 47 duplicate IDs to 0. |
| 1b. `<FormField` with `id=` or `:id=` | **PASS (`0`)** | Zero remaining matches. |
| 2. Extracted files & shell line counts | **PASS** | `LexiconProposalForm.vue`: `223` LOC (`<= 400`); `SettingsView.vue`: `53` LOC (`<= 200`); all 7 new files present. |
| 3. Forbidden patterns (`window.confirm\|window.alert\|\buppercase\b\|font-mono`) | **PASS (`0`)** | Zero matches across all touched/new `.vue` files. |
| 4a. `bun x vue-tsc --noEmit` | **BLOCKED (exit `2`)** | Zero errors in any Ticket `088` new/modified code; fails due to pre-existing uncommitted diff in `app/frontend/bindings/palabrario/` changing generated DTO classes to `export type`. |
| 4b. `bun test` | **BLOCKED (exit `1`)** | `18 pass, 5 fail, 5 errors` — `SyntaxError: Export named 'AchievementStatus' / 'ArenaQuestion' not found in bindings/palabrario/pkg/models/index.ts`. |
| 4c. `bun run --cwd app/frontend build` | **BLOCKED (exit `1`)** | Fails with 92 `[MISSING_EXPORT]` errors from `bindings/palabrario/pkg/models/index.ts`. |
| 5. Mock E2E suite (`18/18`) | **BLOCKED** | Cannot build `app/frontend/dist` with `VITE_API_MODE=mock` while `app/frontend/bindings/` has the pre-existing broken diff. |
