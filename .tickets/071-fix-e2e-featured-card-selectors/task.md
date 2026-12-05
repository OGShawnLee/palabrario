# 071 — Fix `e2e/e2e_test.go` Featured Collection & Deck Selectors for Single-Item Real DB

| Field | Value |
| :--- | :--- |
| **ID** | `071` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking — warm reuse #3 from Ticket `069`/`070`) |
| **Role** | E2E Test Fix Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `e2e/e2e_test.go` (assert `"Explore Collection"` on `/collections` and `"Featured Deck"` on `/decks` instead of secondary-grid `a[href*="/collections/"]` and `a[href*="/decks/"]`)
- `.tickets/071-fix-e2e-featured-card-selectors/changelog.md` (create)

Must not touch:
- Any other file.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [e2e/e2e_test.go](../../e2e/e2e_test.go#L238-L255)
- [app/frontend/src/views/CollectionsView.vue](../../app/frontend/src/views/CollectionsView.vue#L21-L55)
- [app/frontend/src/components/decks/FeaturedDeckCard.vue](../../app/frontend/src/components/decks/FeaturedDeckCard.vue#L49-L66)

## Task
1. In `e2e/e2e_test.go` (`TestE2E_PublicDiscoveryAndSearch`):
   - On `/collections`: replace `waitForSelector(t, ctx, \`a[href*="/collections/"]\`, defaultTimeout)` with `waitForBodyText(t, ctx, "Explore Collection", defaultTimeout)`.
   - On `/decks`: replace `waitForSelector(t, ctx, \`a[href*="/decks/"]\`, defaultTimeout)` with `waitForBodyText(t, ctx, "Featured Deck", defaultTimeout)`.
2. Run `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`) against mock preview (`http://127.0.0.1:9245`) and stop the preview server afterward to confirm `6/6` pass.

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/071-fix-e2e-featured-card-selectors/changelog.md` (max ~20 lines).
