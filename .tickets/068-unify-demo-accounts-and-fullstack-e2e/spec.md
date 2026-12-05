# 068 — Acceptance Spec

## Account Unification
- [x] `0` occurrences of `palabrario\.app` across `app/frontend/src/api/mock/`, `e2e/`, and `README.md`.
- [x] `user.fixture.ts` defines `gael@palabrario.org` and `silas@palabrario.org`; `governance.fixture.ts` defines `admin@palabrario.org`.

## Build, Unit & E2E Gates
- [x] `bun test` (in `app/frontend/`) exits `0`.
- [x] `wails3 task check` (in `app/`) exits `0`.
- [x] `go test -v -count=1 ./...` (in `e2e/` with `GOWORK=off` against mock preview on `http://127.0.0.1:9245`) exits `0` with all 6 `TestE2E_*` journeys passing.

## Full-Stack CI & Taskfile Wiring
- [x] `.github/workflows/ci.yml` defines `fullstack-e2e` (builds frontend in `http` mode, boots `docker compose up -d --build`, seeds `sql/seed_dev.sql`, runs `scripts/smoke.sh`, runs `e2e/` against `http://127.0.0.1:8080`, dumps logs on failure, tears down with `docker compose down -v`) and parses as valid YAML (`Bun.YAML.parse` exits `0`).
- [x] `Taskfile.yml` contains `test:e2e:live` and parses as valid YAML (`Bun.YAML.parse` exits `0`).
- [x] `git log -n 1 --oneline` HEAD is unchanged (`8107bb0`) and `.tickets/068-unify-demo-accounts-and-fullstack-e2e/changelog.md` exists.
