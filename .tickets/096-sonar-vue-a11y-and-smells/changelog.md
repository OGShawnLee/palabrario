# Changelog — Ticket 096: SonarCloud Remediation (Vue Accessibility Bugs & Template/Script Smells)

Resolved all 92 SonarCloud issues across 35 `.vue` files under `app/frontend/src/`, preserving all existing DOM IDs, placeholders, button labels, E2E hooks, and DESIGN.md monochrome styling. No `.ts` files, `uno.config.ts`, or backend files were modified.

## Summary by Rule Category

- **`Web:InputWithoutLabelCheck` (50 Bugs):** Added explicit matching `aria-label` attributes directly onto every flagged `<input>`, `<select>`, and `<textarea>` (and added `id` attributes where missing on `SearchModal.vue`, `SenseMediaConceptsTab.vue`, and `ProposalStepMediaConcepts.vue`, plus an `sr-only` `<label>` in `SearchModal.vue`).
- **`Web:MouseEventWithoutKeyboardEquivalentCheck` (5 Bugs):** Added `tabindex="0"`, `@focus`, and `@keydown.enter.prevent` in `SearchModal.vue`, and `tabindex="0"`, `@keydown.enter.prevent`, and `@keydown.space.prevent` on clickable `<li>` items in `DictionaryCollectionsSection.vue`.
- **`Web:S6819` (11 Smells) & `Web:S6807` (1 Smell) & `Web:S6853` (1 Smell):**
  - Replaced `role="group"` containers with semantic `<fieldset class="border-0 ... p-0 m-0">` (preserving bottom borders where present) in `AdminEditorRequestsTab.vue`, `AdminReportsTab.vue`, `AdminTicketsTab.vue`, `AdminUsersTab.vue`, and `EditorView.vue`.
  - Replaced `role="status"` with `<output>` in `SignInView.vue`.
  - Replaced `role="progressbar"` with `<progress>` in `ArenaQuestionStage.vue`.
  - Replaced `role="radio"` buttons with `<fieldset>` + `<input type="radio" class="sr-only">` inside `<label>` cards in `ReportContentDialog.vue` and `SettingsProfileSection.vue`.
  - Replaced `role="combobox"` + `:aria-expanded` on the search modal trigger button with `aria-haspopup="dialog"` in `DictionaryView.vue` (resolving both `Web:S6807` and `Web:S6819`).
  - Changed the unassociated `<label>` for the moderation outcome button group to `<span>` in `AdminReportsTab.vue` (`Web:S6853`).
- **TypeScript Smells in `.vue` `<script setup>` (24 Smells):**
  - `typescript:S3776` (Cognitive Complexity): Refactored `handleSubmit` in `EditSenseDialog.vue` using `validateSenseDetails` and `runSaveSense`, and refactored `handleKeydown` in `StudyRoundView.vue` using `isEditableTarget` and `handleQuestionKeydown`.
  - `typescript:S3358` (Nested Ternaries): Extracted `validateSenseDetails` (`EditSenseDialog.vue`), `formatSubmissionNotice` (`LexiconProposalForm.vue`), and `if/else` narrowing in `getSafeRedirectTarget` (`SignInView.vue`).
  - `typescript:S6582` (Optional Chaining): Simplified null checks in `SearchModal.vue`, `StudioView.vue`, and `SignInView.vue`.
  - `typescript:S6644` (Conditional Default Assignment): Simplified `trimmed ? trimmed : null` to `trimmed || null` in `AdminEditorRequestsTab.vue`, `AdminReportsTab.vue`, `AdminTicketsTab.vue`, and `ProposalReviewDialog.vue`.
  - `typescript:S6551` (Object Stringification): Added typed `extractErrorMessage(err: unknown)` helper in `CollectionDetailView.vue`, `DeckDetailView.vue`, `StudioCollectionDetailView.vue`, and `StudioDeckDetailView.vue`.
  - `typescript:S3863` (Duplicate Import): Consolidated `computed` and `ref` imports from `"vue"` into the `<script lang="ts">` block in `AppBreadcrumb.vue`.
  - `typescript:S7785` (Top-Level Async Call): Wrapped `void loadUsers()` in `onMounted` in `AdminUsersTab.vue`.
  - `typescript:S8786` (Regex Backtracking): Updated `EMAIL_REGEX` to `/^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/` in `SignUpView.vue`.

## Modified Files (35 `.vue` files)

- `app/frontend/src/components/SearchModal.vue`
- `app/frontend/src/components/admin/AdminEditorRequestsTab.vue`
- `app/frontend/src/components/admin/AdminReportsTab.vue`
- `app/frontend/src/components/admin/AdminTicketsTab.vue`
- `app/frontend/src/components/admin/AdminUsersTab.vue`
- `app/frontend/src/components/arena/ArenaQuestionStage.vue`
- `app/frontend/src/components/dictionary/DictionaryCollectionsSection.vue`
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `app/frontend/src/components/dictionary/EditWordDialog.vue`
- `app/frontend/src/components/dictionary/ReportContentDialog.vue`
- `app/frontend/src/components/dictionary/SenseDetailsTab.vue`
- `app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue`
- `app/frontend/src/components/editor/LexiconProposalForm.vue`
- `app/frontend/src/components/editor/ProposalReviewDialog.vue`
- `app/frontend/src/components/editor/ProposalStepDefinition.vue`
- `app/frontend/src/components/editor/ProposalStepMediaConcepts.vue`
- `app/frontend/src/components/editor/ProposalStepWordRegion.vue`
- `app/frontend/src/components/settings/SettingsEditorialSection.vue`
- `app/frontend/src/components/settings/SettingsProfileSection.vue`
- `app/frontend/src/components/settings/SettingsSecuritySection.vue`
- `app/frontend/src/components/settings/SettingsTicketsSection.vue`
- `app/frontend/src/components/studio/AddToDeckModal.vue`
- `app/frontend/src/components/studio/CollectionFormDialog.vue`
- `app/frontend/src/components/studio/DeckFormDialog.vue`
- `app/frontend/src/components/ui/AppBreadcrumb.vue`
- `app/frontend/src/views/CollectionDetailView.vue`
- `app/frontend/src/views/DeckDetailView.vue`
- `app/frontend/src/views/DictionaryView.vue`
- `app/frontend/src/views/EditorView.vue`
- `app/frontend/src/views/StudioView.vue`
- `app/frontend/src/views/auth/SignInView.vue`
- `app/frontend/src/views/auth/SignUpView.vue`
- `app/frontend/src/views/studio/StudioCollectionDetailView.vue`
- `app/frontend/src/views/studio/StudioDeckDetailView.vue`
- `app/frontend/src/views/studio/StudyRoundView.vue`
