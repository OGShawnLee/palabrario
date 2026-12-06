# Spec 081 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **`concept_ids` queries and models present:**
   - `Select-String -Path sql/queries/dictionary.sql -Pattern "GetConceptIDsBySenseID|GetConceptMappingsByWordID"` has `>= 2` matches.
   - `Select-String -Path pkg/models/dictionary.go,pkg/models/curation.go -Pattern "concept_ids"` has `>= 2` matches.
2. **Explicit Link / Unlink UI and no forbidden patterns in touched Vue files:**
   - `Select-String -Path app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern "\+ Link|Unlink concept"` has `>= 2` matches.
   - `Select-String -Path app/frontend/src/views/WordDetailView.vue,app/frontend/src/components/dictionary/WordOfTheDayCard.vue,app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern "window\.confirm|window\.alert|\buppercase\b"` returns `0` matches.
3. **Go checks pass:**
   - `go vet ./...` in `core-service/` exits `0`.
   - `go test ./...` in `app/` exits `0`.
   - `go test ./pkg/...` exits `0`.
4. **Frontend typecheck, unit tests, and build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun test` in `app/frontend` exits `0`.
   - `bun run --cwd app/frontend build` exits `0`.
5. **Mock E2E passes (`6/6`):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
6. **Scope check:**
   - `git status --short` shows only allowed files (plus `.github/workflows/deploy.yml` edited by Router, and untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
