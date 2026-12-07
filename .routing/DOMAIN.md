# Palabrario Domain Model — Service Dispatcher (`DOMAIN.md`)

> **Canonical Architectural Index:** Service-Oriented Modular Monolith (`core-service :8000`) + Go Satellite Services (`realtime-service :8001`, `image-service :8002`) on PostgreSQL 17 ([`SCHEMA_FINAL.sql`](../SCHEMA_FINAL.sql)).
> **How to read:** Use this file as the root dispatcher, then open only the specific [`services/*_service.md`](services/) file(s) a ticket touches.

---

## 1. Domain Overview

Spanish is polycentric: a single lexical form (*lemma*) shifts meaning, register, frequency, and cultural weight across regions (*e.g., "guagua" as bus in the Caribbean vs. infant in the Andes*). Palabrario connects five **Bounded Contexts**:

`Identity & Governance` $\longrightarrow$ `Lexicography & Curation` $\longrightarrow$ `Personal Studio` $\longrightarrow$ `Mastery & Gamification` $\longrightarrow$ `Multiplayer Arena`

---

## 2. Service Dispatcher

Each service file combines **Part A (domain entities, ER fragment, business rules)** and **Part B (DTOs, SOA interface, `sqlc` queries, HTTP/WS endpoints)**. Full route guards live in [ROUTES.md](ROUTES.md).

| Frontend Routes | Service File | Service | Key Responsibilities & Use Cases |
| :--- | :--- | :--- | :--- |
| `/auth/sign-in`, `/auth/sign-up`, `/u/:username`, `/settings` | [`services/identity_service.md`](services/identity_service.md) | `IdentityService` | Accounts, JWT/refresh auth, profiles, passwords, `RN01` Anchor Dialect (`CU01`) |
| `/admin`, `/settings` | [`services/governance_service.md`](services/governance_service.md) | `GovernanceService` | Roles, editor applications (`RN02`), invitation tickets, admin directory (`CU02–CU04`) |
| `/dictionary`, `/dictionary/word/:id`, `/editor` | [`services/dictionary_service.md`](services/dictionary_service.md) | `DictionaryService` | Lemmas, senses, FTS search, Word of the Day, heteronym concepts (`CU05, CU06`) |
| `/editor`, `/admin`, `/dictionary/word/:id` | [`services/curation_service.md`](services/curation_service.md) | `CurationService` | Quorum review (`RN06–RN08`), proposals, community reports (`CU07–CU09`) |
| `/collections*`, `/decks*`, `/studio*` | [`services/studio_service.md`](services/studio_service.md) | `StudioService` | Decks & collections catalog, Studio CRUD, privacy (`RN03–RN05`), `region_names` (`CU10, CU11`) |
| `/studio/study`, `/studio/mastery` | [`services/mastery_service.md`](services/mastery_service.md) | `MasteryService` | Polycentric solo deck game (`study_rounds`), practice-safe SM-2 (`RN09`), immutable XP ledger (`RN11`), repeatable milestone achievements (`CU12, CU13`) |
| `/arena`, `/arena/room/:roomCode`, `/arena/history` | [`services/arena_service.md`](services/arena_service.md) | `ArenaCatalogService` + `realtime-service` | Live WS hub, rounds, speed scoring (`RN10`, `RN13`), 3NF replay (`CU14–CU16`) |
| `/settings`, `/editor`, `/admin` *(media uploads)* | [`services/media_service.md`](services/media_service.md) | `image-service` | Magic bytes, EXIF stripping, WebP compression, NSFW filter (`RN12`) |

### 2.1. Business Rule Index (`RN01–RN13`)

| Rule | Topic | Primary Service File |
| :--- | :--- | :--- |
| `RN01` | Only the account holder may modify their credentials / profile | [`identity_service.md`](services/identity_service.md) |
| `RN02` | At most one `PENDING` Editor request per learner | [`governance_service.md`](services/governance_service.md) |
| `RN03` | Ownership of decks and collections (owner or `ADMIN`) | [`studio_service.md`](services/studio_service.md) |
| `RN04` | Resource privacy (`public` / `private`; `403` for non-owners) | [`studio_service.md`](services/studio_service.md) |
| `RN05` | Official / featured content restricted to `EDITOR` and `ADMIN` | [`studio_service.md`](services/studio_service.md) |
| `RN06` | Quorum of 3 independent `APPROVE` votes auto-approves a `PROPOSED` sense (withdrawing `PROPOSED → DRAFT` clears `APPROVE` votes) | [`curation_service.md`](services/curation_service.md) |
| `RN07` | No self-approval of own proposals | [`curation_service.md`](services/curation_service.md) |
| `RN08` | Admin-only privileges (tickets, overrides, moderation, user status) | [`curation_service.md`](services/curation_service.md) |
| `RN09` | SuperMemo SM-2 spaced repetition (also applied on Arena consolidation) | [`mastery_service.md`](services/mastery_service.md) |
| `RN10` | Server monotonic clock speed scoring (`500..1000`) & tie-breaker | [`arena_service.md`](services/arena_service.md) |
| `RN11` | Immutable XP ledger (study reviews + Arena rewards) | [`mastery_service.md`](services/mastery_service.md) |
| `RN12` | Image sanitization, EXIF stripping, WebP output, and NSFW filter | [`media_service.md`](services/media_service.md) |
| `RN13` | Minimum 4 unique visual distractors for `WORD_TO_IMAGE` Arena rounds | [`arena_service.md`](services/arena_service.md) |

### 2.2. Sense Review State Machine (`review_state`)

`senses.state` uses the `review_state` enum: `DRAFT | PROPOSED | APPROVED | HIDDEN`.

- **`DRAFT` (Strictly Private):** Visible and editable/deletable **only** by its author (`id_editor == actor`). Excluded from the peer review queue, quorum voting, public dictionary/FTS, and even other admins' views.
- **`PROPOSED` (Peer Review Queue):** Submitted by its author via `POST /api/v1/curation/senses/{senseId}/submit` (or `submit_for_review: true` on creation). Visible to all `EDITOR` and `ADMIN` users; frozen against non-admin edits while under review; receives peer votes (`APPROVE`, `REQUEST_CHANGES`, `REJECT`, respecting `RN07`); auto-promotes to `APPROVED` on 3 independent `APPROVE` votes (`RN06`).
- **Withdraw (`PROPOSED → DRAFT`):** Author (or `ADMIN`) may withdraw via `POST /api/v1/curation/senses/{senseId}/withdraw` to revise the sense. Withdrawing deletes prior `APPROVE` votes so reviewers always approve the final text, while keeping `REQUEST_CHANGES` / `REJECT` feedback notes as revision context.
- **`APPROVED` / `HIDDEN`:** Publicly published / hidden senses; editable or state-overridable only by `ADMIN` (`RN08`).

---

## 3. Global Contract-First Rules (Cross-Cutting)

> [!CAUTION]
> **Mandatory for all agents:**
> 1. **No invented JSON fields:** Only emit/consume fields explicitly declared in [`pkg/models/`](../pkg/models) and the `services/*_service.md` contracts.
> 2. **Strict `snake_case`:** All JSON payloads match the `json:"..."` tags in `pkg/models/`.
> 3. **Typed SQL (`sqlc`) only:** Never concatenate raw SQL in handlers. Define queries in `sql/queries/*.sql`, run `sqlc generate` into `core-service/internal/db/`, wrap in `internal/service/`, and expose via `internal/api/handlers/`.
> 4. **Single HTTP error envelope:** All `4xx`/`5xx` responses use [`response.ErrorWithCode`](../pkg/response/json.go) (or `response.Error` when `code` is omitted):
>    ```json
>    { "code": "MACHINE_READABLE_CODE", "error": "Human-readable English message" }
>    ```

---

## 4. Shared Architecture (Cross-Cutting)

The Go workspace ([`go.work`](../go.work): `.` + `./app`) shares [`pkg/models`](../pkg/models), [`pkg/auth`](../pkg/auth), and [`pkg/response`](../pkg/response) across backend services and the desktop client:

- **Desktop (Wails v3):** Vue 3 communicates via Wails IPC bindings (`wails3 task bindings`) with the Go BFF (`app/app*.go`), which holds the short-lived `15m` access JWT in RAM, persists the opaque refresh token in `0600` `session.json`, performs single-flight `401` refresh, and emits `"auth:expired"` on unrecoverable eviction.
- **Mobile / Web LAN (`HTTPAdapter`):** Capacitor iOS and Vite LAN dev (`app/frontend/src/api/live/http/`) call `:8000` / `:8001` / `:8002` directly (or via Vite proxy) with the same RAM access JWT + `@capacitor/preferences`/`localStorage` refresh custody and single-flight `401` refresh.
- **Backend services:**
  - `core-service` (`:8000`): Chi v5 + Option B auth middleware (`15m` JWT on all protected routes; live DB `is_active`/`token_version`/`role` check on writes, `/auth/*`, and `/governance/*`) $\to$ 7 SOA services (`internal/service/`) $\to$ `sqlc` + `pgxpool/v5` (`internal/db/`) $\to$ PostgreSQL 17 (`:5432`).
  - `realtime-service` (`:8001`): In-memory `ArenaHub` WebSockets (`/ws/arena/{roomCode}`), round timers (`RN10`), 10 s reconnection, host succession, and S2S JWT sub-key calls to `core-service` for match packaging and batch consolidation.
  - `image-service` (`:8002`): Multipart upload (`/api/v1/images/upload`), magic-bytes validation, heuristic NSFW filter, EXIF stripping, WebP output, static `/uploads/*`.

### 4.1. `core-service` Layer Layout

```text
core-service/
├── main.go                       # Entrypoint, fail-fast config, pgxpool, graceful shutdown
└── internal/
    ├── config/config.go          # Env validation (PORT, DB, JWT_SECRET, CORS_ALLOWED_ORIGINS)
    ├── db/                       # Autogenerated by sqlc (do not edit manually)
    ├── service/                  # errors.go + 7 SOA services (identity, governance, dictionary, curation, studio, mastery, arena_catalog)
    └── api/
        ├── router.go             # Chi v5 route tree & global middleware
        ├── middleware/           # RequireAuth, OptionalAuth, RequireRole, RequireInternalService
        └── handlers/             # health, auth, user, governance, dictionary, curation, studio, mastery, arena
```

### 4.2. Domain Error to HTTP Status Code Mapping (`core-service/internal/service/errors.go`)

| Domain Error | HTTP Status | Machine-Readable `code` Values | Trigger Conditions |
| :--- | :---: | :--- | :--- |
| `ErrInvalidInput` / `ErrValidation` | `400` | `INVALID_INPUT`, `INPUT_TOO_LONG` (`22001`), `VALIDATION_ERROR` (`23514`), `INVALID_REFERENCE` (`23503`), `INVALID_JSON` | Empty required fields, password outside `8..72` bytes, invalid dialect/format, malformed JSON, DB check/FK violation. |
| `ErrUnauthorized` | `401` | `UNAUTHORIZED`, `MISSING_TOKEN`, `INVALID_TOKEN_FORMAT`, `INVALID_TOKEN`, `TOKEN_EXPIRED`, `TOKEN_REVOKED`, `INVALID_CREDENTIALS` | Missing/expired/revoked JWT or refresh token, mismatched `token_version`, invalid credentials. |
| `ErrForbidden` | `403` | `FORBIDDEN`, `ACCOUNT_SUSPENDED` | Insufficient live DB role, suspended account, non-owner mutation (`RN01`, `RN03`), private resource (`RN04`), non-author access/edit of `DRAFT` sense, non-admin edit of `PROPOSED`/`APPROVED`/`HIDDEN` sense, self-approval (`RN07`), non-internal S2S call. |
| `ErrNotFound` | `404` | `NOT_FOUND` | Missing resource ID/room/username, suspended user queried via `/users/u/{username}`, or `HIDDEN`/`DRAFT`/`PROPOSED` sense on a public route. |
| `ErrConflict` | `409` | `CONFLICT`, `EMAIL_ALREADY_EXISTS`, `USERNAME_ALREADY_EXISTS`, `ALREADY_PRIVILEGED`, `REQUEST_ALREADY_RESOLVED`, `LAST_ADMIN_PROTECTED`, `TICKET_REVOKED`, `TICKET_EXPIRED`, `TICKET_EXHAUSTED`, `TICKET_ALREADY_REDEEMED` | Duplicate email/username, existing `PENDING` editor request (`RN02`), duplicate vote, sole active `ADMIN` protection, invalid ticket state (`CU04`), already consolidated match. |
| `ErrUnprocessable` | `422` | `UNPROCESSABLE_ENTITY` | Arena deck has `< 8` `APPROVED` senses or fewer approved senses than requested `total_rounds` (`CU14`). |
