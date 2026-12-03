# 057 — Remove Legacy Directories/Files, Move Academic Spec & Sync Workspace Configs

| Field | Value |
| :--- | :--- |
| **ID** | `057` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Build & Repo Maintainer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create, move, edit, or delete:
- Move `.context/academic/1-PROJECT-SPECIFICATION.md` $\to$ `.routing/academic/1-PROJECT-SPECIFICATION.md` (preserve file bytes verbatim; keep in Spanish)
- Delete: `.context/`, `local-app/`, `packages/`, `learning/`, `proposals/`, `.claude/`, `AGENT_WORKFLOW.md`, `SERVER-GUIDE.md`, `tsconfig.base.json`
- Edit: `go.work`, `package.json`, `bun.lock` (via `bun install`), `Vagrantfile`, `app/frontend/tsconfig.json`
- Create: `.tickets/057-cleanup-legacy-files-and-move-academic-spec/changelog.md`

Must not touch:
- `MOCK-ENTRY.md` (explicitly kept by user!)
- `README.md` (handled in Ticket `058`)
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`, `app/frontend/src/`, `.routing/*.md`, `.agents/`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [go.work](../../go.work)
- [package.json](../../package.json)
- [Vagrantfile](../../Vagrantfile)
- [tsconfig.base.json](../../tsconfig.base.json)
- [app/frontend/tsconfig.json](../../app/frontend/tsconfig.json)

## Task

1. **Move Academic Spec:**
   - Create `.routing/academic/` and move `.context/academic/1-PROJECT-SPECIFICATION.md` to `.routing/academic/1-PROJECT-SPECIFICATION.md` without modifying its contents.
2. **Delete Legacy Directories & Files:**
   - Delete `.context/`, `local-app/`, `packages/`, `learning/`, `proposals/`, `.claude/`, `AGENT_WORKFLOW.md`, and `SERVER-GUIDE.md`.
   - Leave `MOCK-ENTRY.md` untouched.
3. **Update Workspace Configs:**
   - `go.work`: remove `./local-app` so `use (...)` contains only `.` and `./app`.
   - `package.json`: update `workspaces` to `["app/frontend"]` (removing `"packages/*"` and `"local-app/frontend"`).
   - `app/frontend/tsconfig.json`: inline the compiler options from `tsconfig.base.json` (`target`, `module`, `moduleResolution`, `strict`, `isolatedModules`, `verbatimModuleSyntax`, `skipLibCheck`) and remove `"extends": "../../tsconfig.base.json"`, then delete `tsconfig.base.json`.
   - `Vagrantfile`: remove stale `"local-app/"` and `"local-app-prototype/"` entries from `rsync__exclude`.
4. **Refresh Lockfile & Verify:**
   - Run `bun install` at repo root to update `bun.lock`, then verify `bun install --frozen-lockfile` succeeds.
   - Run `go build ./core-service/... ./realtime-service/... ./image-service/... ./pkg/...`.
   - Run `bun test` in `app/frontend/` and `wails3 task check` in `app/`.

## Pitfalls & Non-Goals
- **Do not delete `MOCK-ENTRY.md`** — the user explicitly asked to keep it.
- **Do not alter `.routing/academic/1-PROJECT-SPECIFICATION.md`** — it stays verbatim in Spanish.
- **Do not leave `"extends": "../../tsconfig.base.json"`** in `app/frontend/tsconfig.json` after deleting `tsconfig.base.json`, or `vue-tsc` will fail.
- **Do not run `git commit`, `git push`, or `git merge`.**

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/057-cleanup-legacy-files-and-move-academic-spec/changelog.md` (max 35 lines):
- **Files Changed / Removed:** concise list.
- **Verification:** exact command + exit code + 1-line summary (no Vite asset dumps).
- **Proposals / Issues:** any blockers or follow-ups.
