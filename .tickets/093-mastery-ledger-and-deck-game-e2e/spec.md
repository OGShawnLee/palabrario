# 093 — Verification Spec

Every check below must pass with exit code `0` before the Router accepts Ticket `093`.

1. **Frontend Typecheck, Unit Tests & Production Build:**
   - Inside `app/frontend/`: `bun x vue-tsc --noEmit` exits `0`.
   - Inside `app/frontend/`: `bun test` exits `0` (`0` failures).
   - Inside `app/frontend/`: `bun run build` exits `0`.

2. **Design System & Accessibility Static Audits (Zero Hits):**
   - Zero occurrences of `font-mono`, `monospace`, `<code`, `flag_emoji`, `window.confirm`, `window.alert`, or `window.prompt` in all files created/edited by Ticket `093`.
   - Each newly created `.vue` file (`MasteryItemsTable.vue`, `XPLedgerList.vue`, `AchievementsGrid.vue`, `StudioMasteryView.vue`) is under `350` LOC.
   - `ProfileBadgesSection.vue` maps `COMPETITION` → `Trophy` and `DIALECT_EXPLORER` → `Compass` and opens `AchievementDetailDialog`.

3. **E2E Compilation & Vet:**
   - Inside `e2e/` (`GOWORK=off`): `go vet ./...` and `go test -c ./...` exit `0` (delete compiled `e2e.test.exe` if generated).
   - `e2e/studio_test.go` includes `TestE2E_SoloDeckGameRoundAndMasteryLedger`.

4. **Scope Integrity:**
   - No edits in `core-service/`, `pkg/`, `sql/`, `SCHEMA_FINAL.sql`, `app/*.go`, `app/frontend/bindings/`, `app/frontend/src/api/`, `app/frontend/src/machines/`, `app/frontend/uno.config.ts`, or `.routing/`.
   - `.tickets/093-mastery-ledger-and-deck-game-e2e/changelog.md` exists and documents all changes, line counts, and outputs.
