# Changelog — Ticket 082: Pure Frontend State Machines, `useAsyncResource` & Satoshi-Only Typography

## Summary
- **Satoshi-only typography:** Removed the remaining `font-mono` classes from `app/frontend/src/components/dictionary/EditSenseDialog.vue` (replaced with `tabular-nums`) and `app/frontend/src/components/ui/ImageCropDialog.vue` (kept `tabular-nums`). Verified `0` `font-mono` matches across `app/frontend/src/`.
- **Async resource composable (`app/frontend/src/composables/useAsyncResource.ts`):** Extracted a zero-dependency composable modeling `idle | loading | ready | refreshing | not_found | error` with monotonic request-ID cancellation and `preserveData` in-place refreshes so mounted dialogs are never unmounted during background reloads. Adopted in `WordDetailView.vue`, `StudioDeckDetailView.vue`, `StudioCollectionDetailView.vue`, and `ProposalReviewDialog.vue`.
- **Arena room state machine (`app/frontend/src/machines/arenaRoom.machine.ts`):** Extracted `createInitialArenaRoomState()` and pure `transitionArenaRoom(state, event)` reducer modeling match stages (`CONNECTING | WAITING | COUNTDOWN | QUESTION | ROUND_RESULT | PODIUM | ERROR`), socket connection overlay (`CONNECTED | DISCONNECTED | RECONNECTING`), and action/lifecycle guards (`isStartingMatch`, `isSubmittingAnswer`, `hasLeftDeliberately`, `hasPodiumArrived`). Refactored `ArenaRoomView.vue` to dispatch events to `transitionArenaRoom`.
- **Editorial policy machine (`app/frontend/src/machines/editorialPolicy.machine.ts`):** Extracted pure `deriveEditorialCapabilities({ state, authorId, viewerId, viewerRole })` matching backend `RN06`/`RN07`/`RN08` and strict `DRAFT` privacy. Wired into `ProposalReviewDialog.vue`, `EditorView.vue`, and `WordOfTheDayCard.vue`.
- **Sense editor operation discriminant (`app/frontend/src/components/dictionary/EditSenseDialog.vue`):** Collapsed 7 overlapping mutation booleans into a single `operation: Ref<SenseEditorOperation>` discriminant with computed convenience guards (`isBusy`, `isSaving`, `isUploadingImage`, `isAddingExample`, `isMutatingConcept`, `isCreatingConcept`, `confirmDeleteOpen`, `isDeletingSense`).

## Unit Tests Added
- `app/frontend/src/composables/__tests__/useAsyncResource.spec.ts` (7 tests)
- `app/frontend/src/machines/__tests__/arenaRoom.machine.spec.ts` (6 tests)
- `app/frontend/src/machines/__tests__/editorialPolicy.machine.spec.ts` (4 tests, including exhaustive 24-case `4 states × 3 roles × 2 ownerships` matrix)

## Verification Results
- `font-mono` search in `app/frontend/src/`: `0` matches.
- Forbidden pattern check (`window.confirm|window.alert|\buppercase\b|font-mono`) across all 9 touched Vue files: `0` matches.
- `bun x vue-tsc --noEmit` (in `app/frontend`): exited `0`.
- `bun test` (in `app/frontend`): `36 pass, 0 fail` across 5 files (19 existing + 17 new tests).
- `bun run --cwd app/frontend build`: exited `0`.
- `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`E2E_BASE_URL=http://127.0.0.1:9245`): `6/6` E2E tests passed (`exit 0`), preview server stopped afterward.
