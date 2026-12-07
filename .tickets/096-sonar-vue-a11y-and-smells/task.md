# Ticket 096 — SonarCloud Remediation: Vue Accessibility Bugs (55) & Template/Script Smells (37)

## Goal
Resolve ALL 92 SonarCloud issues across the 35 `.vue` files in `app/frontend/src/`, including ALL 50 `Web:InputWithoutLabelCheck` Bugs, ALL 5 `Web:MouseEventWithoutKeyboardEquivalentCheck` Bugs, ALL 11 `Web:S6819` ARIA-to-semantic-HTML smells, `Web:S6853`, `Web:S6807`, and all TypeScript smells inside `.vue` scripts.

## Scope
ONLY modify `.vue` files listed in the inventory below under `app/frontend/src/` and write `.tickets/096-sonar-vue-a11y-and-smells/changelog.md`.
Do NOT modify `.ts` files, `uno.config.ts`, or backend files.

## Critical Guardrails
1. **Zero visual or E2E selector regressions:** Do NOT remove or rename existing `id`, `placeholder`, button labels, or DOM hooks used by `e2e/` tests.
2. **How to fix `Web:InputWithoutLabelCheck` (50 Bugs):** Because `<FormField label="...">` renders `<label>` inside the child component, SonarCloud cannot associate it statically across Vue slots. Add an explicit matching `aria-label="..."` attribute directly onto every flagged `<input>`, `<select>`, and `<textarea>` (and if line 368 of `ProposalStepMediaConcepts.vue` lacks an `id`, give it both an `id` and matching `aria-label`). Keep visual rendering 100% identical!
3. **How to fix `Web:MouseEventWithoutKeyboardEquivalentCheck` (5 Bugs):**
   - In `SearchModal.vue`: for `@mouseenter` add matching `@focus` (or on clickable non-button elements add `@keydown.enter` / use semantic `<button>`).
   - In `DictionaryCollectionsSection.vue`: add matching keyboard equivalents (`@focus` / `@blur` or `@keydown.enter`) alongside mouse event handlers without breaking click navigation.
4. **How to fix `Web:S6819` (11 Smells):**
   - Replace `role="status"` on `<div>`/`<p>` with `<output>` (preserving exact UnoCSS classes and `aria-live="polite"` if present).
   - Replace `role="group"` on `<div>` with `<fieldset class="border-0 p-0 m-0 ...">` (preserving exact layout classes and zero browser default border/padding!).
5. **How to fix `typescript:S3358`, `S3776`, `S6582`, `S6644`, `S6551`, `S3863`, `S7785`, `S8786`:**
   - Extract nested ternaries (`S3358`) and high-complexity functions (`EditSenseDialog.vue` `S3776`) into clean local helper functions.
   - Replace `String(err)` / template-literal unknown stringification (`S6551`) with safe helper `err instanceof Error ? err.message : String(...)` or proper typed narrowing.
   - Merge duplicate imports (`AppBreadcrumb.vue` `S3863`).
   - Preserve all monochrome DESIGN.md rules (Satoshi-only, zero `flag_emoji`, zero `window.alert`/`window.confirm`).

## Exact SonarCloud Issue Inventory (92 issues across 35 `.vue` files)
### `app/frontend/src/components/SearchModal.vue` (5 issues)
- L168: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L268: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Add an "id" attribute to this input field and associate it with a label.
- L417: `[BUG/MAJOR] Web:MouseEventWithoutKeyboardEquivalentCheck` — Add a 'onKeyDown|onKeyUp' attribute to this <div> tag.
- L452: `[BUG/MAJOR] Web:MouseEventWithoutKeyboardEquivalentCheck` — Add a 'onKeyDown|onKeyUp' attribute to this <div> tag.
- L488: `[BUG/MAJOR] Web:MouseEventWithoutKeyboardEquivalentCheck` — Add a 'onKeyDown|onKeyUp' attribute to this <div> tag.

### `app/frontend/src/components/admin/AdminEditorRequestsTab.vue` (2 issues)
- L131: `[SMELL/MAJOR] typescript:S6644` — Unnecessary use of conditional expression for default assignment.
- L164: `[SMELL/MAJOR] Web:S6819` — Use <address> or <details> or <fieldset> or <optgroup> instead of the group role to ensure accessibility across all devices.

### `app/frontend/src/components/admin/AdminReportsTab.vue` (3 issues)
- L141: `[SMELL/MAJOR] typescript:S6644` — Unnecessary use of conditional expression for default assignment.
- L173: `[SMELL/MAJOR] Web:S6819` — Use <address> or <details> or <fieldset> or <optgroup> instead of the group role to ensure accessibility across all devices.
- L295: `[SMELL/MAJOR] Web:S6853` — A form label must be associated with a control and have accessible text.

### `app/frontend/src/components/admin/AdminTicketsTab.vue` (3 issues)
- L135: `[SMELL/MAJOR] typescript:S6644` — Unnecessary use of conditional expression for default assignment.
- L137: `[SMELL/MAJOR] typescript:S6644` — Unnecessary use of conditional expression for default assignment.
- L199: `[SMELL/MAJOR] Web:S6819` — Use <address> or <details> or <fieldset> or <optgroup> instead of the group role to ensure accessibility across all devices.

### `app/frontend/src/components/admin/AdminUsersTab.vue` (2 issues)
- L101: `[SMELL/MAJOR] typescript:S7785` — Prefer top-level await over an async function `loadUsers` call.
- L196: `[SMELL/MAJOR] Web:S6819` — Use <address> or <details> or <fieldset> or <optgroup> instead of the group role to ensure accessibility across all devices.

### `app/frontend/src/components/arena/ArenaQuestionStage.vue` (1 issues)
- L137: `[SMELL/MAJOR] Web:S6819` — Use <progress> instead of the progressbar role to ensure accessibility across all devices.

### `app/frontend/src/components/dictionary/DictionaryCollectionsSection.vue` (2 issues)
- L112: `[BUG/MAJOR] Web:MouseEventWithoutKeyboardEquivalentCheck` — Add a 'onKeyDown|onKeyUp' attribute to this <li> tag.
- L167: `[BUG/MAJOR] Web:MouseEventWithoutKeyboardEquivalentCheck` — Add a 'onKeyDown|onKeyUp' attribute to this <li> tag.

### `app/frontend/src/components/dictionary/EditSenseDialog.vue` (4 issues)
- L198: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 31 to the 15 allowed.
- L207: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L209: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L211: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.

### `app/frontend/src/components/dictionary/EditWordDialog.vue` (6 issues)
- L200: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L212: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L225: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L239: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L253: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L264: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/dictionary/ReportContentDialog.vue` (2 issues)
- L174: `[SMELL/MAJOR] Web:S6819` — Use <input> instead of the radio role to ensure accessibility across all devices.
- L210: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/dictionary/SenseDetailsTab.vue` (6 issues)
- L35: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L49: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L62: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L76: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L89: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L101: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue` (3 issues)
- L283: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Add an "id" attribute to this input field and associate it with a label.
- L290: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Add an "id" attribute to this input field and associate it with a label.
- L311: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Add an "id" attribute to this input field and associate it with a label.

### `app/frontend/src/components/editor/LexiconProposalForm.vue` (1 issues)
- L151: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.

### `app/frontend/src/components/editor/ProposalReviewDialog.vue` (4 issues)
- L183: `[SMELL/MAJOR] typescript:S6644` — Unnecessary use of conditional expression for default assignment.
- L206: `[SMELL/MAJOR] typescript:S6644` — Unnecessary use of conditional expression for default assignment.
- L592: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L676: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/editor/ProposalStepDefinition.vue` (3 issues)
- L47: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L59: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L125: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/editor/ProposalStepMediaConcepts.vue` (3 issues)
- L339: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L348: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L368: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Add an "id" attribute to this input field and associate it with a label.

### `app/frontend/src/components/editor/ProposalStepWordRegion.vue` (7 issues)
- L96: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L174: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L185: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L197: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L231: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L244: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L254: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/settings/SettingsEditorialSection.vue` (2 issues)
- L373: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L395: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/settings/SettingsProfileSection.vue` (2 issues)
- L198: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L216: `[SMELL/MAJOR] Web:S6819` — Use <input> instead of the radio role to ensure accessibility across all devices.

### `app/frontend/src/components/settings/SettingsSecuritySection.vue` (3 issues)
- L75: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L92: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L105: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/settings/SettingsTicketsSection.vue` (1 issues)
- L66: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/studio/AddToDeckModal.vue` (1 issues)
- L326: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/studio/CollectionFormDialog.vue` (2 issues)
- L145: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L157: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/studio/DeckFormDialog.vue` (2 issues)
- L138: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L150: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/components/ui/AppBreadcrumb.vue` (2 issues)
- L2: `[SMELL/MAJOR] typescript:S3863` — 'vue' imported multiple times.
- L9: `[SMELL/MAJOR] typescript:S3863` — 'vue' imported multiple times.

### `app/frontend/src/views/CollectionDetailView.vue` (1 issues)
- L35: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/views/DeckDetailView.vue` (1 issues)
- L36: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/views/DictionaryView.vue` (2 issues)
- L34: `[SMELL/MAJOR] Web:S6807` — The attribute "aria-controls" is required by the role "combobox".
- L34: `[SMELL/MAJOR] Web:S6819` — Use <input> or <select> instead of the combobox role to ensure accessibility across all devices.

### `app/frontend/src/views/EditorView.vue` (2 issues)
- L319: `[SMELL/MAJOR] Web:S6819` — Use <address> or <details> or <fieldset> or <optgroup> instead of the group role to ensure accessibility across all devices.
- L420: `[SMELL/MAJOR] Web:S6819` — Use <address> or <details> or <fieldset> or <optgroup> instead of the group role to ensure accessibility across all devices.

### `app/frontend/src/views/StudioView.vue` (1 issues)
- L67: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.

### `app/frontend/src/views/auth/SignInView.vue` (5 issues)
- L19: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L20: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L41: `[SMELL/MAJOR] Web:S6819` — Use <output> instead of the status role to ensure accessibility across all devices.
- L57: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L60: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/views/auth/SignUpView.vue` (5 issues)
- L10: `[SMELL/MAJOR] typescript:S8786` — Simplify this regular expression to reduce its runtime, as it has super-linear performance due to backtracking.
- L106: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L112: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L115: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.
- L118: `[BUG/MAJOR] Web:InputWithoutLabelCheck` — Associate a valid label to this input field.

### `app/frontend/src/views/studio/StudioCollectionDetailView.vue` (1 issues)
- L51: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/views/studio/StudioDeckDetailView.vue` (1 issues)
- L52: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/views/studio/StudyRoundView.vue` (1 issues)
- L150: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 25 to the 15 allowed.

