# 046 — Verify & Audit End-to-End Arena Flows, WebSocket Lifecycle & UI/UX

| Field | Value |
| :--- | :--- |
| **ID** | 046 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: high` (`gemini-4-hydrogen`) |
| **Role** | Reviewer (`review`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Final read-only verification and security/UI gate for the Arena suite (`019`, `044`–`045`). Audits contract parity, Go `-race` tests across `core-service`, `realtime-service`, and `app`, WebSocket auth/reconnection/host-succession invariants (`RNF-CON-02`, `RN10`, `RN11`, `RN13`), auth guards (`requiresAuth`, `auth:expired`), `AppBreadcrumb` trails, and `DESIGN.md` / regional naming ground rules.

## Scope

May create or edit:
- `.tickets/046-verify-and-review-arena-flows/review.md` (create)

Must not touch:
- Any Go, TypeScript, Vue, SQL, or `.routing/` source file (this is a read-only Reviewer gate).
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/arena_service.md](../../.routing/services/arena_service.md).
- [.agents/skills/ui-ux-audit/SKILL.md](../../.agents/skills/ui-ux-audit/SKILL.md).
- Changelogs from `.tickets/019-*`, `044-*`, and `045-*`.

## Task

1. **Contract, BFF & Mock Parity Audit (`019`, `044`):**
   - Verify `IArenaAPI` parity across `WailsArenaAdapter` (`app/app_arena.go`) and `MockArenaAPI` (`mock.arena-socket.ts`, `mock.adapter.ts`), with zero `$CancellablePromise` leaks and zero `@bindings/palabrario/app/app` imports in views/components/composables.
   - Verify `app/app_arena_test.go` (`go test -race -v ./...`), `realtime-service` (`go test -race -v ./...`), and `core-service` (`go test -race -count=1 ./internal/service/...` on `:5433`) all pass.

2. **Auth, WS Lifecycle & Business Rules Audit (`RN10`, `RN11`, `RN13`, `RNF-CON-02`):**
   - Trace `Anonymous` → `/arena` (can browse public open matches), clicking `Create Room` / `Join` / `Join with PIN` / `/arena/history` / `/arena/room/:roomCode` redirects cleanly to `/auth/sign-in?redirect=...`.
   - Trace mid-session `auth:expired` eviction while on `/arena/history` or `/arena/room/:roomCode` (ensuring listeners/sockets clean up on unmount).
   - Verify `Host` (`START_MATCH`) gating, `WORD_TO_IMAGE` (`RN13`) rendering, `SubmitArenaAnswer` single-lock guard, `ROUND_RESULT` reveal + leaderboard tie-break display, `PODIUM` -> `MatchReplayDialog` handoff, and `10s` disconnect banner (`RNF-CON-02`).

3. **UI/UX & Ground-Rule Audit (`DESIGN.md` & `ui-ux-audit`):**
   - Grep `app/frontend/src/views/` and `app/frontend/src/components/` for `flag_emoji`, `dialect_code`, `region_code`, `country_code`, or rendered dialect abbreviations (`MX`, `CU`, `CL`, etc.). Ensure participant dialect badges map via `regions.ts` to full names.
   - Verify responsive layout (`390px` & `1280px`), `rounded-none`, Satoshi, `tabular-nums`, keyboard `1–4` answer shortcuts, and `wails3 task check` exit code `0`.

4. **Write Verdict (`review.md`):**
   - Record `APPROVED` or `CHANGES_REQUESTED` with file:line references and exact command outputs in `.tickets/046-verify-and-review-arena-flows/review.md`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `046` for final Arena verification & review gate.
- Completed read-only Reviewer & `ui-ux-audit` gate (`review.md`): `app` `-race` (`19/19`), `realtime-service` `-race`, `wails3 task check` (`0`), `TestFormatFallbackWordToDefinition`, and all RBAC/WS/UI audits passed with zero code defects; user waived the `:5433` DB timeout and approved closing `046`.
