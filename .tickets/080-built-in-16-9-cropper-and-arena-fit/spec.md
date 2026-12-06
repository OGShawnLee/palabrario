# Spec 080 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **New cropper component exists and is wired in all 3 uploaders:**
   - `Test-Path app/frontend/src/components/ui/ImageCropDialog.vue` is `True`.
   - `Select-String -Path app/frontend/src/components/editor/LexiconProposalForm.vue,app/frontend/src/components/dictionary/EditWordDialog.vue,app/frontend/src/components/dictionary/EditSenseDialog.vue -Pattern "ImageCropDialog"` has `>= 6` matches (import + template in all 3).
2. **No forbidden patterns in touched Vue files:**
   - `Select-String -Path app/frontend/src/components/ui/ImageCropDialog.vue,app/frontend/src/components/editor/LexiconProposalForm.vue,app/frontend/src/components/dictionary/EditWordDialog.vue,app/frontend/src/components/dictionary/EditSenseDialog.vue,app/frontend/src/components/arena/ArenaQuestionStage.vue,app/frontend/src/components/arena/ArenaRoundResult.vue,app/frontend/src/components/arena/MatchReplayDialog.vue -Pattern "window\.confirm|window\.alert|\buppercase\b"` returns `0` matches.
3. **Arena tiles use `object-cover` (no `object-contain` on `WORD_TO_IMAGE` tiles):**
   - `Select-String -Path app/frontend/src/components/arena/ArenaRoundResult.vue,app/frontend/src/components/arena/MatchReplayDialog.vue -Pattern "object-contain"` returns `0` matches.
4. **Go `image-service` tests pass (including new 16:9 crop tests):**
   - `go test -v ./...` in `image-service/` exits `0`.
5. **Frontend typecheck, unit tests, and build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun test` in `app/frontend` exits `0`.
   - `bun run --cwd app/frontend build` exits `0`.
6. **Mock E2E passes (`6/6`):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
7. **Scope check:**
   - `git status --short` shows only allowed files (plus untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
