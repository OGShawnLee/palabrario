# Spec 076 — Verification Checks

All commands run from repository root `C:\Users\OGSha\OneDrive\Escritorio\Developer\Web Development\Palabrario`.

1. **`PROPOSED` present across all 5 updated specification files:**
   - `Select-String -Path .routing/academic/1-PROJECT-SPECIFICATION.md -Pattern "PROPOSED"` has `>= 5` matches.
   - `Select-String -Path .routing/DOMAIN.md -Pattern "PROPOSED"` has `>= 1` match.
   - `Select-String -Path .routing/API.md -Pattern "/curation/senses/\{senseId\}/(submit|withdraw)"` has `>= 2` matches.
   - `Select-String -Path .routing/services/dictionary_service.md -Pattern "PROPOSED"` has `>= 2` matches.
   - `Select-String -Path .routing/services/curation_service.md -Pattern "SubmitProposal|WithdrawProposal"` has `>= 2` matches.
2. **Scope check:**
   - `git status --short` shows only the 5 allowed `.routing/` files + `.tickets/076-spec-proposed-review-state/` (plus untouched `MOCK-ENTRY.md`, `infra/terraform/.terraform.lock.hcl`, and `.tickets/077-*` / `.tickets/078-*`).
