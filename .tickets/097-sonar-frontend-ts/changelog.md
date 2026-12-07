# Changelog — Ticket 097: SonarCloud Remediation (Frontend TypeScript)

## Summary
Resolved all 68 SonarCloud issues across the 14 `.ts` files under `app/frontend/src/`, replaced all `Math.random()` calls in `app/frontend/src/api/mock/mock.adapter.ts` with Web Crypto (`crypto.getRandomValues`), and deleted the unused legacy fixture `app/frontend/src/data/mockWordOfTheDay.ts`.

## File Changes
- `app/frontend/src/api/live/http/arena.http.ts` (2 issues): Simplified `!this.ws || this.ws.readyState !== WebSocket.OPEN` to `this.ws?.readyState !== WebSocket.OPEN` in `startMatch` and `submitAnswer` (`typescript:S6582`).
- `app/frontend/src/api/live/http/auth.http.ts` (1 issue): Extracted `fetchMeProfile()` helper from `getMe()` to reduce Cognitive Complexity below 15 (`typescript:S3776`).
- `app/frontend/src/api/live/http/http.client.ts` (2 issues): Replaced trailing-slash regex `/\/+$/` in `normalizeBaseUrl` with linear `endsWith("/")` trimming (`typescript:S8786`), and extracted `buildRequestHeaders` and `handleFailedResponse` from `requestJSON` (`typescript:S3776`).
- `app/frontend/src/api/live/wails/arena.wails.ts`, `auth.wails.ts`, `curation.wails.ts`, `studio.wails.ts` (4 issues): Replaced `String(err ?? "")` in `isNotFoundError` with explicit `Error` / `string` type narrowing (`typescript:S6551`).
- `app/frontend/src/api/live/wails/media.wails.ts` (1 issue): Replaced `String.fromCharCode(...slice)` with `String.fromCodePoint(...slice)` (`typescript:S7758`).
- `app/frontend/src/api/mock/mock.adapter.ts` (42 issues):
  - Replaced `Math.random()` with `cryptoRandomFraction()` backed by `crypto.getRandomValues(new Uint32Array(1))[0] / 0x100000000` in `createInvitationTicket` (`typescript:S2245`), `delay`, `shuffleArray`, and `generateRoomCode`.
  - Replaced `EMAIL_REGEX` with non-backtracking `/^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/` (`typescript:S8786`).
  - Reduced Cognitive Complexity (`typescript:S3776`) via clean private/module helpers in `readAccountsStorage`, `computeCollectionRegionNames`, `calculateSM2`, `recordMockAchievementProgress`, `buildUniqueStringOptions`, `buildMockStudyQuestion`, `getStudySession`, `startStudyRound`, `submitRoundAnswer`, and `completeStudyRound`.
  - Eliminated redundant assignments/unused initializations (`typescript:S4165`, `S1854`), nested ternaries (`typescript:S3358`, `S7766`), `split().join()` (`typescript:S7781`), `async` without `await` in `createSenseInternal` (`typescript:S7503`), nested `else { if }` (`typescript:S6660`), duplicate badge-awarding helper (`typescript:S4144`), optional chaining (`typescript:S6582`), nullish coalescing (`typescript:S6606`), `String.fromCodePoint` (`typescript:S7758`), and `readonly` class fields (`typescript:S2933`).
- `app/frontend/src/api/mock/mock.arena-socket.ts` (11 issues): Used `String.raw` for regex replacement (`typescript:S7780`), optional chaining (`typescript:S6582`), `readonly` fields (`typescript:S2933`), removed redundant `| undefined` on optional property (`typescript:S4782`), replaced `async` without `await` with `Promise.resolve`/`Promise.reject` (`typescript:S7503`), and replaced nested ternary for `xpEarned` with a rank map (`typescript:S3358`).
- `app/frontend/src/composables/useAuth.ts` (1 issue): Used `initPromise ??= loadSession()` (`typescript:S6606`).
- `app/frontend/src/machines/arenaRoom.machine.ts` (1 issue): Extracted `handleConnectRequest`, `handleWsClosed`, `handleReconnectRequest`, and `handleAnswerSubmitRequest` from `transitionArenaRoom` (`typescript:S3776`).
- `app/frontend/src/machines/editorialPolicy.machine.ts` (1 issue): Changed `EditorialProposalState | string` to `EditorialProposalState | (string & {})` (`typescript:S6571`).
- `app/frontend/src/machines/studyRound.machine.ts` (2 issues): Merged identical `LOAD_ERROR` and `COMPLETE_ERROR` cases (`typescript:S1871`) and extracted `handleLoadSuccess`, `handleSubmitSuccess`, and `handleNextQuestion` (`typescript:S3776`).
- Deleted `app/frontend/src/data/mockWordOfTheDay.ts` (verified zero remaining references under `app/`).

## Verification
- `bun test` in `app/frontend`: **73 pass, 0 fail** (434 `expect()` calls across 10 files).
- `bun run --cwd app/frontend type-check` (`vue-tsc --noEmit`): **0 errors** in all `.ts` files; 2 unrelated `TS2322` errors in `app/frontend/src/components/dictionary/EditSenseDialog.vue` (out of scope `.vue` file modified concurrently in the workspace).
- `git grep -n "Math.random" app/frontend/src/api/mock/mock.adapter.ts`: 0 matches.
- `git grep -n "mockWordOfTheDay" app/`: 0 matches.
