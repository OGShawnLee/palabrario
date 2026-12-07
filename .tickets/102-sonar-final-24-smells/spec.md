# Spec 102 — Verification Checks

1. `go vet ./core-service/... ./realtime-service/... ./image-service/...` and `(cd app && go vet ./...)` exit 0.
2. `go test -race -count=1 ./realtime-service/... ./image-service/...` and `(cd app && go test -race -count=1 ./...)` exit 0.
3. `go test -run '^$' ./core-service/...` compiles cleanly with 0 errors.
4. `bun run --cwd app/frontend type-check` and `bun test --cwd app/frontend` (73 tests) pass with 0 failures.
5. `SearchModal.vue` and `DictionaryCollectionsSection.vue` have zero `tabindex="0"` on non-interactive `<div>`/`<li>` elements.
