# Ticket 102 — Resolve Final 24 Real SonarCloud Code Smells

## Goal
Resolve all 24 remaining actionable SonarCloud Code Smells across Go, Vue, and TypeScript (keeping `ModelBindingsBridge` in `app/app.go:489` intact so Wails bindings stay untouched).

## Scope
ONLY modify these 11 files + `.tickets/102-sonar-final-24-smells/changelog.md`:
1. `app/app.go`
2. `app/frontend/src/api/mock/mock.adapter.ts`
3. `app/frontend/src/components/SearchModal.vue`
4. `app/frontend/src/components/dictionary/DictionaryCollectionsSection.vue`
5. `core-service/internal/service/achievement_evaluator.go`
6. `core-service/internal/service/arena_catalog_service.go`
7. `core-service/internal/service/arena_service_test.go`
8. `core-service/internal/service/mastery_service.go`
9. `core-service/internal/service/service_test.go`
10. `core-service/internal/service/studio_mastery_test.go`
11. `image-service/internal/api/middleware/auth_middleware_test.go`
12. `realtime-service/internal/service/service_test.go`

## Exact Issues to Resolve (24 issues)
1. `app/app.go:156` (`go:S1186`): Add a nested comment inside `SetContext` explaining why the function body is intentionally empty (context is not retained on the struct per `go:S8242`). Do NOT touch `ModelBindingsBridge` at line 489.
2. `app/frontend/src/api/mock/mock.adapter.ts:3068` (`typescript:S107`): Refactor `evaluateAnswerBadges` (9 params) to take a typed options object (<= 7 params).
3. `app/frontend/src/api/mock/mock.adapter.ts:3638` (`typescript:S3776`): Refactor function at L3638 to reduce Cognitive Complexity from 26 to <= 15.
4. `app/frontend/src/components/SearchModal.vue:422, 460, 499` (`Web:S6845`): Remove `tabindex="0"` from non-interactive elements (`<div>`/`<li>`) and wrap/convert the clickable result item to a semantic `<button type="button" class="w-full text-left ...">` so both `Web:S6845` and `Web:MouseEventWithoutKeyboardEquivalentCheck` are satisfied cleanly! Keep all existing text/classes/click behavior identical so `TestE2E_GlobalSearchModal` passes.
5. `app/frontend/src/components/dictionary/DictionaryCollectionsSection.vue:112, 170` (`Web:S6845`): Replace `tabindex="0"` + click/keydown on `<li>` with a semantic `<button type="button" class="w-full text-left ...">` inside `<li>` (preserving exact layout and click behavior).
6. `core-service/internal/service/achievement_evaluator.go:206` (`go:S3776`): Reduce Cognitive Complexity from 25 to <= 15 via clean helpers.
7. `core-service/internal/service/arena_catalog_service.go:732` (`go:S107`): Refactor helper function (9 params) to accept a small internal struct (<= 7 params).
8. `core-service/internal/service/arena_service_test.go:541` (`go:S3776`): Reduce Cognitive Complexity from 20 to <= 15 via clean test helpers.
9. `core-service/internal/service/mastery_service.go`:
   - L176 (`go:S3776`, 25 -> <= 15)
   - L314 (`go:S3776`, 18 -> <= 15)
   - L784 (`go:S3776`, 54 -> <= 15)
   - L968 (`go:S3776`, 16 -> <= 15)
   - L1439, L1605, L1660, L1736 (`go:S107`, 9–11 params -> group into small internal input structs, <= 7 params).
10. `core-service/internal/service/service_test.go:1155` (`go:S3776`, 19 -> <= 15).
11. `core-service/internal/service/studio_mastery_test.go:236, 695` (`go:S107`, 8–9 params -> small internal helper struct).
12. `image-service/internal/api/middleware/auth_middleware_test.go:77` (`go:S8209`): Group consecutive parameters of the same type.
13. `realtime-service/internal/service/service_test.go:589` (`go:S107`, 9 params -> small internal helper struct).

## Guardrails
- Zero exported API/HTTP/Wails signature changes.
- Preserve 100% of existing tests and E2E DOM text/behavior.
- Do NOT commit or push.
