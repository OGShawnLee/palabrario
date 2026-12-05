# PROGRESS

Live tracker for Palabrario. Ground rules live in [CONTEXT.md](CONTEXT.md); visual tokens live in [DESIGN.md](DESIGN.md); detailed ticket specs and changelogs live in [`.tickets/`](../.tickets/).

## In Progress
*(None)*

## Draft Tickets
- [ ] [`.tickets/062-fix-frontend-live-testing-bugs/`](../.tickets/062-fix-frontend-live-testing-bugs/task.md) (`draft`): live QA bugfix batch — starts with `SearchModal.vue` `Promise.allSettled` partial-failure resilience & `role="alert"` banner; open for additional issues found during live Vagrant testing.

## Deferred Tickets (Spaced-Repetition Redesign)
- [ ] [`.tickets/039-build-studio-study-session/`](../.tickets/039-build-studio-study-session/task.md) (`deferred`): `/studio/study` runner — paused until SM-2 is replaced with a more engaging mechanic.
- [ ] [`.tickets/040-build-studio-mastery-ledger/`](../.tickets/040-build-studio-mastery-ledger/task.md) (`deferred`): `/studio/mastery` stage table, XP ledger, and achievements — paused alongside `039`.

## Active Next Steps
- [ ] Commit & push Phase 2 (`063`, `064`, `065`, `066`), then run `terraform init && terraform apply` in `infra/terraform/` and configure GitHub `production` Environment Secrets/Variables per [`.routing/AZURE-DEPLOY.md`](AZURE-DEPLOY.md).
- [ ] Collect any remaining live-testing bugs into draft Ticket `062` and dispatch once ready.
- [ ] Decide on the replacement spaced-repetition mechanic before resuming `039` / `040`.

## Completed Milestones (63 of 66 Tickets)

| Area | Tickets | Summary |
| :--- | :--- | :--- |
| **Docs, Specs & Cleanup** | `001`, `002`, `008`, `012`, `016`, `020`, `057`, `058` | Translated & audited modular `services/*_service.md` specs; moved `1-PROJECT-SPECIFICATION.md` to `.routing/academic/`; removed legacy `.context/`, `local-app/`, `packages/`, `learning/`, `proposals/`, `.claude/`, `AGENT_WORKFLOW.md`, `SERVER-GUIDE.md`, `tsconfig.base.json` (`057`); rewrote `README.md` without AI slop (`058`). |
| **App Shell & Navigation** | `003`–`007`, `013` | Scaffolded `app/` (Wails 3 + Vue 3 + Vite + Bun + UnoCSS + Satoshi), frameless `WindowBar`, `AppLayout`, responsive `TopBar` + mobile dialog + desktop popover, `AuthLayout`, and keyboard-navigable `SearchModal`. |
| **API Layer & Offline Parity** | `022`, `015` | Pluggable `src/api/` contract + `WailsAdapter` + stateful Spanish `MockAdapter` + runtime mode switch; wired `SearchModal` and views to `api.*`. |
| **Public Catalog & Profiles** | `009`–`011`, `014`, `021`, `023`–`026`, `043` | Backend FTS for decks/collections & dynamic top 1–3 `region_names`; built `/dictionary`, `/dictionary/word/:id`, `/collections`, `/collections/:id`, `/decks`, `/decks/:id`, and `/u/:username`. |
| **Full-Stack Auth Hardening** | `027`–`034` | Audit (`028`), DB `token_version` + `refresh_tokens` (`029`), `pkg/auth` + sibling CORS/WS/JWT hardening (`030`), `core-service` Option B auth (`031`), Wails BFF RAM JWT + `0600` `session.json` + single-flight refresh (`032`), frontend `useAuth` + guards (`033`). Reviewer gate `APPROVED` (`034`). |
| **Studio Workspace** | `035`–`038`, `041`, `042` | `IStudioAPI` / `IMasteryAPI` BFF & mock parity, `/studio` hub, `/studio/decks/:id`, `/studio/collections/:id`, public-to-Studio save & add-to-deck flows. Reviewer gate `APPROVED` (`042`). |
| **Multiplayer Arena** | `017`–`019`, `044`–`046` | Public waiting rooms & room-code lookup endpoints, `/arena` lobby, `/arena/history` + `MatchReplayDialog`, live WS bridge + stateful mock simulator, `/arena/room/:roomCode` (lobby, question stage, round results, podium). Reviewer & `ui-ux-audit` gate passed (`046`). |
| **Governance, Curation & Settings** | `047`–`052` | `IGovernanceAPI`, `ICurationAPI`, `IMediaAPI` contracts + BFF tests + mock parity; `meta.allowedRoles` guards; `/editor` 3-step proposal wizard & quorum queue; `/admin` console; `/settings` profile/password/ticket/upload-only credentials & content reporting; `RN12` host-check hardening & safe `<img>` previews (`052`). Reviewer gate `APPROVED` (`051`). |
| **Mobile, CI/CD & Cloud Deploy** | `053`–`056`, `059`–`061`, `063`–`066` | Full `HTTPAdapter` (`14/14` `bun test`) (`053`–`056`); Phase 1 minimal local foundation: unified Go 1.25 `Dockerfile`, single `.env`, `Caddyfile`, single `SERVER_URL`, Android CORS, self-hosted Satoshi, `scripts/smoke.sh`, `"http"` browser default + `?api=` toggle (`059`–`061`); Phase 2 online deployment: `ci.yml` + Azure `deploy.yml` (`063`), `@capacitor/android` `mobile-release.yml` (`Palabrario.apk`) + iPhone PWA (`064`), Terraform Azure VM + `cloud-init` IaC (`infra/terraform/`) + zero-SSH GitHub `production` Environment `.env` rendering (`065`), clean empty prod DB split (`SCHEMA_FINAL.sql` vs `sql/seed_dev.sql`), minimal empty-DB `BootstrapProductionAdmin`, `smoke.sh` `/api/v1/regions` fix & docs, `.dockerignore`, and `.gemini/` cleanup (`066`). |

## Open Gaps & Backlog

### Design & UX
- [ ] **Focus indicator (RNF-USA-01 / WCAG 2.4.7):** Define one monochrome, keyboard-visible focus style for all interactive elements.
- [ ] **Hover / active states:** Decide whether subtle monochrome hover/pressed feedback is desired (currently omitted).
- [ ] **Loading indicators (RNF-USA-02):** Standardize monochrome spinner/skeleton for >200 ms operations and visible Arena round countdown styling.
- [ ] **Medal tiers:** Decide permanent monochrome treatment for Bronze/Silver/Gold/Platinum/Diamond (currently temporary `badge-side` labels on `/u/:username`).
- [ ] **Component shortcuts:** Define reusable UnoCSS shortcuts for cards, tables, dividers, and feedback banners as needed.

### Terminology
- [ ] Approve proposed English/Spanish glossary entries from `001` & `002` before translating further:
  - `Canonical Lemma` (*Lema Canónico*), `Sense` (*Acepción / Sentido Dialectal*), `Anchor Dialect` (*Dialecto Ancla*), `Engaging Cultural Blurb` (*Reseña Cultural Amena*), `Transdialectal Heteronymy` (*Heteronimia Transdialectal*), `Prompt` (*Reactivo*), `Deck` (*Baraja*), `Ledger` (*Libro mayor*), `Invitation Ticket` (*Boleto de invitación*), `Internal Prompt` (*Reactivo interno*), `Batch Flush` (*Descarga por lotes*), `Session Vault` (*Bóveda de sesión*).
