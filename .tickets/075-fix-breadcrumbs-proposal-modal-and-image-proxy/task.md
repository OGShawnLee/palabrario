# Ticket 075 — Clean Breadcrumbs, Proposal Review Modal & Image Upload Proxy

## Context
Three focused post-launch fixes identified during live testing:
1. **Breadcrumbs inherit from `/home`:** Every route in `router/index.ts` prepends `{ label: "Home", to: "/" }` (the marketing landing page), even on top-level app sections (`/admin`, `/editor`, `/studio`, `/collections`, `/decks`, `/arena`, `/settings`, `/u/:username`).
2. **Proposal Review Modal (`ProposalReviewDialog.vue`)** has a busy, cluttered header (lemma + 4 stacked badges + misaligned quorum bar) and leaks internal spec codes (`(RN07)`, `(RN08)`) in visible UI copy.
3. **Image uploads return `404 Not Found`:** `HTTPMediaAdapter` posts to `/api/v1/images/upload`, which hits `handle /api/*` in `Caddyfile` (routing to `core-service:8000` instead of `image-service:8002`) and `/api` in `vite.config.ts` (routing to `127.0.0.1:8000` instead of `127.0.0.1:8002`).

## Scope
### Allowed files
- `app/frontend/src/router/index.ts`
- `app/frontend/src/components/ui/AppBreadcrumb.vue`
- `app/frontend/src/components/editor/ProposalReviewDialog.vue`
- `Caddyfile`
- `app/frontend/vite.config.ts`
- `.tickets/075-fix-breadcrumbs-proposal-modal-and-image-proxy/changelog.md`

### Out of scope
- Do NOT edit `core-service/`, `image-service/`, `app/app.go`, `uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. Breadcrumbs (`router/index.ts` & `AppBreadcrumb.vue`)
- Remove `{ label: "Home", to: "/" }` from every route's `meta.breadcrumb`.
- Remove `meta.breadcrumb` completely from all top-level routes (`/collections`, `/decks`, `/arena`, `/u/:username`, `/studio`, `/editor`, `/admin`, `/settings`).
- Keep `meta.breadcrumb` ONLY on true nested/detail routes, rooted at their real parent section:
  - `dictionary/word/:id` → `[{ label: "Dictionary", to: "/dictionary" }, { label: "Word Detail" }]`
  - `collections/:id` → `[{ label: "Collections", to: "/collections" }, { label: "Collection Detail" }]`
  - `decks/:id` → `[{ label: "Decks", to: "/decks" }, { label: "Deck Detail" }]`
  - `arena/room/:roomCode` → `[{ label: "Arena", to: "/arena" }, { label: "Room" }]`
  - `arena/history` → `[{ label: "Arena", to: "/arena" }, { label: "Match History" }]`
  - `studio/decks/:id` → `[{ label: "Studio", to: "/studio" }, { label: "Deck" }]`
  - `studio/collections/:id` → `[{ label: "Studio", to: "/studio" }, { label: "Collection" }]`
- In `AppBreadcrumb.vue`: render `<nav>` only when `crumbs.length >= 2`.

### 2. Proposal Review Modal (`ProposalReviewDialog.vue`)
- **Clean up header layout:**
  - Replace the busy row of 4+ inline badges next to the lemma with a calm, structured monochrome dossier header:
    - Top row: `<h3>` lemma (`text-2xl font-black tracking-tight text-main`) on the left, single quiet status pill (`Draft` / `Approved` / `Hidden`) + right-aligned `Quorum X / Y` meter (with the 3-segment monochrome bar neatly aligned beneath it).
    - Metadata row below the lemma: clean inline text separated by `·` (`part_of_speech · Region · CEFR · Frequency`, plus `Taboo or vulgar` pill/tag only if flagged), followed by `Proposed by <author_full_name> (@<author_user_name>) · <date>`.
- **Remove all internal requirement codes (`RN07`, `RN08`):**
  - Replace `"You cannot vote on your own proposal (RN07)."` with `"You cannot vote on your own proposal."`
  - Replace `"Direct state transition (RN08)"` with `"Direct state transition"`
- Preserve all existing functionality (definition, cultural note, attached media preview, examples list, quorum vote history, vote form, admin override form). Zero `uppercase` classes.

### 3. Fix Image Upload Proxy (`Caddyfile` & `app/frontend/vite.config.ts`)
- In `Caddyfile`, add a specific handler for `/api/v1/images/*` **before** `handle /api/*`:
  ```caddy
	handle /api/v1/images/* {
		reverse_proxy image-service:8002
	}
  ```
- In `app/frontend/vite.config.ts`, add a proxy entry for `"/api/v1/images"` **before** `"/api"`:
  ```ts
      "/api/v1/images": {
        target: "http://127.0.0.1:8002",
        changeOrigin: true,
      },
  ```

## Deliverables
- Updated files in scope.
- `.tickets/075-fix-breadcrumbs-proposal-modal-and-image-proxy/changelog.md` summarizing changes and verification results.
