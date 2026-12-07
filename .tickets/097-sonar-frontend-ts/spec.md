# Spec 097 — Verification Checks

1. `bun test` in `app/frontend` passes all 73+ tests with 0 failures.
2. `bun run --cwd app/frontend type-check` exits 0.
3. `app/frontend/src/data/mockWordOfTheDay.ts` is deleted and zero references remain.
4. Zero `Math.random()` remains in `app/frontend/src/api/mock/mock.adapter.ts`.
