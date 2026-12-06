# Ticket 081 — Changelog

## Summary of Changes

1. **Hydrated `concept_ids` Across SQL, `sqlc`, Go Models, Services, Wails Bindings, and Mock Adapter:**
   - Added `GetConceptIDsBySenseID` and `GetConceptMappingsByWordID` queries to `sql/queries/dictionary.sql` and regenerated `core-service/internal/db/dictionary.sql.go` via `sqlc generate`.
   - Added `ConceptIDs []int \`json:"concept_ids,omitempty"\`` to `SenseDetail` (`pkg/models/dictionary.go`) and `SenseQuorumItem` (`pkg/models/curation.go`).
   - Populated `ConceptIDs` in `core-service/internal/service/dictionary_service.go` (`GetWordDetail` and `getSenseDetailByID`) and `core-service/internal/service/curation_service.go` (`GetProposalDetail`).
   - Regenerated Wails TypeScript bindings (`app/frontend/bindings/palabrario/pkg/models/models.ts`) via `wails3 task bindings`.
   - Updated `app/frontend/src/api/mock/mock.adapter.ts` to persist `concept_ids` in `createSenseInternal` and hydrate `concept_ids` on `getWordById` and `getProposalDetail`.

2. **In-Place Reload in `WordDetailView.vue` & Synced `WordOfTheDayCard.vue`:**
   - Updated `app/frontend/src/views/WordDetailView.vue` so `isLoading` is only toggled on initial load or when navigating to a different word ID; background `@updated` refreshes update `word` in place without unmounting `<WordOfTheDayCard>` or open modals.
   - Updated `app/frontend/src/components/dictionary/WordOfTheDayCard.vue` to track `senseToEditId` and derive `senseToEdit` via `computed` so it stays synced with `props.word.senses` across background refreshes.

3. **Explicit Linked vs Available Semantic Concepts UI in `EditSenseDialog.vue`:**
   - Updated `app/frontend/src/components/dictionary/EditSenseDialog.vue` to hydrate `selectedConceptIds` from `effectiveSense.concept_ids` on open, and to avoid wiping form state or switching tabs when `props.sense` refreshes in the background while `open` remains `true`.
   - Replaced the ambiguous concept toggle list with two explicit monochrome sections:
     - **Linked concepts (`N`)**: solid black (`bg-main text-white`) rows showing `concept_key` + description with an explicit `×` unlink button (`aria-label="Unlink concept"`).
     - **Available concepts**: search + `+ New concept` toggle + hairline-bordered rows (`bg-white border border-light`) with an explicit `+ Link` button (`button-side button--small`).

## Verification Results

- **Spec Check 1:** `GetConceptIDsBySenseID|GetConceptMappingsByWordID` (`2` matches), `concept_ids` in models (`3` matches).
- **Spec Check 2:** `+ Link|Unlink concept` in `EditSenseDialog.vue` (`2` matches); forbidden patterns (`window.confirm|window.alert|\buppercase\b`) across touched Vue files (`0` matches).
- **Spec Check 3 (Go):**
  - `go vet ./...` in `core-service/` — PASS (exit 0)
  - `go test ./...` in `app/` — PASS (exit 0)
  - `go test ./pkg/...` — PASS (exit 0)
- **Spec Check 4 (Frontend):**
  - `bun x vue-tsc --noEmit` in `app/frontend` — PASS (exit 0)
  - `bun test` in `app/frontend` — PASS (`19 pass, 0 fail`)
  - `bun run --cwd app/frontend build` — PASS (exit 0)
- **Spec Check 5 (Mock E2E):** `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9246`, preview server stopped afterward) — **6/6 tests passed** (exit 0).
- **Spec Check 6 (Scope):** `git status --short` shows only allowed files (plus `.github/workflows/deploy.yml` edited by Router, and untouched `MOCK-ENTRY.md` and `infra/terraform/.terraform.lock.hcl`).
