# Spec 072 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **No bare `window._wails` check in `config.ts`:**
   - `Select-String -Path app/frontend/src/api/config.ts -Pattern "w\._wails !== undefined"` returns `0` matches.
2. **No `uppercase` CSS class in redesigned `/admin` files:**
   - `Select-String -Path app/frontend/src/views/AdminView.vue,app/frontend/src/components/admin/AdminReportsTab.vue,app/frontend/src/components/admin/AdminEditorRequestsTab.vue,app/frontend/src/components/admin/AdminUsersTab.vue,app/frontend/src/components/admin/AdminTicketsTab.vue -Pattern "\buppercase\b"` returns `0` matches.
3. **Frontend unit tests pass (including new `isWailsRuntime()` stub tests):**
   - `bun test` in `app/frontend` exits `0`.
4. **TypeScript + Vite build passes:**
   - `bun run --cwd app/frontend build` exits `0`.
5. **E2E suite passes against mock build (verifying `TestE2E_AdminOrRoleGuard` and zero regressions):**
   - Build mock frontend: `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 6 E2E tests pass (`exit 0`).
6. **Scope check:**
   - `git status --short` shows only allowed files (plus pre-existing untracked `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl` untouched).
