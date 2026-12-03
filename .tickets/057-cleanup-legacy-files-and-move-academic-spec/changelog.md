# 057 — Changelog

## Files Changed / Removed
- **Moved (verbatim):** `.context/academic/1-PROJECT-SPECIFICATION.md` -> `.routing/academic/1-PROJECT-SPECIFICATION.md`
- **Removed:** `.context/`, `local-app/`, `packages/`, `learning/`, `proposals/`, `.claude/`, `AGENT_WORKFLOW.md`, `SERVER-GUIDE.md`, `tsconfig.base.json`
- **Kept untouched:** `MOCK-ENTRY.md`, `README.md`
- **Updated:**
  - `go.work`: removed `./local-app` (kept `.` and `./app`)
  - `package.json`: set `workspaces` to `["app/frontend"]`
  - `app/frontend/tsconfig.json`: inlined `tsconfig.base.json` compiler options, removed `extends`
  - `Vagrantfile`: removed `"local-app/"` and `"local-app-prototype/"` from `rsync__exclude`
  - `bun.lock`: refreshed via `bun install` (2 packages removed)

## Verification
- `bun install` (root) -> exit `0`: updated `bun.lock` (`2 packages removed`).
- `bun install --frozen-lockfile` (root) -> exit `0`: `Checked 265 installs across 308 packages (no changes)`.
- `go build ./core-service/... ./realtime-service/... ./image-service/... ./pkg/...` -> exit `0`: all backend packages built cleanly.
- `bun test` (`app/frontend/`) -> exit `0`: `9 pass, 0 fail` (46 expect() calls).
- `wails3 task check` (`app/`) -> exit `0`: bindings generated, `vue-tsc --noEmit`, `vite build --mode production`, and `go build .` succeeded.
- `git log -n 1 --oneline` -> `51ca36d` (unchanged; no commits made).

## Proposals / Issues
- None. Ready for Ticket `058` (`README.md` cleanup).
