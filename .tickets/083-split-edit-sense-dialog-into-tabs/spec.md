# Spec 083 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **All 3 extracted tab components exist and `EditSenseDialog.vue` is slimmed down (`<= 450` lines):**
   - `Test-Path app/frontend/src/components/dictionary/SenseDetailsTab.vue` is `True`.
   - `Test-Path app/frontend/src/components/dictionary/SenseExamplesTab.vue` is `True`.
   - `Test-Path app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue` is `True`.
   - `(Get-Content app/frontend/src/components/dictionary/EditSenseDialog.vue).Count` is `<= 450`.
2. **No forbidden patterns in any of the 4 files:**
   - `Select-String -Path app/frontend/src/components/dictionary/EditSenseDialog.vue,app/frontend/src/components/dictionary/SenseDetailsTab.vue,app/frontend/src/components/dictionary/SenseExamplesTab.vue,app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue -Pattern "window\.confirm|window\.alert|\buppercase\b|font-mono"` returns `0` matches.
3. **Frontend typecheck, unit tests, and build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun test` in `app/frontend` exits `0` (`36 pass, 0 fail`).
   - `bun run --cwd app/frontend build` exits `0`.
4. **Mock E2E passes (`6/6`):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
5. **Scope check:**
   - `git status --short` shows only allowed files (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
