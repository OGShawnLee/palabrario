# 091 — Verification Spec

Every check below must pass with exit code `0` before the Router accepts Ticket `091`.

1. **3-Way Adapter Parity:**
   - `app/frontend/src/api/contract/mastery.contract.ts`, `app/frontend/src/api/live/http/mastery.http.ts`, `app/frontend/src/api/live/wails/mastery.wails.ts`, and `app/frontend/src/api/mock/mock.adapter.ts` all implement `startStudyRound`, `submitRoundAnswer`, and `completeStudyRound` with matching signatures.
   - `app/frontend/src/api/mock/fixtures/user.fixture.ts` defines all 12 canonical backend achievement slugs with populated `milestones` arrays.

2. **TypeScript Typecheck & Production Build:**
   - Inside `app/frontend/`: `bun x vue-tsc --noEmit` exits `0`.
   - Inside `app/frontend/`: `bun run build` exits `0`.

3. **Full Frontend Unit Test Suite (`bun test`):**
   - Inside `app/frontend/`: `bun test` exits `0` with `0` failures across all existing tests (66+) plus the new `studyRound.machine.spec.ts` and `mastery_rounds.spec.ts` suites.

4. **Pure State Machine Isolation:**
   - `app/frontend/src/machines/studyRound.machine.ts` has zero imports from `vue`, `vue-router`, or DOM APIs (`window`, `document`, `localStorage`).

5. **Scope Integrity:**
   - No edits in `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `app/frontend/src/views/`, `app/frontend/src/components/`, `app/frontend/src/router/`, `e2e/`, or `.routing/`.
   - `.tickets/091-deck-game-adapters-and-state-machine/changelog.md` exists and records all changes and test outputs.
