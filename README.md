# Palabrario

Palabrario is a Pan-Hispanic Spanish dialectal dictionary, personal study workspace, and real-time multiplayer trivia platform. It combines a community-curated lexicon with a tripartite approval quorum, personal decks and collections in Studio, and WebSocket-synchronized Arena matches, built for the Software Deployment course.

## Architecture and Stack

Palabrario is structured as a Go 1.24 monorepo backed by PostgreSQL 17 and a cross-platform Vue 3 client.

- **Backend services (Go 1.24, Chi v5, `sqlc`, `pgxpool/v5`):**
  - `core-service` (`:8000`): Identity, governance, dictionary search, tripartite curation, Studio CRUD, and Arena match preparation/consolidation.
  - `realtime-service` (`:8001`): In-memory WebSocket rooms (`ArenaHub`), round timers, grace-window reconnection, and host succession.
  - `image-service` (`:8002`): Multipart image uploads, EXIF stripping, NSFW filtering, and WebP output.
  - `pkg/`: Shared Go models (`pkg/models`), authentication/JWT helpers (`pkg/auth`), and common packages imported directly by services and the desktop BFF.
- **Database (PostgreSQL 17 Alpine):**
  - Primary instance on `:5432`, initialized from [`SCHEMA_FINAL.sql`](SCHEMA_FINAL.sql) with `unaccent`, `pg_trgm`, GIN full-text search, and relational triggers (`RN06` quorum, `RN07` anti-self-approval).
  - Ephemeral RAM test database (`postgres-test`) on `:5433` for isolated test runs.
- **Clients:**
  - **Desktop (`app/`):** Wails v3 + Go BFF wrapping a Vue 3, TypeScript, Vite, Bun, and UnoCSS monochrome frontend in `app/frontend/` via `WailsAdapter`.
  - **Mobile / Web LAN (`app/frontend/`):** Capacitor iOS (`@capacitor/ios`) and browser LAN mode using `HTTPAdapter`.
  - **Offline / Preview:** Stateful `MockAdapter` backed by `localStorage` and simulated Arena WebSockets.

## Core Modules

1. **Dictionary and Heteronyms:** Full-text and trigram search (`pg_trgm` + `unaccent`), CEFR levels (`A1`–`C2`), taboo warnings, and transdialectal heteronyms across Spanish-speaking regions.
2. **Tripartite Quorum and Governance:** Proposed lexical senses require 3 independent `APPROVE` votes before publication (`RN06`), with self-approval blocked by a database trigger (`RN07`). Includes editor promotion requests and admin-issued invitation tickets.
3. **Personal Studio:** Create, organize, and bookmark study decks and thematic collections (`/studio`, `/decks`, `/collections`). Note: `/studio/study` and `/studio/mastery` are currently deferred for a spaced-repetition redesign.
4. **Multiplayer Arena:** PIN-based trivia rooms over WebSockets with speed-weighted scoring (`RN10`), automatic host succession, and persisted match replay history.

## Quick Start

### Prerequisites

- Go 1.24+
- Docker and Docker Compose
- Bun 1.2+
- Wails v3 CLI (for desktop builds/dev)
- Task v3 (optional, wraps common workflows in [`Taskfile.yml`](Taskfile.yml))

### 1. Start the Backend

Using Vagrant + Task:

```bash
task vm:up
task up:all
```

Or locally with Docker Compose:

```bash
docker compose up -d --build
```

Verify service health:

```bash
curl http://localhost:8000/health
curl http://localhost:8001/health
curl http://localhost:8002/health
```

### 2. Run a Client

- **Desktop (Wails v3 hot reload on `:9245`):**
  ```bash
  task client:dev
  ```
- **Web LAN / Mobile Safari (proxies `/api`, `/uploads`, `/ws` to `127.0.0.1`):**
  ```bash
  bun run --cwd app/frontend dev:lan
  ```
- **Offline Mock Mode (no backend required):**
  Set `VITE_API_MODE=mock` (or run `bun run --cwd app/frontend dev` when outside Wails/Capacitor, which falls back to `mock` automatically).

## Testing and Verification

Run the backend test suite against the ephemeral `:5433` RAM database:

```bash
task test
```

Keep `:5433` running for fast iteration, then run Go tests directly:

```bash
task test:up
go test -race ./...
```

Run the desktop and frontend verification gates:

```bash
task client:check          # runs `wails3 task check` in app/ (bindings, vue-tsc, vite build, go build)
bun test                   # run inside app/frontend/ for HTTPAdapter unit tests
```

For post-deploy verification against a running stack (or `task smoke`), run `bash scripts/smoke.sh [BASE_URL]` (checks `/`, `/api/v1/regions`, and optional JWT auth via `SMOKE_EMAIL` / `SMOKE_PASSWORD`).

## Seed Accounts (Dev and Mock)

Local PostgreSQL seed accounts (from [`SCHEMA_FINAL.sql`](SCHEMA_FINAL.sql), password `password123`):

| Email | Username | Role | Region |
| :--- | :--- | :--- | :--- |
| `admin@palabrario.org` | `admin` | `ADMIN` | Mexico |
| `silas@palabrario.org` | `silas_editor` | `EDITOR` | Mexico |
| `gael@palabrario.org` | `gael_learner` | `LEARNER` | Mexico |

Offline `MockAdapter` mode uses `aprendiz@palabrario.app` (`LEARNER`) and `editora@palabrario.app` (`EDITOR`) with password `password123`.

## Documentation

| Document | Purpose |
| :--- | :--- |
| [`.routing/CONTEXT.md`](.routing/CONTEXT.md) | Project overview, ground rules, and repo conventions |
| [`.routing/DOMAIN.md`](.routing/DOMAIN.md) | Bounded contexts, business rules (`RN01`–`RN13`), and service specs |
| [`.routing/API.md`](.routing/API.md) | Frontend API contract (`IPalabrarioAPI`) and transport adapters |
| [`.routing/DESIGN.md`](.routing/DESIGN.md) | Monochrome design tokens, typography, and UnoCSS shortcuts |
| [`.routing/ROUTES.md`](.routing/ROUTES.md) | Canonical Vue route table, layouts, and navigation guards |
| [`.routing/INFRASTRUCTURE.md`](.routing/INFRASTRUCTURE.md) | Local Docker Compose, ports, `sqlc`, testing harness, and `Taskfile.yml` |
| [`.routing/DEPLOYMENT.md`](.routing/DEPLOYMENT.md) | Azure Terraform IaC, GitHub Actions CI/CD, secrets contract, and mobile releases |
| [`.routing/PROGRESS.md`](.routing/PROGRESS.md) | Active milestone status, deferred items, and open work |
| [`.routing/academic/1-PROJECT-SPECIFICATION.md`](.routing/academic/1-PROJECT-SPECIFICATION.md) | Course specification document (Spanish) |
| [`SCHEMA_FINAL.sql`](SCHEMA_FINAL.sql) | Canonical PostgreSQL 17 schema, triggers, and seed data |
