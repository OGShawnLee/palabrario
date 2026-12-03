# 057 — Spec: Remove Legacy Directories/Files, Move Academic Spec & Sync Workspace Configs

- [x] `.routing/academic/1-PROJECT-SPECIFICATION.md` exists and is non-empty.
- [x] `MOCK-ENTRY.md` still exists at repo root.
- [x] None of `.context`, `local-app`, `packages`, `learning`, `proposals`, `.claude`, `AGENT_WORKFLOW.md`, `SERVER-GUIDE.md`, or `tsconfig.base.json` exist on disk.
- [x] `go.work` contains `.` and `./app` and does not reference `local-app`.
- [x] `package.json` `workspaces` contains only `["app/frontend"]` and `bun install --frozen-lockfile` exits with code `0`.
- [x] `go build ./core-service/... ./realtime-service/... ./image-service/... ./pkg/...` exits with code `0`.
- [x] `bun test` (in `app/frontend/`) exits with code `0`.
- [x] `wails3 task check` (in `app/`) exits with code `0`.
- [x] `git log -n 1 --oneline` is unchanged (`51ca36d`, no unauthorized commits).
- [x] `.tickets/057-cleanup-legacy-files-and-move-academic-spec/changelog.md` exists and is concise (<= 40 lines).
