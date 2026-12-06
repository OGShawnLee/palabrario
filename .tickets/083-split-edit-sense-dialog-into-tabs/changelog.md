# Changelog — Ticket 083: Split `EditSenseDialog.vue` into Modular Tab Components

## Summary
- **Extracted `SenseDetailsTab.vue`:** Moved the `01 Details` form template (Region select, CEFR level, Usage frequency, Short definition, Full definition, Cultural note, Primary & Taboo checkboxes), `CEFR_OPTIONS`, `FREQUENCY_OPTIONS`, and `.auto-grow-textarea` style into `app/frontend/src/components/dictionary/SenseDetailsTab.vue` using `defineModel` + typed props.
- **Extracted `SenseExamplesTab.vue`:** Moved the `02 Examples` UI and inline example CRUD handlers (`handleSaveExample`, `handleRemoveExample`, `handleAddExample`) for both `create` and `edit` modes into `app/frontend/src/components/dictionary/SenseExamplesTab.vue`.
- **Extracted `SenseMediaConceptsTab.vue`:** Moved the `03 Media & Concepts` UI, image upload/cropper/removal handlers (`ImageCropDialog` wiring), and semantic concept search/link/unlink/create handlers into `app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue`.
- **Slimmed `EditSenseDialog.vue` shell:** Retained `AppDialog`, the tab bar, `SenseEditorOperation` state machine, region loading, `handleSubmit` (`createSense` / `updateSense`), two-step `Delete Sense`, and persistent footer with zero external prop or emit changes.

## Line Counts (Before / After)
| File | Before | After |
| :--- | ---: | ---: |
| `app/frontend/src/components/dictionary/EditSenseDialog.vue` | 1,182 | 434 |
| `app/frontend/src/components/dictionary/SenseDetailsTab.vue` | — | 139 |
| `app/frontend/src/components/dictionary/SenseExamplesTab.vue` | — | 252 |
| `app/frontend/src/components/dictionary/SenseMediaConceptsTab.vue` | — | 401 |

## Verification Results
- Line count check: `EditSenseDialog.vue` is `434` lines (`<= 450`).
- Forbidden pattern check (`window.confirm|window.alert|\buppercase\b|font-mono`) across all 4 files: `0` matches.
- `bun x vue-tsc --noEmit` (in `app/frontend`): exited `0`.
- `bun test` (in `app/frontend`): `36 pass, 0 fail` across 5 files.
- `VITE_API_MODE=mock bun run --cwd app/frontend build`: exited `0`.
- `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`): `6/6` E2E tests passed (`exit 0`), preview server stopped afterward.
