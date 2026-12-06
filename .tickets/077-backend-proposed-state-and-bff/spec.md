# Spec 077 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **Schema, migration, and SQL queries updated:**
   - `Select-String -Path SCHEMA_FINAL.sql -Pattern "'DRAFT',\s*'PROPOSED',\s*'APPROVED',\s*'HIDDEN'"` has `>= 1` match.
   - `Test-Path sql/migrations/002_add_proposed_review_state.sql` is `True`.
   - `Select-String -Path sql/queries/curation.sql -Pattern "WHERE s\.state = 'PROPOSED'"` has `>= 1` match.
   - `Select-String -Path sql/queries/mastery.sql -Pattern "s\.state != 'HIDDEN'"` returns `0` matches.
2. **New backend routes & BFF methods wired:**
   - `Select-String -Path core-service/internal/api/router.go -Pattern "/submit|/withdraw"` has `>= 2` matches.
   - `Select-String -Path app/app_dictionary.go -Pattern "func \(a \*App\) (SubmitProposal|WithdrawProposal)"` has `>= 2` matches.
3. **Go compilation & tests pass:**
   - `go test ./...` in `core-service/` exits `0` (if `postgres-test` is running locally, integration tests pass; at minimum `go test ./...` compiles and passes all non-skipped tests, and `go vet ./...` exits `0`).
   - `go test ./...` in `app/` exits `0`.
   - `go test ./...` in `pkg/...` exits `0`.
4. **Scope check:**
   - `git status --short` shows only allowed files (no changes under `app/frontend/src/`).
