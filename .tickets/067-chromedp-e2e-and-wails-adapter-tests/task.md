# 067 — Go `chromedp` E2E UI Suite, `WailsAdapter` Unit Tests & CI Integration

| Field | Value |
| :--- | :--- |
| **ID** | `067` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking — warm reuse from Ticket `062`) |
| **Role** | QA & Frontend Testing Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `e2e/go.mod` (create — isolated Go module `palabrario/e2e` with `github.com/chromedp/chromedp` so root `go.mod` and backend Docker builds stay zero-bloat)
- `e2e/go.sum` (create via `go mod tidy` in `e2e/`)
- `e2e/e2e_test.go` (create — headless Chrome `chromedp` full-flow UI suite against `E2E_BASE_URL`, defaulting to `http://127.0.0.1:9245`)
- `app/frontend/src/api/live/wails/__tests__/wails.adapter.test.ts` (create — `bun test` parity suite for `WailsAdapter` mocking `@bindings/palabrario/app/app.js`)
- `Taskfile.yml` (edit — add `test:e2e` task running `go test -v -count=1 ./...` in `e2e/`)
- `.github/workflows/ci.yml` (edit — add `e2e` job that builds `app/frontend` in `mock` mode, serves `dist` via `vite preview --port 9245 --host 127.0.0.1`, and runs `go test -v -count=1 ./...` in `e2e/` using `ubuntu-latest`'s pre-installed Chrome)
- `.tickets/067-chromedp-e2e-and-wails-adapter-tests/changelog.md` (create)

Must not touch:
- Root `go.mod`, `go.sum`, `go.work`, `Dockerfile`, `docker-compose.yml`, `SCHEMA_FINAL.sql`, `infra/`, `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/frontend/uno.config.ts`, `MOCK-ENTRY.md`.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [app/frontend/src/router/index.ts](../../app/frontend/src/router/index.ts) (note: `createWebHashHistory()` — routes are `#/dictionary`, `#/auth/sign-in`, `#/studio`, `#/arena`, `#/editor`, `#/admin`, `#/settings`, etc.)
- [app/frontend/src/api/live/wails/dictionary.wails.ts](../../app/frontend/src/api/live/wails/dictionary.wails.ts)
- [app/frontend/src/api/live/wails/studio.wails.ts](../../app/frontend/src/api/live/wails/studio.wails.ts)
- [app/frontend/src/api/live/wails/wails.adapter.ts](../../app/frontend/src/api/live/wails/wails.adapter.ts)
- [app/frontend/src/api/mock/mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts) (inspect exact mock credentials/accounts, words, collections, decks, and Arena rooms before writing assertions)
- [.github/workflows/ci.yml](../../.github/workflows/ci.yml)
- [Taskfile.yml](../../Taskfile.yml)

## Task
1. **Create Isolated Go `chromedp` E2E Module (`e2e/`):**
   - Initialize `e2e/go.mod` (`module palabrario/e2e`, `go 1.25.0`) and add `github.com/chromedp/chromedp`.
   - Implement `e2e/e2e_test.go` using headless Chrome (`chromedp.NewExecAllocator` with `Headless`, `NoSandbox`, `DisableGPU`, `WindowSize(1280, 900)` and optional `E2E_CHROME_PATH` override) targeting `E2E_BASE_URL` (default `http://127.0.0.1:9245`).
   - Add a clean helper to navigate hash routes (`baseURL + "/#" + path`), wait for visible text/selectors with reasonable timeouts (15s), and fail with current URL + visible body excerpt on error.
   - Cover 6 core user journeys against the built `mock` frontend (inspect mock data + view templates first so every selector, button label, and credential is 100% exact):
     1. `TestE2E_PublicDiscoveryAndSearch`: `/dictionary` loads Word of the Day + featured collections; click into `/dictionary/word/:id`; open global search modal (`button[role="combobox"]`), type a seeded mock lemma (e.g. `popote` or `apapachar`), verify results render, click a result and land on its detail route; verify `/collections` and `/decks` render items.
     2. `TestE2E_AuthGuardsSignInAndProfile`: unauthenticated `/studio` redirects to `/auth/sign-in`; submit invalid credentials and assert `role="alert"` error; sign in with mock learner credentials; verify `/settings` loads and sign out works.
     3. `TestE2E_StudioCreateDeck`: signed-in user visits `/studio`, creates a new deck via the UI form, and verifies the created deck renders.
     4. `TestE2E_ArenaLobbyAndHistory`: signed-in user visits `/arena`, verifies public rooms/lobby UI renders, and visits `/arena/history`.
     5. `TestE2E_EditorRoleAccess`: sign in as mock editor account, visit `/editor`, verify proposal wizard & curation queue render without redirect.
     6. `TestE2E_AdminOrRoleGuard`: verify learner account visiting `/admin` is redirected away (RBAC guard), and admin/permitted view behaves per `router/index.ts`.
   - Run `e2e/` live locally against `bun run --cwd app/frontend build -- --mode mock` + `bun run --cwd app/frontend preview -- --host 127.0.0.1 --port 9245` (cleanly stopping the preview server afterward) to prove all 6 E2E tests pass in real headless Chrome on this machine!
2. **Create `WailsAdapter` Unit Test Suite (`app/frontend/src/api/live/wails/__tests__/wails.adapter.test.ts`):**
   - Use `bun:test` (`mock.module("@bindings/palabrario/app/app.js", ...)`) to test `WailsDictionaryAdapter` and `WailsStudioAdapter` parity:
     - `searchWords`, `listRegions`, `listCollections`, `listDecks`, `searchDecks`, `searchCollections` normalize `null`/`undefined` bindings returns to `[]`.
     - `getWordOfTheDay`, `getWordById` normalize `null`/`undefined` to `null`.
     - `getCollection` and `getDeck` return `null` on `404` / `"not found"` errors, and **re-throw** on `403` / `"forbidden"` or `500` errors (preserving `404 -> null` vs `403 -> throw`).
     - `createWord` / `createDeck` / `createCollection` throw when binding returns `null`.
3. **Wire `Taskfile.yml` & `.github/workflows/ci.yml`:**
   - Add `test:e2e` task in `Taskfile.yml` (`dir: e2e`, `go test -v -count=1 ./...`).
   - Add an `e2e` job in `.github/workflows/ci.yml` (`ubuntu-latest`): checkout, setup Bun + Go `1.25`, `bun install --frozen-lockfile`, `bun run --cwd app/frontend build -- --mode mock`, start `bun run --cwd app/frontend preview -- --host 127.0.0.1 --port 9245 &`, wait for `http://127.0.0.1:9245`, and run `go test -v -count=1 ./...` in `e2e/`.

## Pitfalls & Non-Goals
- Do NOT add `chromedp` to root `go.mod` — keep `e2e/go.mod` completely separate so backend Docker images never download `chromedp`.
- `router/index.ts` uses `createWebHashHistory()` — always navigate via `/#/route`, not `/route`.
- Always read the actual mock account emails/passwords in `app/frontend/src/api/mock/` before writing E2E login steps; never guess credentials.
- Make sure any temporary `vite preview` server started during local verification is terminated before finishing.

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/067-chromedp-e2e-and-wails-adapter-tests/changelog.md` (max ~40 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary.
- **Proposals / Issues:** any notes or UI bugs uncovered by the E2E run.
