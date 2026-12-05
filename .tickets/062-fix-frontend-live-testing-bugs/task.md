# 062 — Fix Frontend Live-Testing Bugs & Simplify Adapter Config (QA Batch)

| Field | Value |
| :--- | :--- |
| **ID** | `062` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking) |
| **Role** | Full-Stack QA & Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Draft Batch Note:** Kept in `draft` while collecting any additional live-testing / Wails bugs before dispatch.

## Scope

May create or edit:
- `app/frontend/src/components/SearchModal.vue` (`Promise.all` $\to$ `Promise.allSettled` + monochrome `role="alert"` error banner)
- `app/frontend/src/components/dictionary/WordOfTheDayCard.vue` (increase lemma `leading-tight` and `mt-3` on `part_of_speech` so descenders like `p`/`g`/`y` never collide with `sustantivo` on Word of the Day or `/dictionary/word/:id`)
- `app/frontend/src/api/config.ts` (remove unused `API_MODE_STORAGE_KEY`, `?api=` query param, and `localStorage` mode persistence)
- `app/frontend/src/api/index.ts` (add 1-line startup console log showing active adapter kind)
- `app/frontend/src/api/live/http/http.client.ts` (remove unused `SERVER_URL_STORAGE_KEY` and `get/set/clearServerUrlOverride` helpers)
- `app/frontend/src/api/live/http/__tests__/` (update tests to match removed `localStorage` server-URL override helpers)
- `sql/seed_dev.sql` (add 1 featured official public dev collection linking deck `1` (`Mexicanismos Indispensables`) so `/dictionary` and `/collections` render collections in local dev & tests)
- *(Additional files will be appended here if more live-testing bugs are found before dispatch)*
- `.tickets/062-fix-frontend-live-testing-bugs/changelog.md` (create)

Must not touch:
- `app/frontend/uno.config.ts`, `SCHEMA_FINAL.sql`, Go backend (`core-service/`, `realtime-service/`, `image-service/`, `pkg/`), `.routing/`, `.agents/`, `MOCK-ENTRY.md`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [app/frontend/src/components/SearchModal.vue](../../app/frontend/src/components/SearchModal.vue#L40-L100)
- [app/frontend/src/components/dictionary/WordOfTheDayCard.vue](../../app/frontend/src/components/dictionary/WordOfTheDayCard.vue#L120-L135)
- [app/frontend/src/api/config.ts](../../app/frontend/src/api/config.ts)
- [app/frontend/src/api/index.ts](../../app/frontend/src/api/index.ts)
- [app/frontend/src/api/live/http/http.client.ts](../../app/frontend/src/api/live/http/http.client.ts#L1-L95)
- [sql/seed_dev.sql](../../sql/seed_dev.sql)
- [.routing/DESIGN.md](../../.routing/DESIGN.md)

## Task

1. **Harden `SearchModal.vue` Partial-Failure Resilience (`L40-L85`):**
   - Add a reactive `searchError = ref<string | null>(null)` cleared on empty query, modal close/reset, or new search start.
   - Replace `Promise.all([searchWords, searchDecks, searchCollections])` with `Promise.allSettled([...])`.
   - Populate each result array (`dictionaryResults`, `deckResults`, `collectionResults`) independently from fulfilled promises (`[]` for rejected ones).
   - If all 3 fail, set `searchError` to `"Search is temporarily unavailable. Check your connection and try again."`; if 1–2 fail while others succeed, show a quiet monochrome warning note so partial results remain usable.
   - Render `searchError` inside the modal results area with `role="alert"` and monochrome styling (`border border-main bg-white px-4 py-3 text-sm text-main`).
2. **Simplify `app/frontend/src/api/config.ts` & Log Active Adapter in `index.ts`:**
   - Remove `API_MODE_STORAGE_KEY`, `?api=` URL query-param parsing, and `localStorage` persistence.
   - Keep `APIMode`, `isWailsRuntime()`, `isCapacitorRuntime()`, and `resolveAdapterKind()` using only `import.meta.env.VITE_API_MODE` (`"wails" | "http" | "mock"`) with fallback `isWailsRuntime() ? "wails" : "http"`.
   - In `app/frontend/src/api/index.ts`, log `[Palabrario] API adapter: ${kind}` via `console.info` once when creating the singleton.
3. **Clean Unused `localStorage` URL Overrides in `http.client.ts`:**
   - Remove `SERVER_URL_STORAGE_KEY`, `getServerUrlOverride`, `setServerUrlOverride`, and `clearServerUrlOverride` from `app/frontend/src/api/live/http/http.client.ts`; resolve base URLs cleanly from `import.meta.env.VITE_SERVER_URL` (empty string `""` = same-origin).
   - Update affected tests in `app/frontend/src/api/live/http/__tests__/` so `bun test` exits `0`.
4. **Seed 1 Featured Official Collection in `sql/seed_dev.sql` (Dev/Test Only):**
   - Insert 1 official featured public collection (`id_collection = 1`, `id_user = 'b1111111-0000-0000-0000-000000000001'`, `is_public = true`, `is_featured = true`, `is_official = true`, authentic Spanish title/description such as `'Rutas del Español Mexicano'`), `ON CONFLICT (id_collection) DO NOTHING`.
   - Link `(1, 1, 1)` in `collection_decks` (`ON CONFLICT (id_collection, id_deck) DO NOTHING`) before the dynamic `setval` sequence sync block.
5. **Fix Lemma Descender Spacing in `WordOfTheDayCard.vue` (`L127-L133`):**
   - On line 127 (`<component :is="headingTag" ...>`), change `leading-none` to `leading-tight` so descenders (`p`, `g`, `q`, `y`, `j`) are not clipped tightly against the next line.
   - On line 131 (`{{ word.part_of_speech }}`), change `mt-1 mb-9` to `mt-3 mb-9` (fixes both `/dictionary` Word of the Day and `/dictionary/word/:id` since `WordDetailView.vue` reuses `WordOfTheDayCard`).

## Pitfalls & Non-Goals
- **Never touch `SCHEMA_FINAL.sql`:** Production DB must remain clean with zero demo collections/decks.
- **Keep `isCapacitorRuntime()` in `config.ts`** — `http.client.ts` uses it for `@capacitor/preferences` refresh-token storage on Android.
- **Preserve request sequence cancellation (`latestRequestId`)** in `SearchModal.vue`.
- **No raw Go/SQL errors or emojis** in the `role="alert"` banner; English UI copy only.

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/062-fix-frontend-live-testing-bugs/changelog.md` (max ~35 lines):
- **Files Changed:** concise list.
- **Verification:** exact commands + exit codes.
