# 048 — Role Guards, Navigation & Editor Curation Workspace (`/editor`)

| Field | Value |
| :--- | :--- |
| **ID** | 048 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 2 of 5 for the Editor, Admin & Settings suite (`047`–`051`; depends on `047`). Adds role-based route guards (`meta.allowedRoles`), surfaces role-gated `"Editor"` and `"Admin"` navigation links in `TopBar`, and builds the `/editor` workspace (`EditorView.vue`) for `EDITOR` and `ADMIN` users: Quorum Review Queue (`CU07`, `RN06`, `RN07`, `RN08`), My Proposals, and Lexicon Authoring (`CU06`, `UploadImage`, `SemanticConcept` heteronym linking).

## Scope

May create or edit:
- `app/frontend/src/router/index.ts` (add `meta.allowedRoles` guard + register `/editor`)
- `app/frontend/src/components/TopBarDesktopStatus.vue` (show role-gated `"Editor"` and `"Admin"` links)
- `app/frontend/src/components/TopBarMobileMenu.vue` (show role-gated `"Editor"` and `"Admin"` links)
- `app/frontend/src/views/EditorView.vue` (create: 3-tab Editor workspace: `Review Queue`, `My Proposals`, `Propose Entry`)
- `app/frontend/src/components/editor/ProposalReviewDialog.vue` (create: quorum progress `approvals_count / 3`, vote history, `Approve` / `Request Changes` / `Reject` form with `RN07` self-vote guard, and `Admin` `RN08` override controls)
- `app/frontend/src/components/editor/LexiconProposalForm.vue` (create: propose new word or add sense to existing word, attach examples, link/create heteronym concepts, upload word/sense images via `api.media.uploadImage`)
- `.tickets/048-build-editor-workspace-and-role-guards/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- `app/frontend/src/api/`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/curation_service.md](../../.routing/services/curation_service.md) (`RN06`, `RN07`, `RN08`, `SenseQuorumItem`, `SenseQuorumDetail`, `SubmitVoteRequest`, `AdminOverrideStateRequest`).
- [.routing/services/dictionary_service.md](../../.routing/services/dictionary_service.md) (`CreateWordProposalRequest`, `CreateSenseRequest`, `CreateExampleInput`, `SemanticConcept`).
- [app/frontend/src/data/regions.ts](../../app/frontend/src/data/regions.ts) (full region names only; never render `flag_emoji` or raw dialect codes).
- [app/frontend/src/components/ui/AppDialog.vue](../../app/frontend/src/components/ui/AppDialog.vue), [app/frontend/src/composables/useAuth.ts](../../app/frontend/src/composables/useAuth.ts).

## Task

1. **Role-Based Route Guard & TopBar Navigation:**
   - Extend `RouteMeta` / `router.beforeEach` in `router/index.ts` to check `to.meta.allowedRoles?: AccountRole[]`: if authenticated user's `role` is not in `allowedRoles`, redirect cleanly to `/dictionary`.
   - Register `/editor` (`name: "editor"`, `requiresAuth: true`, `allowedRoles: [AccountRole.RoleEditor, AccountRole.RoleAdmin]`, `Home / Editor` breadcrumb).
   - Update `TopBarDesktopStatus.vue` and `TopBarMobileMenu.vue` to show `"Editor"` (`/editor`) when `currentUser.role` is `EDITOR` or `ADMIN`, and `"Admin"` (`/admin`) when `currentUser.role === ADMIN`.

2. **Build `EditorView.vue` (Soft `border-light` Cards, Human-Readable Labels & Swiss-Broadsheet Hierarchy):**
   - **Label Hygiene (`DESIGN.md`):** Never render raw enum codes or literal ALL-CAPS labels on tabs, badges, states, frequencies, genders, or vote decisions (`DRAFT` -> `Draft`, `APPROVED` -> `Approved`, `HIDDEN` -> `Hidden`, `EVERYDAY` -> `Everyday`, `REQUEST_CHANGES` -> `Request changes`, `ROLE_EDITOR` -> `Editor`). Only `CEFR` stays uppercase as an acronym.
   - Tab 1 — **Review Queue:** Filter by region (`REGIONS`), list `api.curation.listPendingQueue(region)` showing lemma, full `region_name`, `cefr_level` (`badge-main`), `approvals_count / 3` (`tabular-nums`), author `@author_user_name`, `"Your proposal"` badge when `author_id === currentUser.id_user`, and `"Review →"` button opening `ProposalReviewDialog.vue`.
   - Tab 2 — **My Proposals:** Filter by state (`All`, `Draft`, `Approved`, `Hidden`) via `api.curation.listMyProposals(state)`, displaying feedback/votes count, mapped human-readable state badge, and `"Inspect →"` action.
   - Tab 3 — **Propose Entry:** Mount `LexiconProposalForm.vue`.

3. **Build `LexiconProposalForm.vue` (3-Step Form + Auto-Growing Textareas):**
   - Structure as a clean **3-step wizard** (`<ol>` step indicator `1. Word & Region` · `2. Definition & Register` · `3. Examples, Media & Concepts` modeled after `SignUpView.vue`) with `Back` / `Continue` / `Submit Proposal` buttons so fields never overwhelm the editor:
     - **Step 1 — Word & Region:** Switch between `New Word + Initial Sense` and `Add Sense to Existing Word` (with `api.dictionary.searchWords` picker); fill `lemma`, `part_of_speech`, `gender` (`Neutral`, `Masculine`, `Feminine`, `Ambiguous`), optional expandable `etymology` & `friendly_blurb` (`textarea` with `field-sizing: content`), `origin_region_code`, and select the sense's `region_code` via `REGIONS` full-name buttons/select.
     - **Step 2 — Definition & Register:** Fill `short_definition`, `definition` (`textarea` using `field-sizing: content` CSS via `class="field !h-auto min-h-24 py-3 [field-sizing:content]"` or `<style scoped>`), `cefr_level` (`A1..Native`), `usage_frequency` (`Everyday`, `Common`, `Rare`, `Slang`, `Archaic`), `is_primary`, `is_taboo_or_vulgar`, and `cultural_note` (`textarea` with `field-sizing: content`).
     - **Step 3 — Examples, Media & Heteronyms:** Add 0..N `examples` (`sentence` `textarea` with `field-sizing: content` + `source`), optional image upload (`api.media.uploadImage("word" | "sense", ...)`), and link existing / create new `SemanticConcept` (`api.dictionary.listConcepts` / `createConcept`), then submit cleanly (`createWord` or `createSense`) with inline `role="alert"` error handling and confirmation reset/redirect to `My Proposals`.

4. **Build `ProposalReviewDialog.vue`:**
   - Loads `api.curation.getProposalDetail(senseId)` on open; shows full lexical detail, human-readable frequency & state badges, examples, existing `votes[]` with human-readable decisions (`Approve`, `Request changes`, `Reject`) & feedback notes, and `approvals_count / 3` quorum indicator.
   - Enforces `RN07`: if `proposal.author_id === currentUser.id_user`, hide voting form and show a calm notice (`"You cannot vote on your own proposal (RN07)."`).
   - Otherwise, allow `Approve` (notes optional), `Request changes` (notes required), or `Reject` (notes required) via `api.curation.submitVote`, using an auto-growing `feedback_notes` `<textarea>` (`field-sizing: content`, `min-h-20`).
   - When `currentUser.role === AccountRole.RoleAdmin`, render an `"Admin override"` section allowing direct `Approve` (`APPROVED`) or `Hide` (`HIDDEN`) transition via `api.curation.adminOverrideState` with auto-growing `reason` textarea.

5. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `048` for role guards, TopBar links, and the `/editor` curation workspace.
- Implemented role guards, TopBar links, `EditorView.vue`, `ProposalReviewDialog.vue`, and 3-step `LexiconProposalForm.vue` (`wails3 task check` exit `0`).
- Fixed mock parity in `mock.adapter.ts` (`createSenseInternal` recording all proposal states and `syncSenseStateInWords` upserting approved fixture proposals into `MOCK_WORDS_KEY`) and verified all `/editor` + mock flows end-to-end in the live browser.
