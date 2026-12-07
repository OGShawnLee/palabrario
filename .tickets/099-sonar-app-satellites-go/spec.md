# Spec 099 — Verification Checks

1. `go vet ./realtime-service/... ./image-service/...` and `(cd app && go vet ./...)` and `(cd e2e && GOWORK=off go vet ./...)` all exit 0.
2. `go test -race -count=1 ./realtime-service/... ./image-service/...` exits 0.
3. `(cd app && go test -race -count=1 ./...)` exits 0 (all 23 BFF tests pass).
4. `(cd e2e && GOWORK=off go test -c ./...)` compiles cleanly (and delete any generated `e2e.test` binary).
5. Zero `"ws://"` or `"http://"` literal scheme checks remain at `app/app.go:93` or `app/app_arena.go:121`.
