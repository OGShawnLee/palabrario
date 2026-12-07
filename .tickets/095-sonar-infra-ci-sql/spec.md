# Spec 095 — Verification Checks

1. `.sonarcloud.properties` exists with valid `sonar.exclusions`, `sonar.cpd.exclusions`, and `pg1`/`pg2` multicriteria rules.
2. All 4 workflow files in `.github/workflows/` parse as valid YAML, pin `setup-bun` and `action-gh-release` to full 40-char SHAs, use `bun install --frozen-lockfile --ignore-scripts`, and `mobile-release.yml` uses `./node_modules/.bin/cap`.
3. `Dockerfile` line 16 quotes `"./${SERVICE}"`.
4. `scripts/smoke.sh` passes `bash -n scripts/smoke.sh` (or syntax check) and uses `[[ ... ]]`.
5. `sql/migrations/003_deck_game_and_milestones.sql` has a `WHERE` clause on its `UPDATE` and `core-service` migration tests (`go test -race -v ./internal/database/...`) pass.
6. `sql/seed_dev.sql` contains zero literal `$2a$`/`$2b$` bcrypt hashes and uses `pgcrypto` `crypt('password123', gen_salt('bf', 10))`.
7. `bun install --frozen-lockfile --ignore-scripts` succeeds cleanly in workspace root.
