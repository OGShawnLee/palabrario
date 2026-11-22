# 051 — Spec: Verify & Audit End-to-End Editor, Admin & Settings Flows (`047`–`050`)

- [x] `.tickets/051-verify-and-review-governance-flows/review.md` exists with an explicit `APPROVED` or `CHANGES_REQUESTED` verdict and file-level evidence.
- [x] `app` (`go test -race -v ./...`, `wails3 task check`) and `core-service` (`go test -race -count=1 ./internal/service/...`) exit with code `0`.
- [x] `allowedRoles` guards, `TopBar` role links, `RN02`, `RN06`, `RN07`, `RN08`, and `LAST_ADMIN_PROTECTED` are verified across `Anonymous`, `LEARNER`, `EDITOR`, and `ADMIN`.
- [x] Zero occurrences of rendered `flag_emoji`, raw dialect codes, or direct `@bindings/palabrario/app/app` imports exist in `app/frontend/src/views/` or `app/frontend/src/components/`.
- [x] No source code files were modified by the Reviewer and no unauthorized `git commit`, `git push`, or `git merge` was run.
