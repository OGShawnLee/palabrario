# PROGRESS

Live tracker for Palabrario. Ground rules live in [CONTEXT.md](CONTEXT.md); visual tokens live in [DESIGN.md](DESIGN.md); detailed ticket specs and changelogs live in [`.tickets/`](../.tickets/).

## In Progress
*(None)*

## Draft Tickets
- [ ] [`.tickets/052-polish-governance-media-and-credentials/`](../.tickets/052-polish-governance-media-and-credentials/task.md) (`draft`): align `credentials_url` validation (`RN12`), support `data:image/` credential previews in `AdminEditorRequestsTab.vue`, and check `0` / `> 5 MB` file size before `file.arrayBuffer()` in `LexiconProposalForm.vue` (follow-ups from `051`).

## Deferred Tickets (Spaced-Repetition Redesign)
- [ ] [`.tickets/039-build-studio-study-session/`](../.tickets/039-build-studio-study-session/task.md) (`deferred`): `/studio/study` runner — paused until SM-2 is replaced with a more engaging mechanic.
- [ ] [`.tickets/040-build-studio-mastery-ledger/`](../.tickets/040-build-studio-mastery-ledger/task.md) (`deferred`): `/studio/mastery` stage table, XP ledger, and achievements — paused alongside `039`.

## Active Next Steps
- [ ] Execute or refine draft Ticket `052` (governance media & credentials polish).
- [ ] Decide on the replacement spaced-repetition mechanic before resuming `039` / `040`.
- [ ] Optionally sync/rebuild `core-service` on Vagrant (`task rebuild:core`) when testing live desktop/LAN flows against the VM.

## Completed Milestones (53 of 56 Tickets)

| Area | Tickets | Summary |
| :--- | :--- | :--- |
| **Docs & Specs** | `001`, `002`, `008`, `012`, `016`, `020` | Translated `DOMAIN`, `INFRASTRUCTURE`, `INTERFACES`, `README`; created `ROUTES.md`; modularized 8 `services/*_service.md` specs and audited them against Go source. |
| **App Shell & Navigation** | `003`–`007`, `013` | Scaffolded `app/` (Wails 3 + Vue 3 + Vite + Bun + UnoCSS + Satoshi), frameless `WindowBar`, `AppLayout`, responsive `TopBar` + mobile dialog + desktop popover, `AuthLayout`, and keyboard-navigable `SearchModal`. |
| **API Layer & Offline Parity** | `022`, `015` | Pluggable `src/api/` contract + `WailsAdapter` + stateful Spanish `MockAdapter` + runtime mode switch; wired `SearchModal` and views to `api.*`. |
| **Public Catalog & Profiles** | `009`–`011`, `014`, `021`, `023`–`026`, `043` | Backend FTS for decks/collections & dynamic top 1–3 `region_names`; built `/dictionary`, `/dictionary/word/:id`, `/collections`, `/collections/:id`, `/decks`, `/decks/:id`, and `/u/:username`. |
| **Full-Stack Auth Hardening** | `027`–`034` | Audit (`028`), DB `token_version` + `refresh_tokens` (`029`), `pkg/auth` + sibling CORS/WS/JWT hardening (`030`), `core-service` Option B auth (`031`), Wails BFF RAM JWT + `0600` `session.json` + single-flight refresh (`032`), frontend `useAuth` + guards (`033`). Reviewer gate `APPROVED` (`034`). |
| **Studio Workspace** | `035`–`038`, `041`, `042` | `IStudioAPI` / `IMasteryAPI` BFF & mock parity, `/studio` hub, `/studio/decks/:id`, `/studio/collections/:id`, public-to-Studio save & add-to-deck flows. Reviewer gate `APPROVED` (`042`). |
| **Multiplayer Arena** | `017`–`019`, `044`–`046` | Public waiting rooms & room-code lookup endpoints, `/arena` lobby, `/arena/history` + `MatchReplayDialog`, live WS bridge + stateful mock simulator, `/arena/room/:roomCode` (lobby, question stage, round results, podium). Reviewer & `ui-ux-audit` gate passed (`046`). |
| **Governance, Curation & Settings** | `047`–`051` | `IGovernanceAPI`, `ICurationAPI`, `IMediaAPI` contracts + BFF tests + mock parity; `meta.allowedRoles` guards; `/editor` 3-step proposal wizard & quorum queue; `/admin` console; `/settings` profile/password/ticket/editor-request flows + content reporting. Reviewer gate `APPROVED` (`051`). |
| **Mobile / Capacitor & HTTP** | `053`–`056` | Full `HTTPAdapter` (auth + 7 domain modules + browser WS + 9/9 `bun test`), Vite LAN proxy (`dev:lan`, `.env.lan`), runtime `WindowBar` guard + iOS safe-area insets, `@capacitor/ios`, and unsigned `.ipa` GitHub Actions workflow. |

## Open Gaps & Backlog

### Design & UX
- [ ] **Focus indicator (RNF-USA-01 / WCAG 2.4.7):** Define one monochrome, keyboard-visible focus style for all interactive elements.
- [ ] **Hover / active states:** Decide whether subtle monochrome hover/pressed feedback is desired (currently omitted).
- [ ] **Loading indicators (RNF-USA-02):** Standardize monochrome spinner/skeleton for >200 ms operations and visible Arena round countdown styling.
- [ ] **Medal tiers:** Decide permanent monochrome treatment for Bronze/Silver/Gold/Platinum/Diamond (currently temporary `badge-side` labels on `/u/:username`).
- [ ] **Component shortcuts:** Define reusable UnoCSS shortcuts for cards, tables, dividers, and feedback banners as needed.
- [ ] **Font hosting:** Decide whether to self-host Satoshi instead of loading via Fontshare CDN at runtime.

### Localization & Terminology
- [ ] Translate remaining Spanish docs (`AGENT_WORKFLOW.md`, `proposals/`) using `gemini-3.8-flash` (verify translated length stays within 100 lines of original).
- [ ] Translate Spanish `summary:` strings in `app/Taskfile.yml`.
- [ ] Approve proposed English/Spanish glossary entries from `001` & `002` before translating further:
  - `Canonical Lemma` (*Lema Canónico*), `Sense` (*Acepción / Sentido Dialectal*), `Anchor Dialect` (*Dialecto Ancla*), `Engaging Cultural Blurb` (*Reseña Cultural Amena*), `Transdialectal Heteronymy` (*Heteronimia Transdialectal*), `Prompt` (*Reactivo*), `Deck` (*Baraja*), `Ledger` (*Libro mayor*), `Invitation Ticket` (*Boleto de invitación*), `Internal Prompt` (*Reactivo interno*), `Batch Flush` (*Descarga por lotes*), `Session Vault` (*Bóveda de sesión*).

### Build & Scaffold Follow-Ups
- [ ] Replace template metadata (company, product ID, description, copyright) in `app/build/config.yml`.
- [ ] Delete legacy `packages/ui/` once the deferred Astro website scope is revisited.
