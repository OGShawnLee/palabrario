# Spec 073 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **New dialog components exist and use `AppDialog`:**
   - `Test-Path app/frontend/src/components/dictionary/EditWordDialog.vue` is `True`.
   - `Test-Path app/frontend/src/components/dictionary/EditSenseDialog.vue` is `True`.
2. **No `window.confirm`, `window.alert`, or `uppercase` CSS classes in new/touched dictionary components:**
   - `Select-String -Path app/frontend/src/views/WordDetailView.vue,app/frontend/src/components/dictionary/WordOfTheDayCard.vue,app/frontend/src/components/dictionary/EditWordDialog.vue,app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern "window\.confirm|window\.alert|\buppercase\b"` returns `0` matches.
3. **All editorial API methods wired:**
   - `Select-String -Path app/frontend/src/components/dictionary/EditWordDialog.vue -Pattern "api\.dictionary\.updateWord"` has `>= 1` match.
   - `Select-String -Path app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern "api\.dictionary\.(createSense|updateSense|deleteSense|createExample|updateExample|deleteExample)"` matches all 6 methods.
4. **Frontend unit tests pass:**
   - `bun test` in `app/frontend` exits `0`.
5. **TypeScript + Vite build passes:**
   - `bun run --cwd app/frontend build` exits `0`.
6. **E2E suite passes against mock build:**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
7. **Scope check:**
   - `git status --short` shows only allowed files from Ticket 072 + Ticket 073 (plus pre-existing untracked `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl` untouched).
