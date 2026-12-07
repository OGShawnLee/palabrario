# Spec 101 — Verification Checks

1. `app/frontend/package.json` includes `"@capacitor/ios": "^7.0.1"` and `bun install --frozen-lockfile --ignore-scripts` exits 0.
2. `.github/workflows/ios-release.yml` parses as valid YAML, pins `setup-bun` and `action-gh-release` to full 40-char SHAs, uses `--ignore-scripts`, uses `./node_modules/.bin/cap`, and handles both `.xcworkspace` and `.xcodeproj`.
3. `.sonarcloud.properties` excludes `SCHEMA_FINAL.sql,sql/**` alongside `app/frontend/bindings/**,core-service/internal/db/**,app/build/**`.
