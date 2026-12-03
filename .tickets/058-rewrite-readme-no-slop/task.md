# 058 — Rewrite README.md (Direct, Accurate, Zero AI Slop)

| Field | Value |
| :--- | :--- |
| **ID** | `058` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Technical Writer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `README.md` (full rewrite)
- `.tickets/058-rewrite-readme-no-slop/changelog.md` (create)

Must not touch:
- Any file outside `README.md` and `.tickets/058-rewrite-readme-no-slop/changelog.md`.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [README.md](../../README.md) (current version to replace)
- [.routing/CONTEXT.md](../../.routing/CONTEXT.md)
- [.routing/INFRASTRUCTURE.md](../../.routing/INFRASTRUCTURE.md)
- [.routing/ROUTES.md](../../.routing/ROUTES.md)
- [.routing/API.md](../../.routing/API.md)
- [Taskfile.yml](../../Taskfile.yml)

## Task

1. **Rewrite `README.md` in crisp, plain, developer-written English:**
   - **Zero AI slop:** No shields.io badge walls, no emojis in headings or bullets, no filler adjectives (*"rigorous ecosystem"*, *"inviolable"*, *"100% Complete & Verified"*, *"Single Source of Truth"*, *"Polymorphic Client"*), no giant ASCII banners.
   - Start with `# Palabrario` and a direct 2-sentence description of what the software is (Pan-Hispanic Spanish dialectal dictionary, personal Studio for decks & collections, real-time multiplayer Arena, and tripartite curation quorum, built for the Software Deployment course).
2. **Accurate Structure (~100–160 lines total):**
   - **Architecture & Stack:** Plain summary of the Go 1.24 monorepo (`core-service :8000`, `realtime-service :8001`, `image-service :8002`, `pkg/`, PostgreSQL 17 `:5432` + ephemeral RAM test DB `:5433`) and clients (Wails v3 desktop in `app/`, Vue 3 + Vite + Bun + UnoCSS monochrome frontend in `app/frontend/`, Capacitor iOS / Web LAN `HTTPAdapter`, and offline `MockAdapter`).
   - **Core Modules:** Concise list of the 4 functional areas (Dictionary & Heteronyms, Tripartite Quorum & Governance, Personal Studio, Multiplayer Arena) — noting `/studio/study` and `/studio/mastery` are deferred for a spaced-repetition redesign.
   - **Quick Start:** Prerequisites (Go 1.24+, Docker Compose, Bun 1.2+, Wails v3, optional Task v3), running backend (`task up:all` or `docker compose up -d --build`), running desktop client (`task client:dev`), running LAN mobile/browser mode (`bun run --cwd app/frontend dev:lan`), and offline mock mode (`VITE_API_MODE=mock`).
   - **Testing & Verification:** Exact commands (`task test`, `task test:up`, `go test -race ./...`, `task client:check` / `wails3 task check`, `bun test` in `app/frontend/`).
   - **Seed Accounts (Dev / Mock):** Clean table of local dev accounts (`admin@palabrario.org`, `silas@palabrario.org`, `gael@palabrario.org`, password `password123`) using full region names (`Mexico`, never raw codes like `MX`).
   - **Documentation:** Compact table linking ONLY to files that exist: `.routing/CONTEXT.md`, `.routing/DOMAIN.md`, `.routing/API.md`, `.routing/DESIGN.md`, `.routing/ROUTES.md`, `.routing/INFRASTRUCTURE.md`, `.routing/PROGRESS.md`, `.routing/academic/1-PROJECT-SPECIFICATION.md`, `SCHEMA_FINAL.sql`, and `app/frontend/README-IOS.md`.
3. **Verify zero dead links or stale references:**
   - Zero references to `local-app`, `packages/ui`, `.context/`, `AGENT_WORKFLOW.md`, or `shields.io`.

## Pitfalls & Non-Goals
- **No emojis anywhere in `README.md`** (zero flags, zero heading emojis).
- **No raw dialect codes (`MX`, `ES`, `CU`, `CL`, `AR`, `CO`)** — write full region names (`Mexico`, `Spain`, `Cuba`, etc.).
- **Do not invent commands, ports, or features** not present in `Taskfile.yml` or `.routing/`.
- **Keep it tight:** Target ~100–160 lines total.

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/058-rewrite-readme-no-slop/changelog.md` (max 25 lines):
- **Files Changed:** summary of `README.md` rewrite.
- **Verification:** exact commands + exit codes.
