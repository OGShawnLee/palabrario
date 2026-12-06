# Ticket 082 — Pure Frontend State Machines, `useAsyncResource` & Satoshi-Only Typography

## Context
Auditing Palabrario's frontend uncovered boolean-flag sprawl in high-concurrency views/modals (`ArenaRoomView`, `ProposalReviewDialog`, `EditSenseDialog`, `WordDetailView`, `StudioDeckDetailView`, `StudioCollectionDetailView`) and two lingering `font-mono` usages (`EditSenseDialog.vue`, `ImageCropDialog.vue`) that violate the **Satoshi-only** typography invariant in `.routing/DESIGN.md`.

This ticket extracts zero-dependency, pure TypeScript state machines + one tiny `useAsyncResource` composable with exhaustive unit tests, and eliminates every `font-mono` class across the frontend.

## Scope
### Allowed files
- `app/frontend/src/composables/useAsyncResource.ts` (new)
- `app/frontend/src/composables/__tests__/useAsyncResource.spec.ts` (new)
- `app/frontend/src/machines/arenaRoom.machine.ts` (new)
- `app/frontend/src/machines/editorialPolicy.machine.ts` (new)
- `app/frontend/src/machines/__tests__/arenaRoom.machine.spec.ts` (new)
- `app/frontend/src/machines/__tests__/editorialPolicy.machine.spec.ts` (new)
- `app/frontend/src/views/ArenaRoomView.vue`
- `app/frontend/src/views/WordDetailView.vue`
- `app/frontend/src/views/studio/StudioDeckDetailView.vue`
- `app/frontend/src/views/studio/StudioCollectionDetailView.vue`
- `app/frontend/src/views/EditorView.vue`
- `app/frontend/src/components/editor/ProposalReviewDialog.vue`
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue`
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `app/frontend/src/components/ui/ImageCropDialog.vue`
- `.tickets/082-frontend-state-machines-and-satoshi-only/changelog.md`

### Out of scope
- Do NOT add any npm/bun packages (zero external state-machine libraries).
- Do NOT edit `core-service/`, `image-service/`, `SCHEMA_FINAL.sql`, `app/frontend/uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT use `window.confirm`, `window.alert`, `uppercase`, or `font-mono`.
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. Eliminate `font-mono` Everywhere (Satoshi-Only Rule)
- Remove `font-mono` from `app/frontend/src/components/dictionary/EditSenseDialog.vue` (line 653, use `tabular-nums`) and `app/frontend/src/components/ui/ImageCropDialog.vue` (line 294, keep `tabular-nums`).
- Verify `0` matches for `font-mono` across the entire `app/frontend/src/` tree.

### 2. `app/frontend/src/composables/useAsyncResource.ts` + Unit Tests
- Create a clean, typed composable (`~45–75` lines) modeling explicit async resource states:
  - `status: "idle" | "loading" | "ready" | "refreshing" | "not_found" | "error"`
  - `data: Ref<T | null>`, `error: Ref<string | null>`
  - Computed helpers: `isInitialLoading` (`status === "loading"`), `isRefreshing` (`status === "refreshing"`), `isReady` (`status === "ready" || status === "refreshing"`).
  - Built-in monotonic request-ID cancellation so stale responses are discarded cleanly.
  - `load(fetcher, { preserveData?: boolean })`:
    - When `preserveData` is `true` and `data.value !== null`: transitions to `"refreshing"` (keeps DOM and open modals mounted!) and updates `data.value` on resolve.
    - When `preserveData` is `false` (or `data.value === null`): transitions to `"loading"`.
    - When fetcher returns `null`: transitions to `"not_found"`.
    - When fetcher throws: transitions to `"error"` (or keeps `data` if `preserveData` was true and surfaces error cleanly — document exact contract and test it!).
- Adopt `useAsyncResource` in `WordDetailView.vue`, `StudioDeckDetailView.vue`, `StudioCollectionDetailView.vue`, and `ProposalReviewDialog.vue` so NONE of them unmount open dialogs during in-place background refreshes.
- Write `app/frontend/src/composables/__tests__/useAsyncResource.spec.ts` covering: initial load → ready, null → not_found, throw → error, in-place refresh preserves `data` & `isReady`, and out-of-order concurrent requests discard stale responses.

### 3. `app/frontend/src/machines/arenaRoom.machine.ts` + Unit Tests
- Extract a pure, zero-dependency state machine reducer `transitionArenaRoom(state, event) => nextState` plus `createInitialArenaRoomState()`:
  - Models match stages (`CONNECTING | WAITING | COUNTDOWN | QUESTION | ROUND_RESULT | PODIUM | ERROR`) + socket connection overlay (`CONNECTED | DISCONNECTED | RECONNECTING`) + action guards (`isStartingMatch`, `isSubmittingAnswer`, `hasLeftDeliberately`, `hasPodiumArrived`) cleanly inside one typed state object.
  - Explicitly handles tricky transitions:
    - `ROOM_STATE` arriving during `CONNECTING` or with `WAITING` status transitions to `WAITING`; `ROOM_STATE` arriving during `QUESTION`/`ROUND_RESULT`/`PODIUM` updates `roomState` without regressing the stage!
    - `WS_CLOSED` after `PODIUM` or deliberate leave does **not** flip `connection` to `DISCONNECTED` or show an error banner.
    - `START_MATCH_REQUEST` ignored unless `stage === "WAITING"` and not already starting; `ANSWER_SUBMIT_REQUEST` ignored unless `stage === "QUESTION"` and `selectedOption === null`.
    - `PODIUM` marks `hasPodiumArrived = true`, clears `isDisconnected`, and transitions cleanly to `PODIUM`.
- Refactor `ArenaRoomView.vue` to delegate state transitions to `transitionArenaRoom` while keeping identical UI/DOM/E2E behavior.
- Write `app/frontend/src/machines/__tests__/arenaRoom.machine.spec.ts` testing every stage transition, connection drop/reconnect, deliberate leave, post-podium socket close, and invalid/duplicate action guards.

### 4. `app/frontend/src/machines/editorialPolicy.machine.ts` + Unit Tests
- Extract a pure policy/capability machine `deriveEditorialCapabilities({ state, authorId, viewerId, viewerRole })`:
  - Returns exact capabilities matching backend `RN06`/`RN07`/`RN08` & strict `DRAFT` privacy:
    - `canView`: `false` if `state === "DRAFT" && viewerId !== authorId`, else `true`.
    - `canEditInReviewModal`: `true` if `(state === "DRAFT" && viewerId === authorId)` OR `(state === "PROPOSED" && isAdmin)`. (`false` on `APPROVED` — live edits belong on `/dictionary/word/:id`!)
    - `canEditOnWordPage`: `isAdmin` for published senses (`state === "APPROVED"`).
    - `canSubmitForReview`: `state === "DRAFT" && viewerId === authorId`.
    - `canPublishDirectly`: `state === "DRAFT" && viewerId === authorId && isAdmin`.
    - `canWithdrawToDraft`: `state === "PROPOSED" && (viewerId === authorId || isAdmin)`.
    - `canVote`: `state === "PROPOSED" && viewerId !== authorId && (isEditor || isAdmin)`.
    - `canAdminOverride`: `isAdmin && (state !== "DRAFT" || viewerId === authorId)`.
    - `showQuorumBar`: `state === "PROPOSED"`.
    - `showPublishedLink`: `state === "APPROVED"`.
    - `showSelfVoteNotice`: `state === "PROPOSED" && viewerId === authorId`.
- Wire `deriveEditorialCapabilities` into `ProposalReviewDialog.vue`, `EditorView.vue`, and `WordOfTheDayCard.vue`.
- Write `app/frontend/src/machines/__tests__/editorialPolicy.machine.spec.ts` exhaustively testing every `(state × role × ownership)` combination (`4 states × 3 roles × 2 ownerships = 24 cases`).

### 5. Collapse `EditSenseDialog.vue` Boolean Sprawl into Typed `operation` Discriminant
- Replace the 7 overlapping mutation booleans (`isSaving`, `isUploadingImage`, `isMutatingExample`, `isMutatingConcept`, `isCreatingConcept`, `confirmDeleteOpen`, `isDeleting`) in `EditSenseDialog.vue` with a single typed ref:
  ```ts
  type SenseEditorOperation =
    | "idle"
    | "saving"
    | "uploading-image"
    | "mutating-example"
    | "mutating-concept"
    | "creating-concept"
    | "confirming-delete"
    | "deleting"
  ```
  (with computed convenience guards like `isBusy = computed(() => operation.value !== "idle" && operation.value !== "confirming-delete")`), preserving 100% of existing UI/tab/concept/example/cropper behavior.

## Deliverables
- New composable & pure state machines + unit tests.
- Refactored Vue views/components + zero `font-mono`.
- `.tickets/082-frontend-state-machines-and-satoshi-only/changelog.md`.
