# PROGRESS

Live tracker for Palabrario. Ground rules live in [CONTEXT.md](CONTEXT.md); visual tokens live in [DESIGN.md](DESIGN.md); detailed ticket specs and changelogs live in [`.tickets/`](../.tickets/).

## In Progress
*(None)*

## Draft Tickets
*(None)*

## Superseded Deferred Tickets
- [x] [`.tickets/039-build-studio-study-session/`](../.tickets/039-build-studio-study-session/task.md) (`superseded by 089–092`): Replaced basic self-graded flashcards with the polycentric solo deck game (`/studio/study`), Editorial Dossier reveal, and 4-band Round Dossier.
- [x] [`.tickets/040-build-studio-mastery-ledger/`](../.tickets/040-build-studio-mastery-ledger/task.md) (`superseded by 089–093`): Implemented `/studio/mastery` stage table, auditable XP ledger, and clickable repeatable milestone achievements (`AchievementDetailDialog`).

## Active Next Steps
- [ ] Commit Ticket `094` on `main` and push `main` (`081`–`094`) to `origin` so CI runs backend tests, 73 frontend unit tests, and all 19 full-stack E2E tests (with automatic embedded `goose` migrations).
- [ ] Run `Deploy to Azure VM` (`core-service` now auto-applies `002` & `003` via embedded `goose` on startup — zero manual SQL needed).
- [ ] Remove `BOOTSTRAP_ADMIN_PASSWORD` from GitHub `production` Secrets (if still present) and tag `v1.0.0` when ready to publish Windows `.exe` + Android `.apk` GitHub Releases.

## Completed Milestones (92 of 94 Tickets — 2 Superseded)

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
| **Polycentric Deck Game & Milestones** | `089`–`094` | Schema + idempotent `003_deck_game_and_milestones.sql` (`study_rounds`, `study_round_items`, repeatable milestone columns, 12 canonical achievements) & `sqlc` (`089`); server-authoritative polycentric round engine (adaptive modalities across `NEW`/`LEARNING`/`REVIEWING`/`MASTERED`, false-friend traps, practice-safe SM-2, accent-tolerant matching), milestone achievement evaluator (wired to Study & Arena), HTTP handlers, Wails BFF + bindings, Go `-race` tests (`090`); 3-way frontend adapters (`HTTP`, `Wails`, `Mock`) + pure `studyRound.machine.ts` + `73/73` `bun test` (`091`); `/studio/study` monochrome Swiss deck game UI, Editorial Dossier reveal, 4-band Round Dossier, reusable `AchievementDetailDialog`, Studio & Deck launch CTAs (`092`); `/studio/mastery` stage table, auditable XP ledger, clickable achievements grid & profile milestones, and `TestE2E_SoloDeckGameRoundAndMasteryLedger` (`19/19` E2E tests, `093`); embedded `pressly/goose/v3` automatic startup migrations in `core-service` (`sql/migrations/embed.go`, `core-service/internal/database/migrate.go`, `Dockerfile` context copy) (`094`). |
| **Mobile, CI/CD, QA & Cloud Deploy** | `053`–`056`, `059`–`088` | Full `HTTPAdapter` (`053`–`056`); Phase 1 minimal local foundation (`059`–`061`); Phase 2 Azure Terraform IaC, CI/CD, Android APK + iPhone PWA, clean empty prod DB split, minimal admin bootstrap, `smoke.sh` (`063`–`066`); Frontend QA fixes, simplified `config.ts`/`http.client.ts`, dev collection seed (`062`); isolated Go `chromedp` E2E suite & `WailsAdapter` unit tests (`067`); unified `@palabrario.org` demo accounts + full-stack Docker Compose `fullstack-e2e` CI job (`068`); portable Wails Windows `.exe` (`-X main.defaultServerURL`) + GitHub Releases for `.exe` & `.apk` (`069`); `smoke.sh` `"token"` fix & Linux Wails GTK4/WebKitGTK CI deps (`070`); featured-card E2E selectors for single-item live DB (`071`); native WebView `isWailsRuntime()` fix & Governance Dossier `/admin` redesign (`072`); role-gated editorial `Edit Word`, `Edit / Delete Sense`, inline `Examples`, and `+ Add Sense` on `/dictionary/word/:id` (`073`); Editorial Dossier redesign for `/editor` (`074`); clean parent-rooted breadcrumbs, ProposalReviewDialog polish, and `/api/v1/images/*` proxy fix in Caddy & Vite (`075`); bottom-up `DRAFT → PROPOSED → APPROVED / HIDDEN` editorial lifecycle rework across academic/service specs (`076`), PostgreSQL enum/triggers/live migration/`sqlc`/`core-service`/Wails BFF (`077`), and frontend adapters/Editor UI/rich image+concepts edit modals (`078`); tabbed `EditSenseDialog`, clean `View Published Entry →` in `ProposalReviewDialog`, and path-safe orphan image deletion across `image-service` + `core-service` (`079`); zero-dependency 16:9 `ImageCropDialog`, server-side 16:9 `800×450` normalization in `image-service`, and Arena `object-cover` grid fit (`080`); `concept_ids` hydration across backend/bindings/mock, in-place reload on `/dictionary/word/:id`, explicit Linked/Available concepts UI in `EditSenseDialog`, and `deploy.yml` Caddy recreate (`081`); zero-dependency frontend state machines (`useAsyncResource`, `arenaRoom.machine`, `editorialPolicy.machine`, `EditSenseDialog` `operation` union) + unit tests + Satoshi-only typography cleanup (`082`); split `EditSenseDialog.vue` (`1,182 → 434` LOC) into `SenseDetailsTab`, `SenseExamplesTab`, and `SenseMediaConceptsTab` (`083`); comprehensive client test suite: 3 domain unit suites (`66/66` `bun test` across 8 files, `084`) and 6 modular `chromedp` E2E suites (`18/18` tests covering all 19 live routes, `085`–`087`); eliminated all 47 SonarCloud duplicate HTML `id` warnings via `FormField` `fieldId` prop and split `LexiconProposalForm.vue` (`1,006 → 223` LOC) & `SettingsView.vue` (`1,002 → 53` LOC) into 7 focused components (`088`). |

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
