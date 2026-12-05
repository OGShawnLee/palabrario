# 062 — Change Log

## Files Changed
- `app/frontend/src/components/SearchModal.vue`: Replaced `Promise.all` with `Promise.allSettled`, added `searchError` reactive state cleared on empty query/close/new search, and rendered a monochrome `role="alert"` banner for full or partial search failures.
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue`: Changed lemma heading from `leading-none` to `leading-tight` and `part_of_speech` margin from `mt-1` to `mt-3`.
- `app/frontend/src/api/config.ts`: Removed `API_MODE_STORAGE_KEY`, `?api=` query param parsing, and `localStorage` persistence; `resolveAdapterKind()` now reads `import.meta.env.VITE_API_MODE` with Wails/HTTP fallback while keeping `isWailsRuntime()` and `isCapacitorRuntime()`.
- `app/frontend/src/api/index.ts`: Added `console.info(\`[Palabrario] API adapter: \${kind}\`)` on singleton initialization.
- `app/frontend/src/api/live/http/http.client.ts`: Removed `SERVER_URL_STORAGE_KEY` and `get/set/clearServerUrlOverride` helpers; URL builders resolve directly from `import.meta.env.VITE_*` / `VITE_SERVER_URL`.
- `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`: Updated adapter-mode and URL resolution tests to match removed `localStorage` overrides.
- `sql/seed_dev.sql`: Added featured official public dev collection (`id_collection = 1`, `Rutas del Español Mexicano`) and `collection_decks` link `(1, 1, 1)` prior to the `setval` sequence sync block.

## Verification
- `bun test` (in `app/frontend/`): exit code `0` (`11 pass, 0 fail`).
- `wails3 task check` (in `app/`): exit code `0` (`wails3 generate bindings`, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`).
- Static hygiene `git grep` checks (`Promise.all(`, `flag_emoji`, `@bindings/palabrario/app/app`, `localStorage`/`API_MODE_STORAGE_KEY`/`URLSearchParams` in `config.ts`, `SERVER_URL_STORAGE_KEY`/`*ServerUrlOverride` in `http.client.ts`): exit code `1` (0 matches).
