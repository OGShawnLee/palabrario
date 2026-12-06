# Spec 082 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **Zero `font-mono` anywhere in `app/frontend/src/`:**
   - `Get-ChildItem -Path app/frontend/src -Recurse -Include *.vue,*.ts,*.css | Select-String -Pattern "font-mono"` returns `0` matches.
2. **New machines, composable, and unit tests exist:**
   - `Test-Path app/frontend/src/composables/useAsyncResource.ts` is `True`.
   - `Test-Path app/frontend/src/machines/arenaRoom.machine.ts` is `True`.
   - `Test-Path app/frontend/src/machines/editorialPolicy.machine.ts` is `True`.
   - `Test-Path app/frontend/src/composables/__tests__/useAsyncResource.spec.ts` is `True`.
   - `Test-Path app/frontend/src/machines/__tests__/arenaRoom.machine.spec.ts` is `True`.
   - `Test-Path app/frontend/src/machines/__tests__/editorialPolicy.machine.spec.ts` is `True`.
3. **No forbidden patterns in touched Vue files:**
   - `Select-String -Path app/frontend/src/views/ArenaRoomView.vue,app/frontend/src/views/WordDetailView.vue,app/frontend/src/views/studio/StudioDeckDetailView.vue,app/frontend/src/views/studio/StudioCollectionDetailView.vue,app/frontend/src/views/EditorView.vue,app/frontend/src/components/editor/ProposalReviewDialog.vue,app/frontend/src/components/dictionary/WordOfTheDayCard.vue,app/frontend/src/components/dictionary/EditSenseDialog.vue,app/frontend/src/components/ui/ImageCropDialog.vue -Pattern "window\.confirm|window\.alert|\buppercase\b|font-mono"` returns `0` matches.
4. **Frontend typecheck, unit tests (including all new machine specs), and build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun test` in `app/frontend` exits `0` (all existing 19 tests + all new machine/resource tests pass).
   - `bun run --cwd app/frontend build` exits `0`.
5. **Mock E2E passes (`6/6`):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
6. **Scope check:**
   - `git status --short` shows only allowed files (plus `.routing/DESIGN.md` updated by Router, and untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
