# Ticket 099 — SonarCloud Remediation: Desktop BFF (`app/`), Satellite Services (`realtime-service/`, `image-service/`) & `e2e/` (58 issues incl. 3 Vulnerabilities)

## Goal
Resolve ALL 3 `go:S5332` Security Vulnerabilities in `app/app.go` and `app/app_arena.go`, and resolve the Go Code Smells (`go:S3776`, `go:S8209`, `go:S1192`, `go:S8242`, etc.) across `app/*.go`, `realtime-service/`, `image-service/`, and `e2e/`.

## Scope
ONLY modify `.go` files under `app/`, `realtime-service/`, `image-service/`, and `e2e/`, and write `.tickets/099-sonar-app-satellites-go/changelog.md`.
Do NOT touch `app/frontend/`, `app/build/`, `core-service/`, or `pkg/`.

## Critical Guardrails
1. **Fix ALL 3 `go:S5332` Vulnerabilities (`app/app.go:93` and `app/app_arena.go:121`):**
   - Replace literal `"http://"` / `"ws://"` string prefix checks and concatenations with `net/url.Parse` scheme inspection (`switch strings.ToLower(u.Scheme) { case "https": u.Scheme = "wss"; case "http": u.Scheme = "ws" }`) so local development URLs still work 100% identically (`TestResolveBackendURLs` and `TestConnectArenaRoom*` must pass!) with zero hardcoded cleartext protocol scheme literals!
2. **Preserve ALL exported Wails BFF method signatures in `app/*.go`:**
   - Grouping `(a string, b string)` -> `(a, b string)` (`go:S8209`) is 100% safe and keeps Wails bindings identical.
   - Keep `ModelBindingsBridge` in `app/app.go:470` intact so we do NOT break generated `app/frontend/bindings/` TypeScript signatures!
   - For `go:S8242` (`app/app.go:38` `ctx context.Context` field on `App`): check if `a.ctx` is actually used anywhere in `app/*.go` — if unused or only set in `ServiceStartup`, remove the unused struct field cleanly (or pass `context.Background()` where needed); if required by Wails runtime calls, keep it and note in changelog.
3. **Fix `go:S1192` & `go:S3776`** in `app/`, `realtime-service/`, `image-service/`, and `e2e/` by extracting clean package-level constants and helper functions while preserving 100% of test assertions and runtime behavior.

## Exact SonarCloud Issue Inventory (58 issues across 29 `.go` files)
### `app/app.go` (7 issues)
- L38: `[SMELL/MAJOR] go:S8242` — Remove this 'context.Context' field and pass context as a parameter to methods that need it.
- L93: `[VULN/MAJOR] go:S5332` — Using WS protocol is insecure. Use WSS instead.
- L93: `[VULN/MAJOR] go:S5332` — Using HTTP protocol is insecure. Use HTTPS instead.
- L343: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "application/json" 4 times.
- L376: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 20 to the 15 allowed.
- L434: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L470: `[SMELL/MAJOR] go:S107` — This function has 71 parameters, which is greater than the 7 authorized.

### `app/app_arena.go` (2 issues)
- L102: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 41 to the 15 allowed.
- L121: `[VULN/MAJOR] go:S5332` — Using WS protocol is insecure. Use WSS instead.

### `app/app_arena_test.go` (1 issues)
- L55: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 22 to the 15 allowed.

### `app/app_auth_test.go` (4 issues)
- L238: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 38 to the 15 allowed.
- L386: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 19 to the 15 allowed.
- L453: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 19 to the 15 allowed.
- L519: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 18 to the 15 allowed.

### `app/app_dictionary.go` (6 issues)
- L41: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L107: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "/api/v1/words/" 3 times.
- L166: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "/api/v1/senses/" 5 times.
- L244: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L250: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L304: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "/api/v1/curation/senses/" 5 times.

### `app/app_governance.go` (2 issues)
- L105: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L105: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.

### `app/app_governance_test.go` (2 issues)
- L18: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 18 to the 15 allowed.
- L79: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 16 to the 15 allowed.

### `app/app_media.go` (1 issues)
- L20: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.

### `app/app_studio.go` (6 issues)
- L81: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "/api/v1/collections/" 5 times.
- L141: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "/api/v1/decks/" 7 times.
- L213: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L272: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L301: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L325: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.

### `app/app_studio_test.go` (1 issues)
- L15: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 19 to the 15 allowed.

### `app/app_test.go` (1 issues)
- L49: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 18 to the 15 allowed.

### `e2e/editorial_test.go` (1 issues)
- L111: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 21 to the 15 allowed.

### `e2e/studio_test.go` (1 issues)
- L228: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 40 to the 15 allowed.

### `image-service/internal/api/handlers/image_handler.go` (2 issues)
- L50: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "too large" 3 times.
- L51: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "el archivo supera el tamaño máximo permitido" 5 times.

### `image-service/internal/api/middleware/auth_middleware_test.go` (1 issues)
- L18: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 45 to the 15 allowed.

### `image-service/internal/api/router.go` (1 issues)
- L94: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "Content-Type" 3 times.

### `image-service/internal/config/config.go` (1 issues)
- L28: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 21 to the 15 allowed.

### `image-service/internal/config/config_test.go` (1 issues)
- L10: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 19 to the 15 allowed.

### `image-service/internal/processor/processor.go` (3 issues)
- L8: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "image/jpeg" 4 times.
- L9: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "image/png" 5 times.
- L52: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 16 to the 15 allowed.

### `image-service/internal/safety/validator.go` (1 issues)
- L26: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 38 to the 15 allowed.

### `image-service/internal/safety/validator_test.go` (1 issues)
- L10: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 26 to the 15 allowed.

### `image-service/internal/storage/storage.go` (2 issues)
- L16: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L40: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.

### `image-service/main_test.go` (1 issues)
- L94: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 38 to the 15 allowed.

### `realtime-service/internal/api/api_test.go` (1 issues)
- L22: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 37 to the 15 allowed.

### `realtime-service/internal/config/config.go` (1 issues)
- L26: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 16 to the 15 allowed.

### `realtime-service/internal/config/config_test.go` (1 issues)
- L10: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 19 to the 15 allowed.

### `realtime-service/internal/service/core_client.go` (1 issues)
- L51: `[SMELL/CRITICAL] go:S1192` — Define a constant instead of duplicating this literal "application/json" 3 times.

### `realtime-service/internal/service/room.go` (3 issues)
- L133: `[SMELL/MAJOR] go:S8209` — Group together these consecutive parameters of the same type.
- L314: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 57 to the 15 allowed.
- L387: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 20 to the 15 allowed.

### `realtime-service/internal/service/service_test.go` (2 issues)
- L312: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 29 to the 15 allowed.
- L437: `[SMELL/CRITICAL] go:S3776` — Refactor this method to reduce its Cognitive Complexity from 49 to the 15 allowed.

