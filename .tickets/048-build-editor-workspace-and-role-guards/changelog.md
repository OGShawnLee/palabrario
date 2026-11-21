# Changelog — Ticket 048: Role Guards, Navigation & Editor Curation Workspace (`/editor`)

## Summary of Changes

1. **Role-Based Route Guards (`app/frontend/src/router/index.ts`)**
   - Extended `RouteMeta` with `allowedRoles?: AccountRole[]`.
   - Updated `router.beforeEach` to check `to.meta.allowedRoles`: authenticated users lacking an allowed role are redirected to `/dictionary` (`{ name: "dictionary" }`).
   - Registered `/editor` (`name: "editor"`, `requiresAuth: true`, `allowedRoles: [AccountRole.RoleEditor, AccountRole.RoleAdmin]`, breadcrumb `Home / Editor`).

2. **TopBar Role-Gated Navigation (`app/frontend/src/components/TopBarDesktopStatus.vue`, `app/frontend/src/components/TopBarMobileMenu.vue`)**
   - Read `currentUser.value?.role` via `useAuth()`.
   - Added `"Editor"` (`/editor`) link for `AccountRole.RoleEditor` and `AccountRole.RoleAdmin`.
   - Added `"Admin"` (`/admin`) link for `AccountRole.RoleAdmin` only.

3. **Editor Curation Workspace (`app/frontend/src/views/EditorView.vue`)**
   - Built a 3-tab monochrome workspace using soft `border-light` cards and hairline `divide-light` dividers:
     - **Review Queue:** Region filter using full names from `REGIONS`, `api.curation.listPendingQueue`, `approvals_count / 3` (`tabular-nums`), `"Your proposal"` badge when `author_id === currentUser.id_user`, and `"Review →"` action opening `ProposalReviewDialog.vue`.
     - **My Proposals:** State filter (`All`, `Draft`, `Approved`, `Hidden`), `api.curation.listMyProposals`, human-readable state badges, and `"Inspect →"` action.
     - **Propose Entry:** Mounts `LexiconProposalForm.vue` and redirects to `My Proposals` with confirmation notice upon submission.
   - Enforced `DESIGN.md` label hygiene (no raw ALL-CAPS enum strings, no `flag_emoji`, no raw dialect codes).

4. **Quorum Review Dialog (`app/frontend/src/components/editor/ProposalReviewDialog.vue`)**
   - Loads `api.curation.getProposalDetail(senseId)` with loading, not-found, and `role="alert"` error states.
   - Displays full lexical detail, examples, vote history (with full region names), and `approvals_count / 3` quorum progress bar.
   - Enforces `RN07` (hides vote form and displays calm notice when `author_id === currentUser.id_user`).
   - Supports `Approve` (notes optional), `Request changes` (notes required), and `Reject` (notes required) via `api.curation.submitVote` with auto-growing `field-sizing: content` textarea.
   - Exposes `RN08` `"Admin override"` controls (`Approve` / `Hide` via `api.curation.adminOverrideState` with auto-growing `reason` textarea) exclusively for `AccountRole.RoleAdmin`.

5. **Multi-Step Proposal Form (`app/frontend/src/components/editor/LexiconProposalForm.vue`)**
   - Implemented as a 3-step wizard (`1. Word & Region` → `2. Definition & Register` → `3. Examples, Media & Concepts`) modeled after `SignUpView.vue`.
   - Supports `New Word + Initial Sense` (`api.dictionary.createWord`) and `Add Sense to Existing Word` (`api.dictionary.searchWords` + `api.dictionary.createSense`).
   - Supports 0..N contextual examples, word/sense image uploads via `api.media.uploadImage`, and linking/creating `SemanticConcept`s via `api.dictionary.listConcepts` / `createConcept`.
   - Uses `field-sizing: content` auto-growing textareas for `etymology`, `friendly_blurb`, `definition`, `cultural_note`, and example `sentence` inputs.

## Verification

Ran `wails3 task check` from `app/` after all edits:

```text
Command exited with code 0.
task: [bindings] wails3 generate bindings -clean=true -ts
 INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 12.5352478s.
task: [check] bun run --cwd frontend type-check ($ vue-tsc --noEmit)
task: [check] bun run --cwd frontend build ($ vite build --mode production)
✓ 2548 modules transformed.
✓ built in 13.09s
task: [check] go build .
```
