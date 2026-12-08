# CONTEXT

Central routing index for all Palabrario agents. Read this first.

## Routing Map
- [PROGRESS.md](PROGRESS.md): active work, draft/deferred tickets, completed milestone index, and open gaps.
- [DESIGN.md](DESIGN.md): monochrome visual tokens, typography, and UnoCSS shortcut specs. Read when touching UI.
- [ROUTES.md](ROUTES.md): canonical route inventory, layouts, and navigation/role guards. Read when touching routes.
- [API.md](API.md): frontend API adapters (`WailsAdapter`, `HTTPAdapter`, `MockAdapter`), sync rules, and contract invariants. Read when touching `app/frontend/src/api/` or views calling `api.*`.
- [DOMAIN.md](DOMAIN.md): bounded-context dispatcher, `RN01–RN13` index, contract-first rules, and error-to-HTTP mapping. Open only the specific [`services/*_service.md`](services/) file(s) a ticket needs.
- [INFRASTRUCTURE.md](INFRASTRUCTURE.md): local Docker/Vagrant setup, ports, `sqlc`, testing pyramid (`:5433` RAM DB, `bun test`, `wails3 task check`), and `Taskfile.yml` commands.
- [DEPLOYMENT.md](DEPLOYMENT.md): cloud topology, Terraform Azure IaC (`infra/terraform/`), GitHub Actions CI/CD, secrets contract, human runbook, and Windows `.exe` / Android `.apk` / iOS `.ipa` / Web PWA releases. Read when touching `infra/`, `.github/workflows/`, `Dockerfile`, `Caddyfile`, `scripts/smoke.sh`, or env contracts.

## Project & Stack
- **Palabrario:** Pan-Hispanic Spanish vocabulary platform featuring a dialectal dictionary, personal Studio (decks & collections), real-time multiplayer Arena, editorial curation quorum, and institutional governance.
- **Branch:** `main` (all 21 canonical routes built, including the polycentric solo deck game, mastery ledger & repeatable milestones, and embedded `pressly/goose/v3` startup migrations).
- **Backend (Go 1.26 monorepo):** Chi v5, `sqlc`, `pgxpool/v5`, PostgreSQL 17. Services: [`core-service/`](../core-service) (`:8000`), [`realtime-service/`](../realtime-service) (`:8001`), [`image-service/`](../image-service) (`:8002`), shared [`pkg/`](../pkg), fronted by a single-origin [`Caddyfile`](../Caddyfile) gateway (`:8080` local / `:443` Azure).
- **Clients (4 platforms):**
  - **Desktop:** Wails v3 + Go BFF (`app/`, single `PALABRARIO_SERVER_URL` support) wrapping a Vue 3 + Vite + Bun + UnoCSS (`presetWind3`, self-hosted Satoshi WOFF2, `lucide-vue-next`) frontend in `app/frontend/`.
  - **Web / PWA & Mobile:** `HTTPAdapter` (`src/api/live/http/`, single `VITE_SERVER_URL` + runtime override) targeting Web SPA / PWA (served by Caddy), Android Capacitor (`.apk`), and iOS Capacitor (unsigned `.ipa` via `.github/workflows/ios-release.yml` + Safari PWA). Wails and Capacitor remain mutually decoupled.
- **Off-scope / Deferred:** Astro marketing site.

## Ground Rules
- **No flags or dialect codes:** Never render `flag_emoji` or raw codes (`CU`, `CL`, `MX`) anywhere in UI or mock data. Always render full region names (`Cuba`, `Chile`, `Mexico`) from `app/frontend/src/data/regions.ts`.
- **Mobile-first & canonical routes:** Style for mobile first (`sm:`, `md:`, `lg:` upward). Every route in `app/frontend/src/router/index.ts` has one canonical path (no `alias`).
- **Language:** All UI chrome and commits are in English; mock/seeded linguistic content (lemmas, definitions, examples, cultural notes) is authentic Spanish. The academic spec ([`1-PROJECT-SPECIFICATION.md`](academic/1-PROJECT-SPECIFICATION.md)) stays in Spanish.
- **Backend boundary:** Do not modify Go backend packages (`core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `SCHEMA_FINAL.sql`) unless the ticket explicitly authorizes a backend or full-stack change.
- **No unauthorized git mutations:** No role (Router, Investigator, Implementer, Translator, Reviewer) may commit, push, or merge without explicit user authorization. When authorized, use English Conventional Commits with a detailed body; doc-translation commits contain docs only. Keep local academic deliverables (`DOCUMENTACION-FINAL.md`, `DIAGRAMAS-FINAL.md`, `GUIDE.md`, `PRESENTATION-OUTLINE.md`, `AUDIT.md`, `DOC.md`, `Rúbricas-EvalFinalProyecto.xlsx`, `MOCK-ENTRY.md`, `sql/seed_demo.sql`, and draft `.tickets/100-android-runtime-server-url/`) untracked.
- **Verification baseline:** Frontend/desktop changes must pass `wails3 task check` (in `app/`) and `bun test` (in `app/frontend/` when touching `HTTPAdapter` or tested modules). Go changes must pass `go test -race ./...` in affected packages.

## Agent Roles
- **Router:** Tracks project state, maintains `.routing/`, decomposes work into `.tickets/`, dispatches subagents, and runs final `spec.md` checks. Never writes app code or commits unasked. Skills: [`router/SKILL.md`](../.agents/skills/router/SKILL.md), [`ticket/SKILL.md`](../.agents/skills/ticket/SKILL.md), [`deepen-task/SKILL.md`](../.agents/skills/deepen-task/SKILL.md).
- **Investigator (`research`):** Read-only cross-layer auditor (`gemini-4-hydrogen`, high thinking). Produces `report.md` before complex/cross-layer tickets.
- **Implementer (`implementation`):** Default worker (`gemini-4-hydrogen`, medium thinking). Executes one ticket strictly within its declared `Scope` and logs changes/proposals in `changelog.md`.
- **Translator (`implementation`, docs-only):** `gemini-3.8-flash` (high thinking) via Antigravity for documentation translation only.
- **Reviewer (`review`):** Read-only diff, spec, and security auditor (`gemini-4-hydrogen`, high thinking, or Claude Sonnet 5.5) before Router acceptance.
- **Hard worker constraints:** Stay strictly within ticket `Scope`. Never edit [`uno.config.ts`](../app/frontend/uno.config.ts) directly — log proposed shortcuts/tokens in `changelog.md` for Router/user approval. The Router accepts work only after independently running every check in `spec.md`.
