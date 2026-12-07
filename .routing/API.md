# API & Adapter Architecture (`API.md`)

Frontend API layer in [`app/frontend/src/api/`](../app/frontend/src/api/). Read when adding/modifying contracts, adapters, mocks, or views calling `api.*`.

## 1. Architecture & Directory Map

Three interchangeable transports implement `IPalabrarioAPI` (composed of 8 domain clients: `auth`, `dictionary`, `studio`, `mastery`, `arena`, `curation`, `governance`, `media`):

```text
app/frontend/src/api/
├── index.ts                 # Exports singleton `api: IPalabrarioAPI` + contract types
├── config.ts                # APIMode, runtime detection (Wails / Capacitor), resolveAdapterKind()
├── contract/                # Canonical pure TypeScript interfaces (source of truth for signatures)
│   ├── index.ts             # IPalabrarioAPI
│   └── {auth,dictionary,studio,mastery,arena,curation,governance,media}.contract.ts
├── live/
│   ├── wails/               # Desktop Wails v3 IPC adapter (wails.adapter.ts + 8 *.wails.ts)
│   └── http/                # Capacitor iOS & Web LAN adapter (http.client.ts, http.adapter.ts, 8 *.http.ts)
│       └── __tests__/http.adapter.spec.ts   # Bun unit test suite (`bun test`)
└── mock/                    # Offline stateful Spanish adapter & WS simulator
    ├── mock.adapter.ts      # Stateful localStorage-backed IPalabrarioAPI
    ├── mock.arena-socket.ts # Simulated Arena WebSocket with bot players & RN10/RN11/RN13 logic
    └── fixtures/            # {words,decks,mastery,arena,governance,user}.fixture.ts
```

## 2. Runtime Selection (`config.ts`) & Dev Commands

`resolveAdapterKind()` runs once at startup (logs `[Palabrario] API adapter: <kind>` in `index.ts`):
1. `import.meta.env.VITE_API_MODE` if `"wails" | "http" | "mock"` (e.g., `task dev:mock` uses `vite --mode mock`; `deploy.yml` builds with `VITE_API_MODE=http`).
2. Default fallback: `isWailsRuntime()` $\to$ `"wails"`, else **`"http"`** (browser, LAN, iPhone PWA, Android APK, Caddy).

| Adapter | Local Command | Server URL Config |
| :--- | :--- | :--- |
| **`WailsAdapter`** | `task dev:wails` | `PALABRARIO_SERVER_URL` on Go BFF (default `127.0.0.1:8000/8001/8002`) |
| **`HTTPAdapter`** | `task dev:http` | `VITE_SERVER_URL` (empty `""` = same-origin `/api` behind Caddy or Vite proxy) |
| **`MockAdapter`** | `task dev:mock` | None (100% in-memory + `localStorage`, zero Docker/DB) |

## 3. Transport Implementations

| Adapter | Target | Token Custody & Transport |
| :--- | :--- | :--- |
| **`WailsAdapter`** (`live/wails/`) | Desktop (Wails v3) | Delegates to Go BFF (`app/app*.go`) via `@bindings/palabrario/app/app.js`. Access JWT stays in Go RAM; refresh token lives in `0600` `session.json`; single-flight `401` refresh + `"auth:expired"` Wails event. Arena WS bridges `"arena:ws_message"` / `"arena:ws_closed"`. |
| **`HTTPAdapter`** (`live/http/`) | Mobile / Web / PWA | Direct `fetch` + browser `WebSocket` via `http.client.ts`. Access JWT stays in JS RAM; refresh token uses `@capacitor/preferences` (native) or `localStorage` (web) under `palabrario_refresh_token`; single-flight `401` refresh + in-process `sessionExpired` listeners. Base URL resolution: specific `VITE_*_API_URL`/`VITE_REALTIME_WS_URL` $\to$ unified `VITE_SERVER_URL` $\to$ same-origin (Caddy / Vite proxy). |
| **`MockAdapter`** (`mock/`) | Offline dev / browser preview | Pure Spanish fixtures (zero `flag_emoji` or raw dialect codes), 50–150 ms simulated latency, `localStorage` session & domain persistence, and full `RN02`–`RN13` / SM-2 / Arena WS parity (`mock.arena-socket.ts`). Unified demo accounts (password `password123`): `gael@palabrario.org`, `silas@palabrario.org`, `admin@palabrario.org`. |

## 4. Go-to-TypeScript Sync Pillars & Agent Rules

1. **Zero DTO duplication:** Contract files in `contract/` import DTOs directly from `@bindings/palabrario/pkg/models/index.js` — never redefine backend structs manually.
2. **Compile-time drift guard:** `WailsAdapter` wraps generated Wails bindings (`@bindings/palabrario/app/app.js`). Any Go signature or model change fails `vue-tsc` inside `wails3 task check` (`bindings` $\to$ `vue-tsc --noEmit` $\to$ `vite build` $\to$ `go build`).
3. **UI isolation:** Vue views, components, stores, and composables must **never** import `@bindings/palabrario/app/app` directly; always import `{ api }` from `@/api`. (Type-only imports of enums/DTOs from `@bindings/palabrario/pkg/models/index.js` are allowed.)
4. **Native promises only:** Contracts return `Promise<T>`, never Wails `$CancellablePromise<T>`.
5. **Three-way parity:** When adding or changing a contract method in `contract/*.contract.ts`, update **`live/wails/`**, **`live/http/`**, and **`mock/`** together, then run `wails3 task check` (in `app/`) and `bun test` (in `app/frontend/`).

## 5. Domain Contracts & Cross-Adapter Invariants

Exact method signatures live in `app/frontend/src/api/contract/*.contract.ts`. Every adapter must uphold these behavioral invariants:

| Domain | Contract File | Critical Cross-Adapter Guarantees |
| :--- | :--- | :--- |
| **Auth** | `auth.contract.ts` (`IAuthAPI`) | Never expose `AuthResponse` or `hasActiveSession()`. `signIn`/`signUp` return `UserProfile` or throw. `getMe()` returns `null` when unauthenticated/evicted. `getPublicProfileByUsername()` maps `404`/inactive to `null` and throws on network/server failures. `onSessionExpired(cb)` returns an unsubscribe function; `useAuth()` subscribes once to clear state, set `sessionNotice`, and trigger router eviction. |
| **Dictionary** | `dictionary.contract.ts` (`IDictionaryAPI`) | Public reads (`getWordOfTheDay`, `searchWords`, `getWordById`, `listRegions`) plus `EDITOR`/`ADMIN` authoring (`create/update` words, senses, examples, semantic concepts, concept linking). `POST /api/v1/words` (`initial_sense.submit_for_review?: boolean`) and `POST /api/v1/words/{id}/senses` (`submit_for_review?: boolean`) default to `DRAFT` (private to author) unless `submit_for_review: true` (`PROPOSED`). `getWordById` / `getWordOfTheDay` map `404` to `null`. |
| **Studio** | `studio.contract.ts` (`IStudioAPI`) | Public catalog (`listCollections`, `listDecks`, `search*`, `get*`) + authenticated Studio CRUD & bookmarking. **`404` $\to$ `null`**, **`403` private resource (`RN04`) $\to$ throw** (so views render distinct 404 vs. 403 states). Enforces `RN03` (owner/`ADMIN` mutations), `RN05` (non-curators forced to `is_official=false`/`is_featured=false`), and hydrated top 1–3 full `region_names`. |
| **Mastery** | `mastery.contract.ts` (`IMasteryAPI`) | Authenticated SM-2 study queue (`getStudySession`, `submitReview`), polycentric solo deck game (`startStudyRound`, `submitStudyAnswer`, `completeStudyRound`), `getMasteryDashboard`, `listMasteryItems(stage?)`, and `listXPLedger`. Evaluates practice-safe SM-2, XP ledger, streaks, and repeatable milestone achievements across live and mock adapters (driven by pure `studyRound.machine.ts` on the client). |
| **Arena** | `arena.contract.ts` (`IArenaAPI`) | REST discovery/history (`listPublicWaitingMatches`, `prepareMatch`, `findMatchRoom`, `joinMatch`, `listMatchHistory`, `getMatchReplay`) + live WS room lifecycle (`connectRoom`, `startMatch`, `submitAnswer`, `leaveRoom`, `onRoomEvent`, `onRoomClosed`). Events: `ROOM_STATE`, `COUNTDOWN`, `QUESTION`, `ROUND_RESULT`, `PODIUM`, `ERROR`. `connectRoom` maps `404` and `403` cleanly while preserving `401` refresh/eviction. |
| **Curation** | `curation.contract.ts` (`ICurationAPI`) | `EDITOR`/`ADMIN` queue/proposals/voting (`listPendingQueue`, `listMyProposals`, `getProposalDetail`, `submitProposal`, `withdrawProposal`, `submitVote`), `ADMIN` override & report moderation (`adminOverrideState`, `listReports`, `resolveReport`), plus learner `createReport`. `POST /api/v1/curation/senses/{senseId}/submit` transitions `DRAFT → PROPOSED`; `POST /api/v1/curation/senses/{senseId}/withdraw` transitions `PROPOSED → DRAFT` (deleting prior `APPROVE` votes while keeping `REQUEST_CHANGES`/`REJECT` notes). `getProposalDetail` maps `404` to `null` while preserving `403`/`409` (`403` on private `DRAFT` viewed by non-author). Mock enforces `RN07` (no self-vote) and `RN06` (3 `APPROVE` votes on `PROPOSED` auto-promote). |
| **Governance** | `governance.contract.ts` (`IGovernanceAPI`) | Learner ticket redemption & editor applications (`RN02`: max 1 `PENDING` request), plus `ADMIN` request resolution, ticket issuance/revocation (`RN08`), and user directory/role updates (`LAST_ADMIN_PROTECTED`). |
| **Media** | `media.contract.ts` (`IMediaAPI`) | `uploadImage(category: "avatar" \| "credentials" \| "word" \| "sense", filename, bytes: number[])` $\to$ `ImageUploadResponse`. `WailsMediaAdapter` base64-encodes `number[]` for Go `[]byte`; `HTTPMediaAdapter` posts `multipart/form-data`; `MockMediaAPI` validates non-empty & $\le 5\text{ MB}$ and returns a `data:<mime>;base64,...` URL. |
