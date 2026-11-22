# 051 — Verify & Audit End-to-End Editor, Admin & Settings Flows (`047`–`050`)

| Field | Value |
| :--- | :--- |
| **ID** | 051 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: high` (`gemini-4-hydrogen`) |
| **Role** | Reviewer (`review`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Final read-only verification and security/UI gate for the Editor, Admin & Settings suite (`047`–`050`). Audits RBAC route guards (`allowedRoles`), `RN02` / `RN06` / `RN07` / `RN08` / `LAST_ADMIN_PROTECTED`, Go `-race` tests across `app` and `core-service`, `AppBreadcrumb` trails, and `DESIGN.md` / regional naming ground rules.

## Scope

May create or edit:
- `.tickets/051-verify-and-review-governance-flows/review.md` (create)

Must not touch:
- Any Go, TypeScript, Vue, SQL, or `.routing/` source file (this is a read-only Reviewer gate).
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.routing/CONTEXT.md](../../.routing/CONTEXT.md), [.routing/DESIGN.md](../../.routing/DESIGN.md), [.routing/ROUTES.md](../../.routing/ROUTES.md), [.routing/API.md](../../.routing/API.md).
- [.routing/services/governance_service.md](../../.routing/services/governance_service.md) and [.routing/services/curation_service.md](../../.routing/services/curation_service.md).
- [.agents/skills/ui-ux-audit/SKILL.md](../../.agents/skills/ui-ux-audit/SKILL.md).
- Changelogs from `.tickets/047-*`, `048-*`, `049-*`, and `050-*`.

## Task

1. **Contract & BFF Parity Audit (`047`):**
   - Verify `IGovernanceAPI`, `ICurationAPI`, `IMediaAPI`, `IAuthAPI`, and `IDictionaryAPI` parity across `WailsAdapter` and `MockAdapter`, with zero `@bindings/palabrario/app/app` imports inside views/components/composables.
   - Verify `go test -race -v ./...` in `app/` and `go test -race -count=1 ./internal/service/...` in `core-service/` (against `:5433` when available) pass.

2. **RBAC, Business Rules & Role Matrix Audit (`048`–`050`):**
   - Verify `Anonymous` → `/editor`, `/admin`, `/settings` redirect to `/auth/sign-in?redirect=...`, and `"Report Word"`/`"Report Sense"` redirect guests cleanly.
   - Verify `LEARNER` → `/editor` or `/admin` is blocked by `allowedRoles` guard; `EDITOR` → `/admin` is blocked; `ADMIN` accesses both.
   - Verify `RN02` (single pending request), `RN06` (3-vote auto-approval), `RN07` (no self-approval), `RN08` (Admin override & ticket issuance), and `LAST_ADMIN_PROTECTED` (`409` handling).

3. **UI/UX & Ground-Rule Audit (`DESIGN.md` & `ui-ux-audit`):**
   - Static grep across `app/frontend/src/views/` and `app/frontend/src/components/` confirming zero rendered `flag_emoji` or raw dialect codes (`MX`, `CU`, `CL`, etc.).
   - Verify `wails3 task check` (from `app/`) exits `0` and write `.tickets/051-verify-and-review-governance-flows/review.md`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `051` for Editor, Admin & Settings verification gate.
- Completed read-only Reviewer & `ui-ux-audit` gate (`review.md` verdict `APPROVED`; `app` `-race`, `core-service` `-race` vs. `:5433`, and `wails3 task check` all exited `0`; 4 non-blocking notes captured in draft ticket `052`).
