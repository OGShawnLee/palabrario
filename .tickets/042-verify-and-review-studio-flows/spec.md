# 042 — Spec: Verify & Audit End-to-End Studio Flows, RBAC, and UI/UX

- [x] `.tickets/042-verify-and-review-studio-flows/review.md` exists with an explicit `APPROVED` or `CHANGES_REQUESTED` verdict and file-level evidence.
- [x] `core-service` (`go test -race ./internal/service/...`) and `app` (`go test -race ./...`, `wails3 task check`) exit with code `0`.
- [x] Public `/decks/:id` and active Studio routes (`/studio`, `/studio/decks/:id`, `/studio/collections/:id`) enforce their access rules, redirect on `auth:expired`, render consistent `AppBreadcrumb` trails, and contain zero dead `/studio/study` or `/studio/mastery` links.
- [x] Role rules `RN03`, `RN04`, and `RN05` are verified across `Anonymous`, `LEARNER`, `EDITOR`, and `ADMIN`.
- [x] Zero occurrences of rendered `flag_emoji`, dialect code badges, or direct `@bindings/palabrario/app/app` imports exist in `app/frontend/src/views/` or `app/frontend/src/components/`.
- [x] No source code files were modified by the Reviewer and no unauthorized `git commit`, `git push`, or `git merge` was run.
