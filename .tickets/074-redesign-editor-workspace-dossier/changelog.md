# Ticket 074 Changelog — Redesign `/editor` (`EditorView.vue`) as Editorial Dossier

## Changed Files

1. `app/frontend/src/views/EditorView.vue`
   - Redesigned `/editor` into the Swiss-editorial **Editorial Dossier** layout (`max-w-6xl w-full mx-auto px-4 pt-6 pb-20`), matching the Governance Dossier system:
     - **Desktop (`lg:`):** 2-column layout (`lg:grid lg:grid-cols-[220px_1fr] lg:gap-10 items-start`) with left `Editorial index` numbered vertical `role="tablist"` (`01 Review Queue (n)`, `02 My Proposals (n)`, `03 Propose Entry`) and `Palabrario / Editor` + `Editorial governance` footer caption.
     - **Mobile (`lg:hidden`):** Horizontally scrollable numbered tab bar with `role="tab"` and `2px` solid `#000000` bottom indicator.
     - **Dossier Header:** Active section eyebrow (`01 / Review Queue`, `02 / My Proposals`, `03 / Propose Entry`), section subtitle (`Quorum verification`, `Personal submissions`, `Lexicon authoring`), `<h1>` `Editor Workspace`, and large tabular section numeral (`01`–`03`).
     - **Review Queue (`01`):** Replaced 9 boxed region filter buttons with a horizontally scrollable hairline underline filter bar (`border-b border-light flex gap-5 overflow-x-auto`) and rendered queue rows inside a unified `#FFFFFF` hairline-ruled dossier sheet (`bg-white border border-light divide-y divide-light rounded-none`).
     - **My Proposals (`02`):** Replaced 4 boxed state filter buttons with a hairline underline filter bar and rendered proposal rows inside a unified `#FFFFFF` hairline-ruled dossier sheet.

2. `app/frontend/src/components/editor/LexiconProposalForm.vue`
   - Updated outer container to `border border-light bg-white p-6 sm:p-8 flex flex-col gap-8 rounded-none` and numbered wizard step headers (`01 / Word & Region`, `02 / Definition & Register`, `03 / Examples, Media & Concepts`), preserving `"Lemma"`, all validation, region/concept pickers, example inputs, and submit flow.

## Verification Results

- `Select-String -Path app/frontend/src/views/EditorView.vue,app/frontend/src/components/editor/LexiconProposalForm.vue -Pattern "\buppercase\b"` -> `0` matches.
- `Select-String` invariants on `EditorView.vue`:
  - `Editor Workspace`: `3` matches
  - `Review Queue`: `4` matches
  - `Propose Entry`: `4` matches
  - `role="tab"`: `2` matches
- `bun test` in `app/frontend`: `19 pass, 0 fail` (80 `expect()` calls, exit `0`).
- `bun run --cwd app/frontend build`: passed (exit `0`).
- `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`):
  - `TestE2E_PublicDiscoveryAndSearch`: PASS (5.55s)
  - `TestE2E_AuthGuardsSignInAndProfile`: PASS (4.11s)
  - `TestE2E_StudioCreateDeck`: PASS (4.65s)
  - `TestE2E_ArenaLobbyAndHistory`: PASS (3.15s)
  - `TestE2E_EditorRoleAccess`: PASS (3.02s)
  - `TestE2E_AdminOrRoleGuard`: FAIL (19.06s) — timed out waiting for `"Admin Console"` in `AdminView.vue` (outside Ticket 074 scope; `AdminView.vue` was modified externally after Ticket 072 to remove `"Admin Console"`).
  - Preview server stopped cleanly afterward.
