# Spec 088 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **Zero duplicate `id="..."` attributes in any `.vue` file under `app/frontend/src/`:**
   - PowerShell check:
     ```powershell
     $dupFiles = Get-ChildItem -Path app/frontend/src -Recurse -Filter *.vue | ForEach-Object {
       $hits = Select-String -Path $_.FullName -Pattern '(?<![:\w-])id="([^"]+)"' -AllMatches
       if ($hits) {
         $ids = $hits | ForEach-Object { $_.Matches } | ForEach-Object { $_.Groups[1].Value }
         $dups = $ids | Group-Object | Where-Object { $_.Count -gt 1 }
         if ($dups) { "$($_.Name): $($dups.Name -join ',')" }
       }
     }
     ```
     returns `0` duplicate entries.
   - Zero `<FormField` occurrences using `id=` or `:id=` (`Select-String -Path app/frontend/src -Recurse` pattern `<FormField[^>]*\s:?id=` returns `0` matches).
2. **All 7 extracted components exist and parent shells meet line-count targets:**
   - `Test-Path` is `True` for `ProposalStepWordRegion.vue`, `ProposalStepDefinition.vue`, `ProposalStepMediaConcepts.vue`, `SettingsProfileSection.vue`, `SettingsSecuritySection.vue`, `SettingsTicketsSection.vue`, `SettingsEditorialSection.vue`.
   - `(Get-Content app/frontend/src/components/editor/LexiconProposalForm.vue).Count` is `<= 400`.
   - `(Get-Content app/frontend/src/views/SettingsView.vue).Count` is `<= 200`.
3. **No forbidden patterns in any new/touched Vue files:**
   - Zero matches for `window\.confirm|window\.alert|\buppercase\b|font-mono` across all new and edited `.vue` files in this ticket.
4. **Frontend typecheck, unit tests (`66/66`), and build pass:**
   - `bun x vue-tsc --noEmit` in `app/frontend` exits `0`.
   - `bun test` in `app/frontend` exits `0` (`66 pass, 0 fail`).
   - `bun run --cwd app/frontend build` exits `0`.
5. **Full modular E2E suite (`18/18`) passes against mock build:**
   - `VITE_API_MODE=mock bun run --cwd app/frontend build`
   - Serve `app/frontend/dist` on `127.0.0.1:9245` temporarily and run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`), then stop the preview server. All 18 E2E tests pass (`exit 0`).
6. **Scope check:**
   - `git status --short` shows only allowed files from Ticket `088` (plus uncommitted `084`–`087` test files, `.routing/PROGRESS.md`, and untouched `MOCK-ENTRY.md` / `infra/terraform/.terraform.lock.hcl`).
