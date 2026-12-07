# Ticket 097 — SonarCloud Remediation: Frontend TypeScript Vulnerability & Code Smells (68 issues + dead mock file)

## Goal
Resolve ALL 68 SonarCloud issues across `app/frontend/src/**/*.ts` (including the `typescript:S2245` Security Vulnerability in `mock.adapter.ts`) and delete the unused dead legacy file `app/frontend/src/data/mockWordOfTheDay.ts` (`133` duplicated lines, zero importers).

## Scope
ONLY modify/delete `.ts` files under `app/frontend/src/` listed below (plus deleting `app/frontend/src/data/mockWordOfTheDay.ts`) and write `.tickets/097-sonar-frontend-ts/changelog.md`.
Do NOT modify `.vue` files, `app/frontend/bindings/`, `uno.config.ts`, or backend Go files.

## Critical Guardrails
1. **Fix `typescript:S2245` (Vulnerability in `mock.adapter.ts:4692`):** Replace `Math.random()` with a helper using `crypto.getRandomValues(new Uint32Array(1))[0] / 0x100000000` (browser + Bun standard Web Crypto API).
2. **Delete dead file `app/frontend/src/data/mockWordOfTheDay.ts`** after verifying zero references across the repo.
3. **Preserve 100% of `IPalabrarioAPI` contracts & all 73 `bun test` assertions:**
   - For `typescript:S3776` (Cognitive Complexity > 15 in `mock.adapter.ts`, `auth.http.ts`, `http.client.ts`, `arenaRoom.machine.ts`, `studyRound.machine.ts`), extract clean private helper functions/methods without altering external behavior.
   - For `typescript:S7503` (async functions without `await` in `mock.adapter.ts` / `mock.arena-socket.ts`), return `Promise.resolve(...)` or `await` properly while keeping exact `Promise<T>` return types.
   - For `typescript:S4165`, `S1854`, `S3358`, `S6582`, `S6551`, `S6606`, `S2933`, `S4782`, `S7758`, `S7766`, `S7780`, `S7781`, `S8786`, `S6571`, `S6660`, `S4144`, `S1871`, apply clean idiomatic TypeScript fixes.

## Exact SonarCloud Issue Inventory (68 issues across 14 `.ts` files)
### `app/frontend/src/api/live/http/arena.http.ts` (2 issues)
- L250: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L257: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.

### `app/frontend/src/api/live/http/auth.http.ts` (1 issues)
- L88: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 16 to the 15 allowed.

### `app/frontend/src/api/live/http/http.client.ts` (2 issues)
- L10: `[SMELL/MAJOR] typescript:S8786` — Simplify this regular expression to reduce its runtime, as it has super-linear performance due to backtracking.
- L237: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 20 to the 15 allowed.

### `app/frontend/src/api/live/wails/arena.wails.ts` (1 issues)
- L17: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/api/live/wails/auth.wails.ts` (1 issues)
- L15: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/api/live/wails/curation.wails.ts` (1 issues)
- L15: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/api/live/wails/media.wails.ts` (1 issues)
- L11: `[SMELL/MAJOR] typescript:S7758` — Prefer `String.fromCodePoint()` over `String.fromCharCode()`.

### `app/frontend/src/api/live/wails/studio.wails.ts` (1 issues)
- L18: `[SMELL/MAJOR] typescript:S6551` — 'err ?? ""' will use Object's default stringification format ('[object Object]') when stringified.

### `app/frontend/src/api/mock/mock.adapter.ts` (42 issues)
- L147: `[SMELL/MAJOR] typescript:S8786` — Simplify this regular expression to reduce its runtime, as it has super-linear performance due to backtracking.
- L211: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 18 to the 15 allowed.
- L694: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 19 to the 15 allowed.
- L723: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 19 to the 15 allowed.
- L733: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "q" already holds the assigned value along all execution paths.
- L745: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "q" already holds the assigned value along all execution paths.
- L754: `[SMELL/MAJOR] typescript:S1854` — The value assigned to "progressStage" is never read. Use it or remove this assignment.
- L755: `[SMELL/MAJOR] typescript:S1854` — The value assigned to "masteryPercentage" is never read. Use it or remove this assignment.
- L756: `[SMELL/MAJOR] typescript:S1854` — The value assigned to "xpAwarded" is never read. Use it or remove this assignment.
- L760: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "currentIntervalDays" already holds the assigned value along all execution paths.
- L763: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "masteryPercentage" already holds the assigned value along all execution paths.
- L764: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "xpAwarded" already holds the assigned value along all execution paths.
- L768: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "currentIntervalDays" already holds the assigned value along all execution paths.
- L932: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 21 to the 15 allowed.
- L985: `[SMELL/MAJOR] typescript:S7766` — Prefer `Math.max()` to simplify ternary expressions.
- L985: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L987: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L1066: `[SMELL/MAJOR] typescript:S7781` — Prefer `String#replaceAll()` over `String#split().join()`.
- L1083: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 19 to the 15 allowed.
- L1170: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 16 to the 15 allowed.
- L1393: `[SMELL/MAJOR] typescript:S2933` — Mark this member as `readonly`.
- L1425: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L1531: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L1832: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L1854: `[SMELL/MAJOR] typescript:S7503` — Review this async function: it has no await expression.
- L1880: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L2046: `[SMELL/MAJOR] typescript:S6606` — Prefer using nullish coalescing operator (`??=`) instead of an assignment expression, as it is simpler to read.
- L2912: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 18 to the 15 allowed.
- L3152: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 32 to the 15 allowed.
- L3207: `[SMELL/MAJOR] typescript:S1854` — The value assigned to "resolvedMode" is never read. Use it or remove this assignment.
- L3208: `[SMELL/MAJOR] typescript:S1854` — The value assigned to "selectedEntries" is never read. Use it or remove this assignment.
- L3215: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "resolvedMode" already holds the assigned value along all execution paths.
- L3222: `[SMELL/MAJOR] typescript:S4165` — Review this redundant assignment: "resolvedMode" already holds the assigned value along all execution paths.
- L3339: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 43 to the 15 allowed.
- L3368: `[SMELL/MAJOR] typescript:S6660` — Replace this nested "if" with a more direct "else if".
- L3453: `[SMELL/MAJOR] typescript:S4144` — Update this function so that its implementation is not identical to the one on line 3020.
- L3562: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 38 to the 15 allowed.
- L3853: `[SMELL/MAJOR] typescript:S2933` — Mark these members as `readonly`.
- L4692: `[VULN/MAJOR] typescript:S2245` — Make sure that using this pseudorandom number generator is safe here.
- L4823: `[SMELL/MAJOR] typescript:S6606` — Prefer using nullish coalescing operator (`??`) instead of a ternary expression, as it is simpler to read.
- L4869: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L4878: `[SMELL/MAJOR] typescript:S7758` — Prefer `String.fromCodePoint()` over `String.fromCharCode()`.

### `app/frontend/src/api/mock/mock.arena-socket.ts` (11 issues)
- L285: `[SMELL/MAJOR] typescript:S7780` — `String.raw` should be used to avoid escaping `\`.
- L296: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L429: `[SMELL/MAJOR] typescript:S2933` — Mark these members as `readonly`.
- L442: `[SMELL/MAJOR] typescript:S4782` — Consider removing 'undefined' type or '?' specifier, one of them is redundant.
- L503: `[SMELL/MAJOR] typescript:S7503` — Review this async function: it has no await expression.
- L590: `[SMELL/MAJOR] typescript:S7503` — Review this async function: it has no await expression.
- L605: `[SMELL/MAJOR] typescript:S6582` — Prefer using an optional chain expression instead, as it's more concise and easier to read.
- L667: `[SMELL/MAJOR] typescript:S7503` — Review this async function: it has no await expression.
- L825: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L825: `[SMELL/MAJOR] typescript:S3358` — Extract this nested ternary operation into an independent statement.
- L844: `[SMELL/MAJOR] typescript:S7503` — Review this async function: it has no await expression.

### `app/frontend/src/composables/useAuth.ts` (1 issues)
- L37: `[SMELL/MAJOR] typescript:S6606` — Prefer using nullish coalescing operator (`??=`) instead of an assignment expression, as it is simpler to read.

### `app/frontend/src/machines/arenaRoom.machine.ts` (1 issues)
- L76: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 19 to the 15 allowed.

### `app/frontend/src/machines/editorialPolicy.machine.ts` (1 issues)
- L6: `[SMELL/MAJOR] typescript:S6571` — "APPROVED" | "PROPOSED" | "DRAFT" | "HIDDEN" is overridden by string in this union type.

### `app/frontend/src/machines/studyRound.machine.ts` (2 issues)
- L122: `[SMELL/CRITICAL] typescript:S3776` — Refactor this function to reduce its Cognitive Complexity from 34 to the 15 allowed.
- L332: `[SMELL/MAJOR] typescript:S1871` — Merge this case with the identical one on line 164, or update it if it should differ.

