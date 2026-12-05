# 068 — Change Log

## Files Changed
- `app/frontend/src/api/mock/fixtures/user.fixture.ts`: Unified `MOCK_LEARNER_EMAIL`, `MOCK_EDITOR_EMAIL`, and `MOCK_SUSPENDED_EMAIL` to `gael@palabrario.org`, `silas@palabrario.org`, and `suspended@palabrario.org`.
- `app/frontend/src/api/mock/fixtures/governance.fixture.ts`: Unified `MOCK_ADMIN_EMAIL` to `admin@palabrario.org` and updated approved editor request `user_email` to `silas@palabrario.org`.
- `e2e/e2e_test.go`: Added `envOr` overrides (`E2E_LEARNER_EMAIL`, `E2E_EDITOR_EMAIL`, `E2E_ADMIN_EMAIL`, `E2E_PASSWORD`) defaulting to `@palabrario.org` accounts, `waitForBodyTextFold` for case-insensitive lemma matching, and unique timestamped deck title in `TestE2E_StudioCreateDeck`.
- `.github/workflows/ci.yml`: Replaced `docker-build` with `fullstack-e2e` (builds frontend in `http` mode, boots `docker compose up -d --build`, seeds `sql/seed_dev.sql`, runs `scripts/smoke.sh`, runs `e2e/` against `http://127.0.0.1:8080`, dumps logs on failure, tears down with `docker compose down -v`).
- `Taskfile.yml`: Added `test:e2e:live` task targeting `E2E_BASE_URL=http://127.0.0.1:8080` with `GOWORK: 'off'`.
- `README.md`: Updated Seed Accounts section to state both local PostgreSQL and `MockAdapter` share `admin@palabrario.org`, `silas@palabrario.org`, and `gael@palabrario.org`.

## Verification
- `git grep -n "palabrario\.app" -- app/frontend/src/api/mock/ e2e/ README.md`: exit code `1` (`0` occurrences).
- `bun test` (in `app/frontend/`): exit code `0` (`18 pass, 0 fail`).
- `go test -v -count=1 ./...` (in `e2e/` with `GOWORK=off` against mock preview on `http://127.0.0.1:9245`): exit code `0` (`6/6` `TestE2E_*` passed in `27.552s`).
- `wails3 task check` (in `app/`): exit code `0` (`bindings`, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`).
- `Bun.YAML.parse` on `Taskfile.yml` and `.github/workflows/ci.yml`: exit code `0` (`YAML OK`).
- `git log -n 1 --oneline`: `8107bb0` (HEAD unchanged).
