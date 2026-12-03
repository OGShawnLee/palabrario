# 054 — Complete `HTTPAdapter` Domain Modules & Arena WebSocket

| Field | Value |
| :--- | :--- |
| **ID** | 054 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 2 of 4 for the Capacitor, LAN & iOS suite (`053`–`056`; depends on `053`). Replaces the stub sub-adapters in `HTTPAdapter` with full HTTP/WebSocket implementations for `dictionary`, `studio`, `mastery`, `curation`, `governance`, `media`, and `arena` matching `WailsAdapter` semantics.

## Scope

May create or edit:
- `app/frontend/src/api/live/http/dictionary.http.ts` (create: `HTTPDictionaryAdapter`)
- `app/frontend/src/api/live/http/studio.http.ts` (create: `HTTPStudioAdapter`)
- `app/frontend/src/api/live/http/mastery.http.ts` (create: `HTTPMasteryAdapter`)
- `app/frontend/src/api/live/http/curation.http.ts` (create: `HTTPCurationAdapter`)
- `app/frontend/src/api/live/http/governance.http.ts` (create: `HTTPGovernanceAdapter`)
- `app/frontend/src/api/live/http/media.http.ts` (create: `HTTPMediaAdapter` uploading `FormData` to `image-service` `POST /api/v1/images/upload`)
- `app/frontend/src/api/live/http/arena.http.ts` (create: `HTTPArenaAdapter` + browser `WebSocket` connection to `realtime-service` `/ws/arena/{roomCode}?token=...`)
- `app/frontend/src/api/live/http/http.adapter.ts` (wire all 8 domain adapters on `HTTPAdapter`)
- `.tickets/054-complete-http-adapter-domain-modules/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`
- `app/frontend/src/views/`, `app/frontend/src/components/`
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.tickets/053-build-http-adapter-core-and-auth/changelog.md](../053-build-http-adapter-core-and-auth/changelog.md) (`http.client.ts`, `auth.http.ts`)
- [core-service/internal/api/router.go](../../core-service/internal/api/router.go)
- [realtime-service/internal/api/router.go](../../realtime-service/internal/api/router.go) & [app/app_arena.go](../../app/app_arena.go)
- [image-service/internal/api/router.go](../../image-service/internal/api/router.go) & [app/app_media.go](../../app/app_media.go)
- All `app/frontend/src/api/live/wails/*.wails.ts` adapters (reference for `404 -> null` mapping, `nil` slice normalization, and method signatures)

## Task

1. **Implement `HTTPDictionaryAdapter`, `HTTPStudioAdapter`, `HTTPMasteryAdapter`, `HTTPCurationAdapter`, and `HTTPGovernanceAdapter`:**
   - Mirror `router.go` endpoints, query parameters, `nil -> []` normalization, and `404 -> null` mappings (`getWordById`, `getDeck`, `getCollection`, `getMatchReplay`, `getProposalDetail`, etc.), while rethrowing `403`/`409` `APIError`s.
   - Normalize `redeemInvitationTicket` / `updateProfile` token rotation if returned by `core-service` handlers (check handler JSON responses in `core-service/internal/api/handlers/`).
2. **Implement `HTTPMediaAdapter` (`media.http.ts`):**
   - Convert `bytes: number[]` into a `Blob`/`File` inside `FormData` (`category`, `file`) and `POST` to `buildImageUrl("/api/v1/images/upload")` with `Authorization: Bearer <accessToken>` and `401` single-flight refresh retry.
3. **Implement `HTTPArenaAdapter` (`arena.http.ts`):**
   - Implement REST calls (`listPublicMatches`, `findMatchRoom`, `prepareMatch`, `listMatchHistory`, `getMatchReplay`).
   - Implement `connectRoom`, `startMatch`, `submitAnswer`, `disconnectRoom`, and subscription callbacks (`onStateChange`, `onError`) using native browser `WebSocket` (`buildRealtimeWsUrl(\`/ws/arena/${encodeURIComponent(roomCode)}?token=${encodeURIComponent(accessToken)}\`)`), handling `START_MATCH` / `SUBMIT_ANSWER` JSON frames, connection state transitions (`"connecting" | "connected" | "reconnecting" | "disconnected"`), and `close()` cleanup on `disconnectRoom`.
4. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `054` for `HTTPAdapter` domain modules and Arena WebSocket client.
