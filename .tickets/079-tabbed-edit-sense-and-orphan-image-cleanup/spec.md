# Spec 079 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **Image deletion endpoint & storage method present:**
   - `Select-String -Path image-service/internal/storage/storage.go -Pattern "Delete\("` has `>= 1` match.
   - `Select-String -Path image-service/internal/api/router.go -Pattern 'Delete\("/file"'` has `>= 1` match.
   - `Test-Path core-service/internal/service/media_cleanup.go` is `True`.
2. **Tabbed `EditSenseDialog.vue` & clean `ProposalReviewDialog.vue`:**
   - `Select-String -Path app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern 'role="tab"'` has `>= 1` match.
   - `Select-String -Path app/frontend/src/components/editor/ProposalReviewDialog.vue -Pattern "View Published Entry"` has `>= 1` match.
   - `Select-String -Path app/frontend/src/components/dictionary/EditSenseDialog.vue,app/frontend/src/components/dictionary/EditWordDialog.vue,app/frontend/src/components/editor/ProposalReviewDialog.vue -Pattern "window\.confirm|window\.alert|\buppercase\b"` returns `0` matches.
3. **Go tests pass:**
   - `go test -v ./...` in `image-service/` exits `0`.
   - `go vet ./...` in `core-service/` exits `0`.
   - `go test ./...` in `app/` exits `0`.
4. **Frontend typecheck, unit tests, and build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun test` in `app/frontend` exits `0`.
   - `bun run --cwd app/frontend build` exits `0`.
5. **Mock E2E passes (`6/6`):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
6. **Scope check:**
   - `git status --short` shows only allowed files (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
