# 019 — Build the Arena Match History & 3NF Replay Route (`/arena/history`)

| Field | Value |
| :--- | :--- |
| **ID** | 019 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 1 of 4 for the Arena suite (`019`, `044`–`046`). Builds the authenticated match history route (`/arena/history`) and the 3NF round-by-round replay inspection dialog (`MatchReplayDialog.vue`), satisfying Use Case `CU16` and enabling players to review past matches, podium finishes (`RN10`, `RN11`), and granular per-round telemetry.

## Scope

May create or edit:
- `app/frontend/src/api/contract/arena.contract.ts` (add `listMatchHistory`, `getMatchReplay`)
- `app/frontend/src/api/live/wails/arena.wails.ts` (delegate `listMatchHistory`, `getMatchReplay` to Wails BFF)
- `app/frontend/src/api/mock/fixtures/arena.fixture.ts` (add realistic Spanish `MatchSummary[]` and `MatchReplayDetail[]` fixtures)
- `app/frontend/src/api/mock/mock.adapter.ts` (implement `listMatchHistory`, `getMatchReplay` with `requireActiveSession`)
- `app/frontend/src/router/index.ts` (bind `/arena/history` to `ArenaHistoryView.vue`)
- `app/frontend/src/views/ArenaHistoryView.vue` (create)
- `app/frontend/src/components/arena/MatchReplayDialog.vue` (create)
- `.tickets/019-build-arena-history-route/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `SCHEMA_FINAL.sql`, `sql/`
- `app/frontend/uno.config.ts`
- Any file outside the declared scope
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/arena_service.md](../../.routing/services/arena_service.md) (`MatchSummary`, `MatchReplayDetail`, `MatchRoundReplay`, `ParticipantRoundAnswer`, `ArenaParticipant`, `RN10`, `RN11`).
- [app/app_arena.go](../../app/app_arena.go) (`ListMatchHistory`, `GetMatchReplay`).
- [app/frontend/src/data/regions.ts](../../app/frontend/src/data/regions.ts) (map `dialect_code` → full region name; never render `flag_emoji` or raw ISO codes).
- [app/frontend/src/components/ui/AppDialog.vue](../../app/frontend/src/components/ui/AppDialog.vue), [app/frontend/src/components/arena/PublicRoomsTable.vue](../../app/frontend/src/components/arena/PublicRoomsTable.vue).
- Visual reference (historical inspiration): [Desktop Arena](../../../.t3/userdata/attachments/e7510c5f-4aee-4fe2-8b04-76e954f1ea52-ed6ca1a6-8ef6-4587-8b46-49610bce8526.png).

## Task

1. **Expand Arena API Contract & Adapters (`listMatchHistory`, `getMatchReplay`):**
   - In [arena.contract.ts](../../app/frontend/src/api/contract/arena.contract.ts):
     - Add `listMatchHistory(limit?: number): Promise<MatchSummary[]>`.
     - Add `getMatchReplay(matchId: string): Promise<MatchReplayDetail | null>`.
   - In [arena.wails.ts](../../app/frontend/src/api/live/wails/arena.wails.ts):
     - Implement `listMatchHistory(limit = 20)` delegating to `Wails.ListMatchHistory(limit)`.
     - Implement `getMatchReplay(matchId)` delegating to `Wails.GetMatchReplay(matchId)` (mapping `404` / `"not found"` errors to `null` while propagating `403` / network failures).
   - In [arena.fixture.ts](../../app/frontend/src/api/mock/fixtures/arena.fixture.ts) and [mock.adapter.ts](../../app/frontend/src/api/mock/mock.adapter.ts):
     - Add realistic Spanish `MatchSummary[]` and `MatchReplayDetail` fixtures (supporting `DEFINITION_TO_WORD`, `WORD_TO_DEFINITION`, `WORD_TO_IMAGE`, explanations, and multi-participant `ParticipantRoundAnswer[]` timings).
     - Enforce `requireActiveSession()` in `MockArenaAPI.listMatchHistory` and `getMatchReplay`.

2. **Wire `/arena/history` in [router/index.ts](../../app/frontend/src/router/index.ts):**
   - Keep path `/arena/history`, name `arena-history`, `meta: { requiresAuth: true, breadcrumb: [{ label: "Home", to: "/" }, { label: "Arena", to: "/arena" }, { label: "Match History" }] }`, and update `component: () => import("@/views/ArenaHistoryView.vue")`.

3. **Build `ArenaHistoryView.vue`:**
   - Import `api` from `@/api` (zero direct `@bindings/palabrario/app/app` imports; zero hardcoded match history arrays).
   - Fetch `await api.arena.listMatchHistory(20)` on mount with explicit loading, empty (`No matches played yet` + `"Explore Open Matches →"` to `/arena` in a soft `border border-light bg-white p-8` or `bg-ground` box), and `role="alert"` error + retry states.
   - Render `"← Back to Arena"` link, editorial headline (`Match History & Replays`), and a soft `border border-light divide-y divide-light bg-white` table matching [PublicRoomsTable.vue](../../app/frontend/src/components/arena/PublicRoomsTable.vue) (`bg-ground` column header on `sm:grid`, omitting redundant top count/timezone/footer notes), displaying:
     - Room code (`#PIN` alphanumeric, e.g. `#MX8921`), deck title, format (`tabular-nums` rounds & seconds), top score (`@username` + `pts` or `winner_user_id`), finished timestamp, and `"View Replay →"` (`button-side--light button--small cursor-pointer`).
   - Clicking `"View Replay →"` opens `MatchReplayDialog.vue` for that `id_match`.

4. **Build `MatchReplayDialog.vue` (Reusable for `019` and `045` Podium):**
   - Accepts `v-model:open` and `matchId: string | null` (plus optional preloaded `replay?: MatchReplayDetail | null`).
   - Built on `AppDialog.vue` (`size="2xl"` or `"max-w-4xl"` — keeping `AppDialog`'s soft `border-light bg-white` chrome without extra `"3NF replay"` badges or `"Replay only"` footer labels). Includes loading, `role="alert"` error, and not-found handling.
   - Displays:
     - Header subtitle: `#PIN · deck title · total_rounds rounds · round_time_sec s`.
     - Soft-bordered (`border-light`) Final Podium (`1st`, `2nd`, `3rd` + rest) with `tabular-nums` scores and mapped full region names.
     - Round-by-round selector (`1..N`): left rail on `md:` (compact `01 Lemma` rows, without repeating `15s` on every row) + responsive mobile `Previous` / `Next` controls.
     - Active round detail: modality label (`Definition → Word`, etc.), prompt, 4 options (or 2×2 images when `modality === "WORD_TO_IMAGE"`) highlighting `correct_option`, plain `"Explanation"` block (`v-if="round.explanation"`), and participant breakdown (`@user_name`, mapped full region name via `regions.ts`, selected option or `"No answer"`, `time_spent_ms` in `ms`, and `points_earned` — omitting redundant `Correct`/`Incorrect` text columns).
   - **Strict Ground Rule:** Never render `flag_emoji` or raw dialect codes (`MX`, `CO`, `CU`); map `dialect_code` via [regions.ts](../../app/frontend/src/data/regions.ts) to full names (or omit if unmapped). Use `border-light` on cards/containers and reserve `border-main` strictly for primary CTAs, active selections, and alerts.

5. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Refreshed draft ticket (`019`) for post-`033`/`042` architecture (added `MockAdapter` fixtures, `requiresAuth` + `AppBreadcrumb`, `WORD_TO_IMAGE` & full region-name mapping, and scope boundaries).
- Built `/arena/history` (`ArenaHistoryView.vue`), `MatchReplayDialog.vue` (`AppDialog.vue` `size="2xl"`, soft `border-light` surfaces, mapped full region names), and `listMatchHistory`/`getMatchReplay` across `IArenaAPI`, `WailsArenaAdapter`, and `MockArenaAPI`; verified `wails3 task check` exit `0`.
