# Spec 074 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **No `uppercase` CSS classes in redesigned `/editor` files:**
   - `Select-String -Path app/frontend/src/views/EditorView.vue,app/frontend/src/components/editor/LexiconProposalForm.vue -Pattern "\buppercase\b"` returns `0` matches.
2. **Dossier structure & E2E text invariants preserved:**
   - `Select-String -Path app/frontend/src/views/EditorView.vue -Pattern "Editor Workspace"` has `>= 1` match.
   - `Select-String -Path app/frontend/src/views/EditorView.vue -Pattern "Review Queue"` has `>= 1` match.
   - `Select-String -Path app/frontend/src/views/EditorView.vue -Pattern "Propose Entry"` has `>= 1` match.
   - `Select-String -Path app/frontend/src/views/EditorView.vue -Pattern 'role="tab"'` has `>= 1` match.
3. **Frontend unit tests pass:**
   - `bun test` in `app/frontend` exits `0`.
4. **TypeScript + Vite build passes:**
   - `bun run --cwd app/frontend build` exits `0`.
5. **E2E suite passes against mock build (verifying `TestE2E_EditorRoleAccess` and zero regressions):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
6. **Scope check:**
   - `git status --short` shows only allowed files from Tickets `072`, `073`, `074` (plus `.routing/PROGRESS.md` and pre-existing untracked `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl` untouched).
