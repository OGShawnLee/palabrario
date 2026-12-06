# Ticket 079 — Changelog

## Summary of Changes

1. **Orphan Image Deletion in `image-service`:**
   - Extended `StorageProvider` and `LocalDiskStorage` in `image-service/internal/storage/storage.go` with `Delete(ctx context.Context, publicURL string) error`, validating `/uploads/<category>/<filename>` against allowed categories (`avatar`, `credentials`, `word`, `sense`), rejecting path traversal, and treating missing files as `nil` (idempotent).
   - Added unit tests in `image-service/internal/storage/storage_test.go` (`TestLocalDiskStorageDelete`).
   - Added `ImageHandler.Delete` in `image-service/internal/api/handlers/image_handler.go` (requiring `EDITOR` or `ADMIN` role, returning `204` on success and `400` on invalid/traversal URLs) and wired `DELETE /api/v1/images/file` in `image-service/internal/api/router.go`.
   - Added endpoint tests in `image-service/internal/api/router_test.go` (`TestDeleteImageFileEndpoint`: `401`, `403`, `400`, `204`).

2. **Best-Effort Orphan Image Cleanup in `core-service`:**
   - Added `MediaCleaner` and `DeleteImageBestEffort` in `core-service/internal/service/media_cleanup.go`, minting a short-lived (1m) `RoleAdmin` Bearer token and issuing `DELETE {imageServiceURL}/api/v1/images/file?url=...` with a 5s timeout, logging warnings on failure without failing committed DB updates.
   - Wired `NewDictionaryServiceWithMediaCleanup` in `core-service/internal/service/dictionary_service.go` and `core-service/internal/api/router.go` (preserving `NewDictionaryService` backward compatibility) to clean up replaced/removed/deleted word and sense images in `UpdateWord`, `UpdateSense`, and `DeleteSense`.

3. **Tabbed `EditSenseDialog.vue` & Clear Image Removal Feedback:**
   - Refactored `app/frontend/src/components/dictionary/EditSenseDialog.vue` into 3 hairline-underline tabs (`01 Details`, `02 Examples`, `03 Media & Concepts`) with a persistent footer (`Cancel`, `Save Changes` / `Save as Draft` + `Submit Proposal` or `Publish Sense`, and inline two-step `Delete Sense`). Resets to `details` on open and switches to `details` or `examples` on validation errors.
   - Added explicit monochrome removal feedback (`"Image marked for removal — save changes to apply."`) when clicking `Remove Image` on an existing saved image in both `EditSenseDialog.vue` and `EditWordDialog.vue`.

4. **Clean `ProposalReviewDialog.vue` for `APPROVED` Entries:**
   - Replaced `Edit Entry` for `APPROVED` senses in `app/frontend/src/components/editor/ProposalReviewDialog.vue` with a `RouterLink` (`View Published Entry →` to `/dictionary/word/${detail.proposal.id_word}`), while retaining `Admin override` (`Approve` / `Hide`), `Edit Draft` (`DRAFT`), `Edit Proposal` (`PROPOSED` for `ADMIN`), and `Withdraw to Draft` (`PROPOSED` for author).

## Verification Results

- **Spec Checks 1 & 2 (pattern checks):**
  - `storage.go` `Delete(` matches: `2`
  - `router.go` `Delete("/file"` matches: `1`
  - `media_cleanup.go` exists: `True`
  - `EditSenseDialog.vue` `role="tab"` matches: `1`
  - `ProposalReviewDialog.vue` `View Published Entry` matches: `2`
  - Forbidden patterns (`window.confirm|window.alert|\buppercase\b`) across the 3 Vue components: `0` matches
- **Go Checks:**
  - `image-service`: `go test -v ./...` — PASS (all packages including `TestLocalDiskStorageDelete` and `TestDeleteImageFileEndpoint`)
  - `core-service`: `go vet ./...` — PASS (exit 0)
  - `app`: `go test ./...` — PASS (exit 0)
- **Frontend Checks:**
  - `bun x vue-tsc --noEmit` — PASS (exit 0)
  - `bun test` — PASS (`19 pass, 0 fail`)
  - `bun run --cwd app/frontend build` — PASS (exit 0)
- **Mock E2E:**
  - `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9246`, temporary preview server stopped afterward) — PASS (`6/6` tests passed)
- **Scope Check:**
  - `git status --short` contains only allowed files (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
