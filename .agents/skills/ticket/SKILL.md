---
name: ticket
description: Create a Palabrario worker ticket (task.md and spec.md) under .tickets/. Use whenever work will be delegated to an Investigator, Implementer, Translator, or Reviewer subagent so execution is unambiguous, scope-locked, and mechanically verifiable.
---

# Ticket

A ticket lives at `.tickets/<id>-<slug>/` (next free 3-digit `<id>`, lowercase hyphenated `<slug>`) and contains `task.md` (assignment) and `spec.md` (executable acceptance gate). Write so a fast, smaller model (`gemini-4-hydrogen`) can execute on the first pass without guessing or drifting.

## Before Writing: Resolve Every Ambiguity
Never leave a product, UX, or security decision to the worker (e.g., never write *"allow X OR restrict Y"*). If any goal, file path, security policy, or business rule is undecided, ask the user short specific questions first.

## `task.md` Exact Structure

```markdown
# <id> — <short outcome>

| Field | Value |
| :--- | :--- |
| **ID** | `<id>` |
| **Status** | `draft` |
| **Model** | <model + thinking level> |
| **Role** | <role title> (`research` \| `implementation` \| `review`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `<exact/file/path>` (action)
- `.tickets/<id>-<slug>/changelog.md` (or `report.md` / `review.md`)

Must not touch:
- Any file outside the list above; `app/frontend/uno.config.ts` (unless explicitly approved); Go backend (`core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `SCHEMA_FINAL.sql`) unless explicitly authorized.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- Link exact raw source files + line ranges (`#L..`) and only the relevant `.routing/` file(s).
- Avoid feeding prior verbose `changelog.md` dumps when the raw code itself is the truth.

## Task
1. Imperative, single-action steps with exact symbol names, paths, and error codes.
2. For any `src/api/contract/` change, explicitly require 3-way parity: `live/wails/`, `live/http/`, `mock/`, and `bun test`.

## Pitfalls & Non-Goals
- List 2–4 concrete traps to avoid (e.g., do not loosen shared `ValidateInternalMediaURL` for other domains; reject `data:image/svg+xml`; check `file.size` before `file.arrayBuffer()`; use `127.0.0.1:5433` for Postgres tests on Windows; preserve `404 -> null` vs `403 -> throw`).

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/<id>-<slug>/changelog.md` (max ~40 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary (never paste full Vite asset tables or raw multi-page logs).
- **Proposals / Issues:** any proposed `uno.config.ts` shortcuts or blockers (stop and log instead of guessing).
```

## `spec.md` Rules (Must Be Mechanically Verifiable)
Every checkbox in `spec.md` must be answerable yes/no with an **exact command, path, grep, or assertion** — never vague prose:
1. **Build & Test commands** with exact working directory and expected exit code (`0`):
   - Frontend: `wails3 task check` (in `app/`); `bun test` (in `app/frontend/`) when touching `src/api/live/http/` or tested modules.
   - Go: `go test -race -count=1 ./...` in affected packages (with `TEST_DATABASE_URL="postgresql://postgres:postgres@127.0.0.1:5433/postgres?sslmode=disable"` for `core-service` DB suites).
2. **Positive behavior assertions:** Named unit tests or exact file/symbol checks proving the feature works.
3. **Negative / Security / Boundary assertions:** Explicit checks for what must *not* happen (`403` vs `404` preserved, `0` matches for `flag_emoji` or raw dialect codes, `0` domain `@bindings/palabrario/app/app` imports outside `WindowBar.vue`, invalid inputs rejected).
4. **Scope & Git hygiene check:** `git status --short` / `git diff --name-only` contains only files inside `Scope`, and `git log -n 1` HEAD is unchanged (no unauthorized commits).
5. **Artifact check:** `changelog.md` (or `report.md`/`review.md`) exists, is concise, and records verification results.

## Model Selection Defaults
- **Investigator (`research`):** `gemini-4-hydrogen`, high thinking.
- **Implementer (`implementation`):** `gemini-4-hydrogen`, medium thinking.
- **Translator (`implementation`, docs-only):** `gemini-3.8-flash`, high thinking (must include length check: within 100 lines of Spanish original).
- **Reviewer (`review`):** `gemini-4-hydrogen`, high thinking (or Claude Sonnet 5.5).

## Pre-Dispatch Self-Check
Re-read `task.md` and `spec.md` as a weak agent: remove every *"or"*, *"appropriate"*, *"as needed"*, and *"relevant files"*. Present the ticket path and any open point to the user; do not dispatch or commit until confirmed.
