# 062 — Acceptance Spec

## Build & Test Gates
- [x] `wails3 task check` (in `app/`) exits `0`.
- [x] `bun test` (in `app/frontend/`) exits `0`.

## Functional & Simplification Assertions
- [x] `app/frontend/src/components/SearchModal.vue` uses `Promise.allSettled`, has `0` occurrences of `Promise.all(`, defines `searchError`, and renders `role="alert"`.
- [x] `app/frontend/src/components/dictionary/WordOfTheDayCard.vue` uses `leading-tight` on the lemma heading and `mt-3` (not `mt-1`) on the `part_of_speech` row.
- [x] `app/frontend/src/api/config.ts` has `0` occurrences of `localStorage`, `API_MODE_STORAGE_KEY`, or `URLSearchParams`, and keeps `isWailsRuntime`, `isCapacitorRuntime`, and `resolveAdapterKind`.
- [x] `app/frontend/src/api/live/http/http.client.ts` has `0` occurrences of `SERVER_URL_STORAGE_KEY`, `setServerUrlOverride`, or `getServerUrlOverride`.
- [x] `sql/seed_dev.sql` inserts `id_collection = 1` into `collections` (`is_public = true`, `is_featured = true`, `is_official = true`) and links `(1, 1, 1)` in `collection_decks` prior to the `setval` sync block.
- [x] `SCHEMA_FINAL.sql` is untouched (`git diff --name-only` does not contain `SCHEMA_FINAL.sql`).

## Static Hygiene & Scope
- [x] `0` imports of `@bindings/palabrario/app/app` in `SearchModal.vue`.
- [x] `0` occurrences of `flag_emoji` or raw dialect codes rendered in modified Vue files.
- [x] `git diff --name-only` contains only files in `Scope`, HEAD is unchanged, and `.tickets/062-fix-frontend-live-testing-bugs/changelog.md` exists.
