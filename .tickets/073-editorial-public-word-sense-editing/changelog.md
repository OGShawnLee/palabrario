# Ticket 073 Changelog — Editorial Word, Sense & Example Editing on Public Entries

## Changed & New Files

1. `app/frontend/src/components/dictionary/EditWordDialog.vue` (new)
   - Built with `AppDialog` (`size="md"`, `title="Edit Word"`), strict monochrome styling, `rounded-none`, Sentence case labels, and inline `role="alert"` error banner.
   - Loads regions via `api.dictionary.listRegions()` when opened (displaying region `name` only).
   - Edits `lemma`, `part_of_speech` (default POS options plus preserving any existing custom POS value), `gender` (`MALE`, `FEMALE`, `NEUTRAL`, `AMBIGUOUS`), `origin_region_code`, `etymology`, and `friendly_blurb`.
   - Submits `api.dictionary.updateWord(word.id_word, payload)`, emits `saved`, and closes.

2. `app/frontend/src/components/dictionary/EditSenseDialog.vue` (new)
   - Built with `AppDialog` (`size="lg"`), supporting `mode: "edit" | "create"`.
   - Loads regions via `api.dictionary.listRegions()` (displaying region `name` only).
   - Edits `region_code`, `short_definition` (max 255 chars), `definition`, `cultural_note`, `cefr_level` (`A1`–`C2`, `NATIVO`), `usage_frequency` (`EVERYDAY`, `COMMON`, `SLANG`, `RARE`, `ARCHAIC`), `is_primary`, and `is_taboo_or_vulgar`.
   - In `create` mode: supports optional initial example (`sentence` min 5 chars + `source`) and calls `api.dictionary.createSense(wordId, payload)`.
   - In `edit` mode:
     - Calls `api.dictionary.updateSense(sense.id_sense, payload)`.
     - Inline **Examples** section: edit & save (`api.dictionary.updateExample`), remove (`api.dictionary.deleteExample`), and add (`api.dictionary.createExample`) examples, syncing local state and emitting `saved`.
     - Inline two-step **Delete sense** confirmation (`Delete Sense` → `Confirm Delete` / `Cancel`, calling `api.dictionary.deleteSense(sense.id_sense)`), disabled with a quiet note (`A word must keep at least one sense.`) when `totalSenses <= 1`.

3. `app/frontend/src/views/WordDetailView.vue`
   - Reads `currentUser` from `useAuth()`, computes `canEdit` for `AccountRole.RoleEditor` and `AccountRole.RoleAdmin`, passes `:editable="canEdit"` to `<WordOfTheDayCard>`, and handles `@updated="load"` to re-fetch canonical `WordDetail`.

4. `app/frontend/src/components/dictionary/WordOfTheDayCard.vue`
   - Preserved existing `mt-6 mb-9` spacing on `part_of_speech`.
   - Added `editable?: boolean` prop (default `false`) and `updated` emit.
   - When `editable` is `true`: renders `+ Add Sense` above the senses grid, `Edit Sense` on each sense card action row, `Edit Word` in the action footer, and mounts `EditWordDialog` and `EditSenseDialog`. When `editable` is `false`, none of these controls or dialogs are rendered.

## Verification Results

- `Test-Path` on `EditWordDialog.vue` and `EditSenseDialog.vue`: `True`, `True`.
- `Select-String` for `window.confirm|window.alert|\buppercase\b` across `WordDetailView.vue`, `WordOfTheDayCard.vue`, `EditWordDialog.vue`, `EditSenseDialog.vue`: `0` matches.
- `Select-String` for `api.dictionary.updateWord` in `EditWordDialog.vue`: `1` match.
- `Select-String` for `api.dictionary.(createSense|updateSense|deleteSense|createExample|updateExample|deleteExample)` in `EditSenseDialog.vue`: all 6 methods matched.
- `bun test` in `app/frontend`: `19 pass, 0 fail` (80 `expect()` calls, exit `0`).
- `bun run --cwd app/frontend build`: passed (exit `0`).
- `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`): all 6 E2E tests passed (`ok palabrario/e2e 26.938s`, exit `0`), preview server stopped cleanly afterward.
