# Ticket 079 — Tabbed `EditSenseDialog`, Clean `ProposalReviewDialog` & Orphan Image Deletion

## Context
Three focused improvements requested after testing `076`–`078`:
1. **`EditSenseDialog.vue` is too long/complex as a single vertical form (1,020 lines):** Refactor into 3 clean hairline-underline tabs (`01 Details`, `02 Examples`, `03 Media & Concepts`) with an always-visible footer so users can jump straight to any section and save immediately. Also give explicit feedback when clicking `Remove Image` (in both `EditSenseDialog.vue` and `EditWordDialog.vue`).
2. **Published entries in `ProposalReviewDialog.vue`:** Currently `ADMIN` sees an `Edit Entry` button inside `My Proposals` even after a sense is `APPROVED`. That blurs proposal review with live dictionary editing. For `APPROVED` entries, replace `Edit Entry` with a **`View Published Entry →`** link (`RouterLink` to `/dictionary/word/${detail.proposal.id_word}`) so live edits happen on the published dictionary page (keep `Admin Override` to Hide/Restore).
3. **Orphan image cleanup for data integrity:** When a word or sense image is removed or replaced (or a sense with an image is deleted), delete the previous `.webp` file from `image-service` disk storage so orphaned files do not accumulate.

## Scope
### Allowed files
- `image-service/internal/storage/storage.go`
- `image-service/internal/storage/storage_test.go`
- `image-service/internal/api/handlers/image_handler.go` (or existing handler file in `image-service/internal/api/handlers/`)
- `image-service/internal/api/router.go`
- `image-service/internal/api/router_test.go` (if present, or new test file in `image-service/internal/api/`)
- `core-service/internal/service/media_cleanup.go` (new small helper)
- `core-service/internal/service/dictionary_service.go`
- `core-service/internal/api/router.go` (pass `ImageServiceURL` + `JWTSecret`/token service to `DictionaryService` if needed)
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `app/frontend/src/components/dictionary/EditWordDialog.vue`
- `app/frontend/src/components/editor/ProposalReviewDialog.vue`
- `.tickets/079-tabbed-edit-sense-and-orphan-image-cleanup/changelog.md`

### Out of scope
- Do NOT edit `SCHEMA_FINAL.sql`, `app/frontend/uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT use `window.confirm`, `window.alert`, or `uppercase` CSS classes.
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. Orphan Image Deletion in `image-service`
- Extend `StorageProvider` in `image-service/internal/storage/storage.go` with `Delete(ctx context.Context, publicURL string) error`:
  - Extract the `/uploads/<category>/<filename>` path from `publicURL` (handles both relative `/uploads/...` and absolute `https://host/uploads/...`).
  - Strictly validate `<category>` is one of `avatar`, `credentials`, `word`, `sense`, and `<filename>` contains no path separators or `..`.
  - Resolve `absUploadDir` and `absTarget`, verify `absTarget` is strictly inside `absUploadDir` (path-traversal protection).
  - Call `os.Remove(absTarget)`; treat `os.IsNotExist(err)` as `nil` (idempotent).
  - Add unit tests in `storage_test.go` covering: deleting an existing saved file removes it from disk, deleting a nonexistent file returns `nil`, and path-traversal / invalid category inputs return an error without touching disk.
- Expose `DELETE /api/v1/images/file` (accepting query param `?url=...`) in `image-service/internal/api/router.go` protected by `authMiddleware.RequireAuth` (and require `EDITOR` or `ADMIN` role, or authenticated caller — verify how `middleware.NewAuthMiddleware` stores claims):
  - Returns `204 No Content` on success, `400 Bad Request` on invalid/traversal URL.
  - Add a handler/router test verifying `204` on valid delete, `401` without auth, and `400` on traversal path.

### 2. Best-Effort Cleanup from `core-service`
- Add a small helper in `core-service/internal/service/media_cleanup.go`:
  - Given `imageServiceURL` and `tokenService` (or `jwtSecret`), `DeleteImageBestEffort(ctx, oldURL)`:
    - No-op if `imageServiceURL == ""` or `oldURL` is empty / doesn't contain `/uploads/`.
    - Mints a short-lived internal Bearer token using `auth.NewTokenService` (with `RoleAdmin`, `1*time.Minute` TTL) and sends `DELETE {imageServiceURL}/api/v1/images/file?url={escapedOldURL}` with a 5-second timeout.
    - Logs a warning on failure without failing the already-committed DB update.
- Wire into `DictionaryService` (`UpdateWord`, `UpdateSense`, `DeleteSense`):
  - Before updating `words` in `UpdateWord`: read existing `word.ImageURL`; after DB update succeeds, if `oldURL != ""` and `oldURL != newURL`, call `DeleteImageBestEffort(ctx, oldURL)`.
  - Before updating `senses` in `UpdateSense`: read existing `senseRow.ImageUrl`; after DB update succeeds, if `oldURL != ""` and `oldURL != newURL`, call `DeleteImageBestEffort(ctx, oldURL)`.
  - In `DeleteSense`: after `queries.DeleteSense` succeeds, if `senseRow.ImageUrl` was non-empty, call `DeleteImageBestEffort(ctx, oldURL)`.
  - Keep `NewDictionaryService(databaseInstance)` backward-compatible (e.g., optional setter or `NewDictionaryServiceWithMediaCleanup` so existing `service_test.go` calls don't break!).

### 3. Tabbed `EditSenseDialog.vue` & Clear Image Removal Feedback
- Refactor `EditSenseDialog.vue` into **3 hairline-underline tabs** (matching `AdminView.vue` / `EditorView.vue` aesthetic, `rounded-none`, Sentence case, zero `uppercase`):
  - **`01 Details`**: Region, Short definition, Detailed definition, Cultural note, CEFR level, Usage frequency, Primary & Taboo checkboxes.
  - **`02 Examples`**: Existing examples (inline save/remove) + Add new example (or initial example fields in create mode).
  - **`03 Media & Concepts`**: Sense image upload/replace/remove + Semantic concepts (heteronyms) search/link/unlink/create.
- Keep a **persistent footer** visible on all 3 tabs:
  - In edit mode: `Cancel`, `Save Changes` (primary black button), plus a quiet `Delete Sense` trigger with inline two-step confirmation (disabled with note if `totalSenses <= 1`).
  - In create mode: `Cancel`, `Save as Draft`, and `Submit Proposal` (`EDITOR`) / `Publish Sense` (`ADMIN`).
  - Reset active tab to `"details"` whenever the dialog opens; if validation fails on `"details"` while on another tab, switch to `"details"` and display the `role="alert"` error.
- In both **`EditSenseDialog.vue`** and **`EditWordDialog.vue`**:
  - When `Remove Image` is clicked on an existing saved image, clear `imageUrl` AND show a subtle monochrome note: `"Image marked for removal — save changes to apply."` (cleared if a new image is uploaded or dialog resets).

### 4. Clean `ProposalReviewDialog.vue` for `APPROVED` Entries
- When `detail.proposal.state === 'APPROVED'`:
  - Do NOT show `Edit Entry` inside `ProposalReviewDialog.vue`.
  - Instead, render a clean `RouterLink` (`button-side button--small`) **`View Published Entry →`** pointing to `/dictionary/word/${detail.proposal.id_word}` (closing the modal on click), while keeping `Admin Override` (`Hide`) for `ADMIN`.
- Keep `Edit Draft` for `DRAFT` (author) and `Edit Proposal` for `PROPOSED` (`ADMIN`) / `Withdraw to Draft` for `PROPOSED` (author).

## Deliverables
- Updated `image-service/`, `core-service/`, and Vue components in scope.
- `.tickets/079-tabbed-edit-sense-and-orphan-image-cleanup/changelog.md`.
