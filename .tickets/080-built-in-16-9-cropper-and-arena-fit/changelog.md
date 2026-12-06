# Ticket 080 — Changelog

## Summary of Changes

1. **Server-Side 16:9 Normalization (`image-service`):**
   - Updated `StandardProcessor.ProcessWithCategory` in `image-service/internal/processor/processor.go` to center-crop `"word"` and `"sense"` images to an exact 16:9 sub-rectangle and scale down to at most `800×450` (without upscaling smaller 16:9 crops) via `normalizeSixteenByNine`.
   - Preserved `"avatar"` (`400×400` max) and `"credentials"` / `"default"` (`800×800` max) bounding-box resizing without 16:9 cropping.
   - Added `TestProcessWithCategorySixteenByNine` in `image-service/internal/processor/processor_test.go` covering `600×1200` (`sense` and `word`), `1600×1200` (`sense` → `800×450`), and `600×1200` (`credentials` → `400×800`).

2. **Zero-Dependency Monochrome 16:9 Cropper (`ImageCropDialog.vue`):**
   - Created `app/frontend/src/components/ui/ImageCropDialog.vue` built on `AppDialog` (`size="md"`, `title="Crop Image (16:9)"`) using native HTML5 `<canvas>` and Pointer Events (`setPointerCapture` for mouse and touch pan), zoom slider (`1.0`–`3.0`, step `0.05`), `Reset` button, clamped pan offsets, clean `URL.revokeObjectURL` lifecycle management, inline decode error display, and `cropped` event emission (`{ filename, bytes }`).

3. **Wired Cropper & 16:9 Previews Across All 3 Uploaders:**
   - Updated `app/frontend/src/components/editor/LexiconProposalForm.vue`, `app/frontend/src/components/dictionary/EditWordDialog.vue`, and `app/frontend/src/components/dictionary/EditSenseDialog.vue` to open `ImageCropDialog` after file validation and upload the cropped bytes on `@cropped`.
   - Updated image preview thumbnails in all 3 components to `aspect-video object-cover`.

4. **Arena 16:9 Grid Fit (`object-cover`):**
   - Updated `WORD_TO_IMAGE` `aspect-video` tiles in `app/frontend/src/components/arena/ArenaQuestionStage.vue`, `app/frontend/src/components/arena/ArenaRoundResult.vue`, and `app/frontend/src/components/arena/MatchReplayDialog.vue` from `object-contain` to `object-cover`.

## Verification Results

- **Spec Check 1:** `ImageCropDialog.vue` exists (`True`), `ImageCropDialog` matches across the 3 uploaders (`6`).
- **Spec Check 2:** Forbidden patterns (`window.confirm|window.alert|\buppercase\b`) across all 7 touched Vue files: `0` matches.
- **Spec Check 3:** `object-contain` in `ArenaRoundResult.vue` and `MatchReplayDialog.vue`: `0` matches.
- **Spec Check 4 (Go):** `go test -v ./...` in `image-service/` — PASS (exit 0, including all 4 `TestProcessWithCategorySixteenByNine` subtests).
- **Spec Check 5 (Frontend):**
  - `bun x vue-tsc --noEmit` in `app/frontend` — PASS (exit 0)
  - `bun test` in `app/frontend` — PASS (`19 pass, 0 fail`)
  - `bun run --cwd app/frontend build` — PASS (exit 0)
- **Spec Check 6 (Mock E2E):** `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9246`, preview server stopped afterward) — **6/6 tests passed** (exit 0).
- **Spec Check 7 (Scope):** `git status --short` shows only allowed files (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
