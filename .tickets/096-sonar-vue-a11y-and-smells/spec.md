# Spec 096 — Verification Checks

1. `bun run --cwd app/frontend type-check` (`vue-tsc --noEmit`) exits 0.
2. `bun run --cwd app/frontend build` exits 0.
3. `bun test` in `app/frontend` passes all tests.
4. All 50 `Web:InputWithoutLabelCheck` elements have explicit `aria-label` (or direct `<label for="...">`) attributes, and all 5 mouse-event elements have keyboard equivalents.
5. `git diff --name-only` confirms only `.vue` files under `app/frontend/src/` and ticket changelog were modified.
