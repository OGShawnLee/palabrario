# Changelog — Ticket 101

## Summary
Restored the unsigned iOS `.ipa` release workflow (Option B), added `@capacitor/ios` (`^7.0.1`) to frontend dependencies, updated `bun.lock`, and excluded PostgreSQL SQL files from SonarCloud PL/SQL analysis.

## Changes
- `app/frontend/package.json`: Added `"@capacitor/ios": "^7.0.1"` under `dependencies`.
- `bun.lock`: Updated via `bun install --ignore-scripts` at workspace root.
- `.github/workflows/ios-release.yml`: Created dedicated iOS release workflow (`macos-latest`, `production` environment, `workflow_dispatch` with `server_url`/`api_mode` inputs and `v*` tag push trigger, `permissions: contents: write`, pinned SHAs for `oven-sh/setup-bun` and `softprops/action-gh-release`, `--ignore-scripts`, `./node_modules/.bin/cap add ios` & `sync ios`, unsigned `xcodebuild` archive handling both `ios/App/App.xcworkspace` and `ios/App/App.xcodeproj`, `Palabrario.ipa` packaging, artifact upload, and GitHub Release attachment on `v*` tags).
- `.sonarcloud.properties`: Added `SCHEMA_FINAL.sql,sql/**` to `sonar.exclusions` and removed unused `sonar.issue.ignore.multicriteria*` rules.

## Verification
- `bun install --frozen-lockfile --ignore-scripts`: exited 0 (`Checked 266 installs across 309 packages (no changes)`).
- `Bun.YAML.parse` on `.github/workflows/ios-release.yml`: parsed cleanly (`YAML OK, jobs: [ "build-ios-ipa" ]`).
- Inspected `.sonarcloud.properties` and `.github/workflows/ios-release.yml` to confirm all spec requirements are met.
