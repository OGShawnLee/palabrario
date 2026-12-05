# 071 Changelog — Fix `e2e/e2e_test.go` Featured Collection & Deck Selectors

## Files Changed
- `e2e/e2e_test.go`: Replaced secondary-grid `a[href*="/collections/"]` and `a[href*="/decks/"]` selector waits in `TestE2E_PublicDiscoveryAndSearch` with `waitForBodyText` checks for `"Explore Collection"` on `/collections` and `"Featured Deck"` on `/decks`.

## Verification
- `VITE_API_MODE=mock bun run --cwd app/frontend build`: exit `0`.
- `go test -v -count=1 ./...` (in `e2e/`, `GOWORK=off`, against mock preview on `http://127.0.0.1:9245`): exit `0` — `6/6` tests passed (`ok palabrario/e2e 20.543s`); preview server stopped afterward.
- `Select-String` for `a[href*="/collections/"]` or `a[href*="/decks/"]` in `e2e/e2e_test.go`: `0` matches.
- `git log -n 1 --oneline`: `900c96f` (unchanged).
