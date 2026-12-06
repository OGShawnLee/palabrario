# Spec 078 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **No `window.confirm`, `window.alert`, or `uppercase` in touched Vue files:**
   - `Select-String -Path app/frontend/src/views/EditorView.vue,app/frontend/src/components/editor/LexiconProposalForm.vue,app/frontend/src/components/editor/ProposalReviewDialog.vue,app/frontend/src/components/dictionary/EditWordDialog.vue,app/frontend/src/components/dictionary/EditSenseDialog.vue,app/frontend/src/components/dictionary/WordOfTheDayCard.vue,app/frontend/src/views/WordDetailView.vue -Pattern "window\.confirm|window\.alert|\buppercase\b"` returns `0` matches.
2. **Submit/withdraw wired across contract and all 3 adapters:**
   - `Select-String -Path app/frontend/src/api/contract/curation.contract.ts,app/frontend/src/api/live/http/curation.http.ts,app/frontend/src/api/live/wails/curation.wails.ts,app/frontend/src/api/mock/mock.adapter.ts -Pattern "submitProposal|withdrawProposal"` has `>= 8` matches.
3. **Rich edit modals wired to media upload and concepts:**
   - `Select-String -Path app/frontend/src/components/dictionary/EditWordDialog.vue -Pattern "api\.media\.uploadImage"` has `>= 1` match.
   - `Select-String -Path app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern "api\.media\.uploadImage|linkSenseToConcept|listConcepts"` has `>= 3` matches.
4. **Frontend unit tests pass:**
   - `bun test` in `app/frontend` exits `0`.
5. **TypeScript + Vite build passes:**
   - `bun run --cwd app/frontend build` exits `0`.
6. **E2E suite passes against mock build (all 6/6 tests):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
7. **Scope check:**
   - `git status --short` shows only allowed files from Tickets `076`–`078` (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
