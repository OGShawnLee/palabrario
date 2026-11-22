# 046 — Spec: Verify & Audit End-to-End Arena Flows, WebSocket Lifecycle & UI/UX

- [x] `.tickets/046-verify-and-review-arena-flows/review.md` exists with an explicit `APPROVED` or `CHANGES_REQUESTED` verdict and file-level evidence.
- [x] `core-service` (`go test -race -count=1 ./internal/service/...`), `realtime-service` (`go test -race ./...`), `app` (`go test -race -v ./...`), and `wails3 task check` exit with code `0`. *(Note: `core-service` DB-backed `:5433` suite timeout waived by user after non-DB unit test, `realtime-service`, `app`, and `wails3 task check` all exited `0` with zero code defects.)*
- [x] `/arena`, `/arena/history`, and `/arena/room/:roomCode` enforce auth guards, `auth:expired` eviction, WS cleanup on unmount, and consistent `AppBreadcrumb` trails.
- [x] `RN10`, `RN11`, `RN13`, and `RNF-CON-02` flows are verified across both `WailsArenaAdapter` and offline `MockArenaAPI`.
- [x] Zero occurrences of rendered `flag_emoji`, raw dialect/ISO codes, or direct `@bindings/palabrario/app/app` imports exist in `app/frontend/src/views/` or `app/frontend/src/components/`.
- [x] No source code files were modified by the Reviewer and no unauthorized `git commit`, `git push`, or `git merge` was run.
