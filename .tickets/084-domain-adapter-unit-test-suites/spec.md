# Spec 084 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **All 3 new domain unit test files exist:**
   - `Test-Path app/frontend/src/api/mock/__tests__/curation.spec.ts` is `True`.
   - `Test-Path app/frontend/src/api/mock/__tests__/dictionary.spec.ts` is `True`.
   - `Test-Path app/frontend/src/api/mock/__tests__/studio_arena_governance.spec.ts` is `True`.
2. **All frontend unit tests pass (`bun test`) with `>= 65` passing tests total:**
   - `bun test` in `app/frontend` exits `0` with `0` failures.
3. **Frontend typecheck & build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun run --cwd app/frontend build` exits `0`.
4. **Scope check:**
   - `git status --short` shows only allowed files (plus untouched `MOCK-ENTRY.md`, `infra/terraform/.terraform.lock.hcl`, and `.tickets/085-*`..`087-*`).
