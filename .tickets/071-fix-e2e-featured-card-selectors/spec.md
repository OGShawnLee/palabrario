# 071 — Acceptance Spec

- [x] `e2e/e2e_test.go` checks `"Explore Collection"` on `/collections` and `"Featured Deck"` on `/decks` (0 occurrences of `a[href*="/collections/"]` or `a[href*="/decks/"]`).
- [x] `go test -v -count=1 ./...` (in `e2e/`, `GOWORK=off`, against mock preview on `http://127.0.0.1:9245`) exits `0` with `6/6` passing.
- [x] `git log -n 1 --oneline` HEAD is unchanged (`900c96f`) and `.tickets/071-fix-e2e-featured-card-selectors/changelog.md` exists.
