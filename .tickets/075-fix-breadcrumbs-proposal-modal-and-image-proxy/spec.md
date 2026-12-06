# Spec 075 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **No `Home` root in `router/index.ts` breadcrumbs:**
   - `Select-String -Path app/frontend/src/router/index.ts -Pattern 'label:\s*"Home"'` returns `0` matches.
2. **No `RN07`, `RN08`, or `uppercase` in `ProposalReviewDialog.vue`:**
   - `Select-String -Path app/frontend/src/components/editor/ProposalReviewDialog.vue -Pattern "RN07|RN08|\buppercase\b"` returns `0` matches.
3. **Image upload proxy present in both `Caddyfile` and `vite.config.ts`:**
   - `Select-String -Path Caddyfile -Pattern "/api/v1/images/\*"` has `>= 1` match.
   - `Select-String -Path app/frontend/vite.config.ts -Pattern '"/api/v1/images"'` has `>= 1` match.
4. **Frontend unit tests pass:**
   - `bun test` in `app/frontend` exits `0`.
5. **TypeScript + Vite build passes:**
   - `bun run --cwd app/frontend build` exits `0`.
6. **E2E suite passes against mock build (all 6/6 tests):**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
7. **Scope check:**
   - `git status --short` shows only allowed files (plus untouched pre-existing `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
