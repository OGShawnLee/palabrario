# Changelog — Ticket 075: Clean Breadcrumbs, Proposal Review Modal & Image Upload Proxy

## Changed Files
1. `app/frontend/src/router/index.ts`
   - Removed `{ label: "Home", to: "/" }` from every route's `meta.breadcrumb`.
   - Removed `meta.breadcrumb` completely from top-level routes (`/collections`, `/decks`, `/arena`, `/u/:username`, `/studio`, `/editor`, `/admin`, `/settings`).
   - Kept `meta.breadcrumb` only on nested/detail routes (`dictionary/word/:id`, `collections/:id`, `decks/:id`, `arena/room/:roomCode`, `arena/history`, `studio/decks/:id`, `studio/collections/:id`), rooted at their parent section.

2. `app/frontend/src/components/ui/AppBreadcrumb.vue`
   - Updated `<nav>` visibility condition from `crumbs.length > 0` to `crumbs.length >= 2`.

3. `app/frontend/src/components/editor/ProposalReviewDialog.vue`
   - Simplified the dossier header: top row now shows the `<h3>` lemma (`text-2xl font-black tracking-tight text-main`) with a single quiet status pill (`Draft` / `Approved` / `Hidden`) on the left and the right-aligned `Quorum X / Y` meter with its 3-segment monochrome bar beneath it.
   - Moved `part_of_speech`, region, CEFR level, usage frequency, and optional `Taboo or vulgar` tag into a clean `·`-separated metadata row below the lemma, followed by `Proposed by <author_full_name> (@<author_user_name>) · <date>`.
   - Removed internal spec codes `(RN07)` and `(RN08)` from visible UI copy.

4. `Caddyfile`
   - Added `handle /api/v1/images/* { reverse_proxy image-service:8002 }` before `handle /api/*`.

5. `app/frontend/vite.config.ts`
   - Added `"/api/v1/images"` proxy entry targeting `http://127.0.0.1:8002` before `"/api"`.

## Verification Results
- `Select-String -Path app/frontend/src/router/index.ts -Pattern 'label:\s*"Home"'`: `0` matches.
- `Select-String -Path app/frontend/src/components/editor/ProposalReviewDialog.vue -Pattern "RN07|RN08|\buppercase\b"`: `0` matches.
- `Select-String -Path Caddyfile -Pattern "/api/v1/images/\*"`: `1` match.
- `Select-String -Path app/frontend/vite.config.ts -Pattern '"/api/v1/images"'`: `1` match.
- `bun test` in `app/frontend`: `19 pass, 0 fail` across 2 files (`exit 0`).
- `bun run --cwd app/frontend build`: passed (`exit 0`).
- Mock E2E suite (`VITE_API_MODE=mock bun run --cwd app/frontend build`, served on `127.0.0.1:9245`, `go test -v -count=1 ./...` in `e2e/` with `GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`, preview server stopped afterward): `6/6` tests passed (`ok palabrario/e2e 20.238s`, `exit 0`).
