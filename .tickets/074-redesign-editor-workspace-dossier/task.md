# Ticket 074 — Redesign `/editor` (`EditorView.vue`) as Editorial Dossier

## Context
Ticket `072` redesigned `/admin` (`AdminView.vue`) into the Swiss-editorial **Governance Dossier** layout (2-column desktop left numbered rail, horizontally scrollable mobile numbered tabs, `#FFFFFF` hairline-ruled dossier sheets, hairline underline filter bars). `/editor` (`EditorView.vue` and `LexiconProposalForm.vue`) still uses the old stacked black box tabs and boxed region/state filter buttons. We want `/editor` to adopt the exact same dossier layout language so `/admin` and `/editor` feel like one cohesive governance suite.

## Scope
### Allowed files
- `app/frontend/src/views/EditorView.vue`
- `app/frontend/src/components/editor/LexiconProposalForm.vue`
- `.tickets/074-redesign-editor-workspace-dossier/changelog.md`

### Out of scope
- Do NOT edit `app/frontend/src/components/editor/ProposalReviewDialog.vue`, `app/frontend/uno.config.ts`, `core-service/`, `app/app.go`, or `e2e/e2e_test.go`.
- Do NOT add new packages or non-monochrome colors.

## Requirements
Follow `.routing/DESIGN.md` strictly (monochrome `#FAFAFA`/`#FFFFFF`/`#F5F5F5`/`#000000`/`#E5E5E5`, `rounded-none` everywhere, Sentence case labels—zero `uppercase` CSS classes, zero `flag_emoji` or raw dialect codes). Match the visual system just implemented in `app/frontend/src/views/AdminView.vue`.

### 1. `EditorView.vue` — Dossier Shell
- **Desktop (`lg:`):** Two-column layout (`lg:grid lg:grid-cols-[220px_1fr] lg:gap-10 items-start`) inside `max-w-6xl w-full mx-auto px-4 pt-6 pb-20`:
  - **Left Rail (`hidden lg:flex flex-col`):**
    - Eyebrow: `Editorial index`
    - Numbered vertical `role="tablist"` (`aria-label="Editor workspace sections"`) with `role="tab"` and `:aria-selected`:
      - `01` `Review Queue` (with quiet tabular count `(n)`)
      - `02` `My Proposals` (with quiet tabular count `(n)`)
      - `03` `Propose Entry`
    - Active tab: `#FFFFFF` background, `2px` solid `#000000` left vertical bar (`border-l-2 border-main`), bold `#000000` text, hairline bottom divider. Inactive tabs: `#525252` hover `#000000`.
    - Bottom rail caption: `Palabrario / Editor` and `Editorial governance`.
  - **Mobile (`lg:hidden`):**
    - Horizontally scrollable numbered tab bar (`overflow-x-auto flex gap-6 border-b border-light`), quiet numeral (`01`..`03`) stacked above label, `2px` solid `#000000` bottom indicator on active tab.
    - Keep `role="tab"` on tab buttons so `TestE2E_EditorRoleAccess` (`[role="tab"]` containing `"Propose Entry"`) works seamlessly at any viewport.
- **Dossier Header (above active tab):**
  - Top row: active section eyebrow (`01 / Review Queue`, `02 / My Proposals`, `03 / Propose Entry`) on the left, section subtitle (`Quorum verification`, `Personal submissions`, `Lexicon authoring`) on the right.
  - Main row: `<h1>` `Editor Workspace` (`text-4xl sm:text-5xl font-black tracking-tight text-main leading-tight`) on the left (preserves `TestE2E_EditorRoleAccess`), large quiet tabular numeral (`01`–`03`, `text-4xl sm:text-5xl font-bold text-dull tabular-nums`) on the right.

### 2. Hairline Underline Filter Bars & Unified `#FFFFFF` Dossier Sheets
- **Review Queue (`01`):**
  - Replace the 9 boxed region filter buttons (`All regions`, `Mexico`, `Spain`, …) with a horizontally scrollable hairline underline filter bar (`border-b border-light flex gap-5 overflow-x-auto`, active item bold `#000000` with `border-b-2 border-main -mb-px pb-2.5`, inactive `#737373` hover `#000000`, `whitespace-nowrap`).
  - Render queue items inside a single `#FFFFFF` hairline-ruled dossier sheet (`bg-white border border-light divide-y divide-light rounded-none`) instead of separate floating boxes. Each row preserves all existing fields: bold lemma, CEFR + Region + Frequency badges, short definition, part-of-speech & author handle, tabular quorum progress (`X / 3 approvals`), and `Review →` button (or `View →` / own-proposal indicator as before).
  - Keep loading, error, and empty states cleanly framed inside a `#FFFFFF` sheet (`border border-light p-8`).
- **My Proposals (`02`):**
  - Replace the 4 boxed state filter buttons (`All`, `Draft`, `Approved`, `Hidden`) with the same hairline underline filter bar.
  - Render proposal items inside a unified `#FFFFFF` hairline-ruled dossier sheet (`bg-white border border-light divide-y divide-light rounded-none`), preserving all existing fields, status pill, quorum progress, and `Review →` / `View →` action.
- **Propose Entry (`03`) & `LexiconProposalForm.vue`:**
  - Ensure `LexiconProposalForm.vue` sits cleanly in a `#FFFFFF` hairline-ruled dossier sheet (`bg-white border border-light p-6 sm:p-8 rounded-none`) with numbered section headers (`01 / ...`, `02 / ...`, `03 / ...`) and zero `uppercase` classes, while keeping `"Lemma"` label and all existing form validation, region/concept pickers, example inputs, and submit flow intact.

## Deliverables
- Updated `EditorView.vue` and `LexiconProposalForm.vue`.
- `.tickets/074-redesign-editor-workspace-dossier/changelog.md` summarizing changes and verification results.
