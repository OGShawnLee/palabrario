# Spec 098 — Verification Checks

1. `go vet ./pkg/... ./core-service/...` exits 0.
2. `go build ./pkg/... ./core-service/...` exits 0.
3. `go test -race -count=1 ./pkg/... ./core-service/internal/database/...` exits 0 (and `go test -c` compiles every test package in `core-service/...` cleanly with 0 errors).
4. Zero files under `core-service/internal/db/` were modified.
