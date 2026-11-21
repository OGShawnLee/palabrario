# 048 — Spec: Role Guards, Navigation & Editor Curation Workspace (`/editor`)

- [x] `router/index.ts` enforces `meta.allowedRoles` and registers `/editor` (`EDITOR` and `ADMIN` only) with `Home / Editor` breadcrumb.
- [x] `TopBarDesktopStatus.vue` and `TopBarMobileMenu.vue` expose `"Editor"` (`EDITOR`/`ADMIN`) and `"Admin"` (`ADMIN` only) links cleanly.
- [x] `EditorView.vue` implements Review Queue, My Proposals, and Propose Entry tabs strictly via `@/api` (`api.curation`, `api.dictionary`, `api.media`) with loading, empty, and `role="alert"` error states.
- [x] `ProposalReviewDialog.vue` enforces `RN07` (no self-vote), requires notes for `REQUEST_CHANGES`/`REJECT`, displays `RN06` `approvals_count / 3` progress, and exposes `RN08` Admin override controls only for `ADMIN`.
- [x] `LexiconProposalForm.vue` implements a multi-step proposal flow (mode/word & region -> definition & register -> examples/media/concepts), supports creating words/senses/examples, linking/creating `SemanticConcept`s, uploading images via `api.media.uploadImage`, and uses auto-growing textareas (`field-sizing: content`) for long inputs.
- [x] All tabs, status badges, frequencies, genders, and review decisions render human-readable Title/Sentence case labels (no raw ALL-CAPS enum strings like `DRAFT`, `EVERYDAY`, `REQUEST_CHANGES`), zero `@bindings/palabrario/app/app` imports exist in views/components, zero `flag_emoji` or raw dialect codes are rendered, and `DESIGN.md` soft `border-light` monochrome rules are respected.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/048-build-editor-workspace-and-role-guards/changelog.md` exists and is populated.
