# Palabrario

Palabrario is a distributed Pan-Hispanic Spanish dialectal dictionary, personal study workspace, and real-time multiplayer trivia platform. It combines a community-curated lexicon with a tripartite approval quorum, personal decks and collections, adaptive spaced-repetition rounds with repeatable milestones, and WebSocket-synchronized Arena matches across desktop, web/PWA, Android, and iOS clients.

## Architecture and Stack

Palabrario is organized as a Go 1.26 monorepo (`go.work`) backed by PostgreSQL 17, fronted by a single-origin Caddy 2 reverse proxy, and paired with a cross-platform Vue 3 + TypeScript client.

```mermaid
flowchart TB
    subgraph Clients["Client Layer"]
        subgraph Desktop["Desktop Client (Wails v3)"]
            VueDesk["Vue 3 + UnoCSS<br/>WailsAdapter"]
            BFF["Go 1.26 BFF<br/>app/*.go + single-flight 401"]
            SessionFile["Local session.json (0600)"]
            VueDesk <-->|"Wails IPC"| BFF
            BFF <--> SessionFile
        end

        subgraph Rich["Web / PWA / Mobile (Capacitor)"]
            VueWeb["Vue 3 + UnoCSS<br/>HTTPAdapter + pure state machines"]
            WebStore["Capacitor Preferences / localStorage"]
            VueWeb <--> WebStore
        end
    end

    subgraph Edge["Single-Origin Gateway"]
        Caddy["Caddy 2 Alpine<br/>Automatic TLS + Static SPA + Reverse Proxy"]
    end

    subgraph Services["Distributed Go 1.26 Services"]
        subgraph Core["core-service :8000"]
            ChiCore["Chi v5 Router + Option-B Auth + RBAC"]
            SOAServices["7 SOA Modules<br/>Identity, Governance, Dictionary, Curation,<br/>Studio, Mastery/Rounds, ArenaCatalog"]
            Goose["Embedded goose v3 migrations"]
            SQLC["Typed sqlc queries + pgxpool"]
            ChiCore --> SOAServices --> SQLC
        end

        subgraph Realtime["realtime-service :8001"]
            ChiRT["Chi v5 Router + Gorilla WebSocket"]
            ArenaHub["In-Memory ArenaHub<br/>Mutexes, RN10 timers, 10s reconnect"]
            ChiRT --> ArenaHub
        end

        subgraph Image["image-service :8002"]
            ChiImg["Chi v5 Router + JWT"]
            ImgPipe["Magic bytes + NSFW filter + EXIF strip + WebP"]
            ChiImg --> ImgPipe
        end

        Pkg["Shared pkg/<br/>models, auth (JWT/S2S), response"]
    end

    subgraph Persistence["Data & Storage Layer"]
        PG[("PostgreSQL 17<br/>31 3NF tables, GIN FTS, pg_trgm, triggers")]
        Uploads[("image_uploads Volume<br/>Static WebP assets")]
    end

    BFF <-->|"HTTPS REST & WSS"| Caddy
    VueWeb <-->|"HTTPS REST & WSS"| Caddy

    Caddy -->|"/api/*"| ChiCore
    Caddy -->|"/ws/*"| ChiRT
    Caddy -->|"/api/v1/images/* & /uploads/*"| ChiImg

    ArenaHub <-->|"HTTP + S2S sub-key JWT"| ChiCore
    SOAServices -.->|"Orphan cleanup"| ChiImg

    SQLC <-->|"TCP pgxpool"| PG
    Goose -->|"Idempotent startup DDL"| PG
    ImgPipe <--> Uploads

    Core -.-> Pkg
    Realtime -.-> Pkg
    Image -.-> Pkg
    BFF -.-> Pkg
```

- **Edge Gateway (`Caddyfile`):**
  - `caddy` (`:8080` local, `:80/:443` Azure with automatic Let's Encrypt TLS): routes `/api/*` to `core-service`, `/ws/*` to `realtime-service`, `/api/v1/images/*` and `/uploads/*` to `image-service`, and serves the static Vue 3 SPA (`app/frontend/dist`) on `/*`.
- **Backend Services (Go 1.26, Chi v5, `sqlc`, `pgxpool/v5`):**
  - `core-service` (`:8000`): Modular SOA monolith covering identity, governance, dictionary search, tripartite curation, Studio CRUD, adaptive SM-2 study rounds, repeatable milestone achievements, and Arena match preparation/consolidation. Runs idempotent embedded `pressly/goose/v3` SQL migrations (`sql/migrations/`) automatically on startup.
  - `realtime-service` (`:8001`): In-memory WebSocket rooms (`ArenaHub`), server-monotonic speed scoring (`RN10`), 10-second reconnect grace window, host succession, and S2S JWT batch consolidation.
  - `image-service` (`:8002`): Authenticated multipart uploads, magic-byte validation, heuristic NSFW filter, EXIF stripping, 16:9/square WebP normalization, and safe orphan cleanup.
  - `pkg/`: Shared Go models (`pkg/models`), bcrypt/JWT/S2S auth (`pkg/auth`), and error envelopes (`pkg/response`) imported by backend services and the desktop BFF.
- **Database (PostgreSQL 17 Alpine):**
  - Primary instance on `:5432`, initialized from [`SCHEMA_FINAL.sql`](SCHEMA_FINAL.sql) (31 3NF tables, 16 enums, `unaccent`, `pg_trgm`, GIN FTS, `RN06`/`RN07` triggers, static regions and 12 canonical achievements).
  - Ephemeral RAM test database (`postgres-test`) on `:5433` for fast per-test database cloning.
- **Clients (21 canonical routes, zero IDE dependency):**
  - **Desktop (`app/`):** Native Wails v3 + Go BFF (`WailsAdapter`, RAM access JWT, `0600` `session.json`, single-flight `401` refresh) distributed as a portable Windows executable (`Palabrario-windows-amd64.exe`) with runtime `PALABRARIO_SERVER_URL` override.
  - **Web / PWA & Mobile (`app/frontend/`):** Vue 3, TypeScript, Vite, Bun, and UnoCSS monochrome frontend over `HTTPAdapter` — served as a Web SPA / iPhone standalone PWA behind Caddy, packaged for Android (`@capacitor/android` → `Palabrario.apk`), and archived for iOS (`@capacitor/ios` → unsigned `Palabrario.ipa`).
  - **Offline Preview:** Stateful `MockAdapter` backed by `localStorage` and simulated Arena WebSockets (`mock.arena-socket.ts`).

## Core Modules

1. **Dictionary and Heteronyms:** Full-text and trigram search (`pg_trgm` + `unaccent`), regional senses, CEFR levels (`A1`–`C2`), taboo warnings, and transdialectal semantic concepts.
2. **Tripartite Quorum and Governance:** Private editorial drafts (`DRAFT`) submitted to peer review (`PROPOSED`) require 3 independent `APPROVE` votes to auto-publish (`RN06`), with self-approval blocked by a database trigger (`RN07`). Includes editor accreditation requests, invitation tickets, and content moderation reports.
3. **Personal Studio, Adaptive Study Rounds, and Mastery:** Manage decks and collections (`/studio`, `/decks`, `/collections`), play adaptive polycentric study rounds with accent-tolerant grading and practice-safe SM-2 (`/studio/study`), and track mastery stages, an immutable XP ledger, and 12 repeatable milestone achievements (`/studio/mastery`).
4. **Multiplayer Arena:** PIN-based live WebSocket rooms (`/arena`, `/arena/room/:roomCode`), speed-weighted scoring (`RN10`), graceful visual fallback (`RN13`), automatic host succession, and persisted round-by-round replay history (`/arena/history`).

<details>
<summary><strong>Sequence Diagram: Tripartite Editorial Quorum (RN06 / RN07)</strong></summary>

```mermaid
sequenceDiagram
    actor Author as Author Editor
    actor Reviewers as Reviewing Editors (1, 2, 3)
    participant Core as core-service
    participant DB as PostgreSQL 17 + Triggers

    Author->>Core: POST /api/v1/words (initial draft)
    Core->>DB: Insert lemma and sense in DRAFT state
    DB-->>Author: 201 Created (visible only to author)

    Author->>Core: POST /api/v1/curation/senses/{id}/submit
    Core->>DB: Transition DRAFT -> PROPOSED
    DB-->>Author: 200 OK (frozen and visible in review queue)

    Note over Reviewers,DB: Three independent editors evaluate the proposal
    Reviewers->>Core: POST /api/v1/curation/senses/{id}/vote (APPROVE)
    Core->>DB: INSERT into sense_approvals
    DB->>DB: Trigger trg_prevent_self_approval enforces RN07
    DB->>DB: Trigger trg_auto_approve_sense counts unique APPROVE votes
    alt Fewer than 3 APPROVE votes
        DB-->>Core: Remains PROPOSED
        Core-->>Reviewers: 200 OK with updated vote tally
    else Reaches 3 independent APPROVE votes
        DB->>DB: Atomically promotes sense to APPROVED
        DB-->>Core: Sense published and indexed for FTS
        Core-->>Reviewers: 200 OK with APPROVED state
    end
```

</details>

<details>
<summary><strong>Sequence Diagram: Multiplayer Arena &amp; S2S Consolidation (RN10 / RN13)</strong></summary>

```mermaid
sequenceDiagram
    actor Host as Host Player
    actor Guest as Guest Player
    participant Core as core-service
    participant RT as realtime-service
    participant DB as PostgreSQL 17

    Host->>Core: POST /api/v1/arena/prepare (deck >= 8 senses)
    Core->>DB: Verify RN13 and persist WAITING match + match_rounds
    Core-->>Host: 201 Created with 6-char room PIN

    Host->>RT: WSS /ws/arena/{PIN} + Bearer JWT
    RT->>Core: GET /api/v1/arena/{PIN}/package (S2S sub-key JWT)
    Core->>DB: Read rounds, options, and correct answers
    Core-->>RT: Complete match package
    RT-->>Host: ROOM_STATE (Host role)

    Guest->>RT: WSS /ws/arena/{PIN} + Bearer JWT
    RT-->>Host: Updated ROOM_STATE (max 8 players)
    RT-->>Guest: Updated ROOM_STATE

    Host->>RT: START_MATCH
    RT-->>Host: COUNTDOWN & QUESTION (answer withheld)
    RT-->>Guest: COUNTDOWN & QUESTION (same monotonic clock)

    Host->>RT: SUBMIT_ANSWER (t1 ms)
    Guest->>RT: SUBMIT_ANSWER (t2 ms)
    RT->>RT: Compute 500..1000 speed-weighted score (RN10)
    RT-->>Host: ROUND_RESULT & leaderboard
    RT-->>Guest: ROUND_RESULT & leaderboard

    Note over RT,DB: After the final round concludes
    RT-->>Host: Final PODIUM (tie-broken by total_time_spent_ms)
    RT-->>Guest: Final PODIUM
    RT->>Core: POST /api/v1/arena/consolidate (S2S sub-key JWT)
    Core->>DB: ACID transaction: matches, match_participants, quiz_attempts, xp_transactions, user_mastery, achievements
    DB-->>Core: Commit OK
    Core-->>RT: 200 OK consolidated
```

</details>

## Development Quick Start

### Prerequisites

- Go 1.26+
- Docker and Docker Compose (or Vagrant + VirtualBox on Windows)
- Bun 1.2+
- Go developer CLIs (install via `go install` with `$GOPATH/bin` on your `PATH`):
  ```bash
  go install github.com/go-task/task/v3/cmd/task@latest        # Task v3 (runs Taskfile.yml)
  go install github.com/wailsapp/wails/v3/cmd/wails3@latest   # Wails v3 CLI (desktop dev/builds)
  go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest         # sqlc (only when editing sql/queries/*.sql)
  ```

### 1. Configure Environment and Dependencies

```bash
cp .env.example .env          # set a 32+ char JWT_SECRET
bun install --frozen-lockfile --ignore-scripts
```

### 2. Start the Backend Stack

Using local Docker Compose:

```bash
bun run --cwd app/frontend build
docker compose up -d --build
```

Or using Vagrant + Task (Debian 12 VM):

```bash
task vm:up
task vm:update                # builds frontend, rsyncs, rebuilds containers + Caddy, runs smoke check
```

Optional: load development fixtures (`sql/seed_dev.sql`):

```bash
task seed                     # Vagrant
# or locally:
docker compose exec -T -e PGCLIENTENCODING=UTF8 postgres psql -v ON_ERROR_STOP=1 -U postgres -d palabrario < sql/seed_dev.sql
```

Verify live gateway health (`http://localhost:8080`):

```bash
bash scripts/smoke.sh http://127.0.0.1:8080
```

### 3. Run a Client in Development

- **Desktop (`WailsAdapter`, Wails v3 hot reload on `:9245`):**
  ```bash
  task dev:wails
  ```
- **Web / LAN (`HTTPAdapter`, proxies `/api`, `/uploads`, `/ws` to backend):**
  ```bash
  task dev:http
  ```
- **Offline Mock Mode (`MockAdapter`, zero Docker/DB required):**
  ```bash
  task dev:mock
  ```

Point a prebuilt desktop `.exe` at any server without recompiling:

```powershell
$env:PALABRARIO_SERVER_URL = "http://127.0.0.1:8080"
.\Palabrario-windows-amd64.exe
```

## Testing and Verification

Palabrario runs **198 automated tests** across backend, BFF, frontend, and full-stack headless Chrome E2E:

```bash
# Backend Go tests against ephemeral RAM PostgreSQL (:5433)
task test                     # full cycle (starts :5433, runs go test -race, tears down)
task test:up                  # keep :5433 running for fast iteration
go test -race -count=1 ./pkg/... ./core-service/... ./realtime-service/... ./image-service/...

# Desktop BFF & Frontend gates
task client:check             # Wails bindings + vue-tsc + vite build + go build
task client:test              # 73 Bun unit tests across adapters, mocks, and state machines
cd app && go test -race -count=1 ./...

# Headless Chrome E2E suite (19 tests covering all 21 routes)
task test:e2e                 # against mock preview (:9245)
task test:e2e:live            # against live Docker Compose stack (:8080)
```

## Cloud Deployment and Releases

Production runs on an Azure Ubuntu 24.04 VM provisioned declaratively via Terraform ([`infra/terraform/`](infra/terraform/)) and deployed automatically by GitHub Actions:

```mermaid
flowchart LR
    Dev["Push or Pull Request to main"] --> CI["CI Workflow (ci.yml)"]

    subgraph CIGates["Automated Quality Gates (198 Tests)"]
        JobBE["backend<br/>Postgres 17 + go vet<br/>go test -race (83 tests)"]
        JobFE["frontend-and-bff<br/>bun test (73) + vue-tsc<br/>vite build + BFF go test -race (23)"]
        JobE2E["fullstack-e2e<br/>docker compose up + seed_dev.sql<br/>smoke.sh + 19 chromedp E2E tests"]
    end

    CI --> JobBE
    CI --> JobFE
    CI --> JobE2E

    Tag["v* Tag or Manual Dispatch"] --> Deploy["deploy.yml<br/>production environment"]
    Tag --> DeskRel["desktop-release.yml"]
    Tag --> MobRel["mobile-release.yml"]
    Tag --> IOSRel["ios-release.yml"]

    Deploy --> AzureOut["Azure VM /opt/palabrario<br/>rsync + .env 0600 + Docker Compose<br/>goose migrations + HTTPS smoke.sh"]
    DeskRel --> ExeOut["GitHub Release<br/>Palabrario-windows-amd64.exe"]
    MobRel --> ApkOut["GitHub Release<br/>Palabrario.apk"]
    IOSRel --> IpaOut["GitHub Release<br/>Palabrario.ipa (unsigned)"]
```

- **CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)):** Runs `backend` (Postgres 17 + `go vet` + Go `-race`), `frontend-and-bff` (73 Bun tests + `vue-tsc` + `vite build` + BFF Go `-race`), and `fullstack-e2e` (live Docker Compose + `smoke.sh` + 19 `chromedp` E2E tests) on every push/PR to `main`.
- **Production Deploy ([`.github/workflows/deploy.yml`](.github/workflows/deploy.yml)):** Builds `app/frontend/dist`, syncs `/opt/palabrario` over SSH, writes `0600` `.env` from GitHub `production` Secrets/Variables, rebuilds containers + Caddy, runs embedded `goose` migrations automatically, and verifies HTTPS health with `scripts/smoke.sh`.
- **Client Releases (`v*` tags or manual dispatch):**
  - [`.github/workflows/desktop-release.yml`](.github/workflows/desktop-release.yml) → `Palabrario-windows-amd64.exe`
  - [`.github/workflows/mobile-release.yml`](.github/workflows/mobile-release.yml) → `Palabrario.apk`
  - [`.github/workflows/ios-release.yml`](.github/workflows/ios-release.yml) → unsigned `Palabrario.ipa`

See [`.routing/DEPLOYMENT.md`](.routing/DEPLOYMENT.md) for the full Terraform provisioning runbook, secrets contract, and rotation procedures.

## Dev and Mock Seed Accounts

Both local development seeds ([`sql/seed_dev.sql`](sql/seed_dev.sql)) and offline `MockAdapter` (`task dev:mock`) use the same 3 accounts (password `password123`):

| Email | Username | Role | Region |
| :--- | :--- | :--- | :--- |
| `admin@palabrario.org` | `admin` | `ADMIN` | Mexico |
| `silas@palabrario.org` | `silas_editor` | `EDITOR` | Mexico |
| `gael@palabrario.org` | `gael_learner` | `LEARNER` | Mexico |

## Documentation

| Document | Purpose |
| :--- | :--- |
| [`.routing/CONTEXT.md`](.routing/CONTEXT.md) | Project overview, ground rules, and repo conventions |
| [`.routing/DOMAIN.md`](.routing/DOMAIN.md) | Bounded contexts, business rules (`RN01`–`RN13`), and service specs |
| [`.routing/API.md`](.routing/API.md) | Frontend API contract (`IPalabrarioAPI`) and transport adapters |
| [`.routing/DESIGN.md`](.routing/DESIGN.md) | Monochrome design tokens, typography, and UnoCSS shortcuts |
| [`.routing/ROUTES.md`](.routing/ROUTES.md) | Canonical Vue route table, layouts, and navigation guards |
| [`.routing/INFRASTRUCTURE.md`](.routing/INFRASTRUCTURE.md) | Local Docker Compose, ports, `sqlc`, testing harness, and `Taskfile.yml` |
| [`.routing/DEPLOYMENT.md`](.routing/DEPLOYMENT.md) | Azure Terraform IaC, GitHub Actions CI/CD, secrets contract, and releases |
| [`.routing/PROGRESS.md`](.routing/PROGRESS.md) | Completed milestones and open backlog |
| [`SCHEMA_FINAL.sql`](SCHEMA_FINAL.sql) | Canonical PostgreSQL 17 schema, triggers, and reference catalogs |
