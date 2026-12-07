# Ticket 101 — Restore Unsigned iOS IPA Release Workflow (Option B) & Clean PL/SQL Exclusions

## Goal
1. Restore an unsigned iOS `.ipa` build & GitHub Release workflow as a dedicated `.github/workflows/ios-release.yml` (Option B), modernized to match `mobile-release.yml` (single `PUBLIC_BASE_URL`, zero committed `ios/` folder bloat, pinned SHAs, `--ignore-scripts`).
2. Add `@capacitor/ios` (`^7.0.1`) to `app/frontend/package.json` and update `bun.lock`.
3. Update `.sonarcloud.properties` to exclude `SCHEMA_FINAL.sql,sql/**` so SonarCloud's Oracle PL/SQL analyzer stops emitting 47 Oracle-only false positives (`plsql:S1192`, `plsql:VarcharUsageCheck`) on PostgreSQL files.

## Scope
ONLY modify or create:
- `app/frontend/package.json`
- `bun.lock`
- `.github/workflows/ios-release.yml` (new file)
- `.sonarcloud.properties`
- `.tickets/101-ios-release-workflow/changelog.md`

Do NOT modify any `.go`, `.ts`, or `.vue` files.

## Exact Requirements
1. **`app/frontend/package.json` & `bun.lock`:**
   - Add `"@capacitor/ios": "^7.0.1"` under `dependencies` alongside `"@capacitor/android": "^7.0.1"`.
   - Run `bun install --ignore-scripts` at workspace root to update `bun.lock` cleanly.
2. **`.github/workflows/ios-release.yml`:**
   - Triggers: `workflow_dispatch` (inputs: `server_url` string optional default `""`, `api_mode` choice `http`/`mock` default `http`) and `push: tags: ["v*"]`.
   - `permissions: contents: write`.
   - Job `build-ios-ipa`: `runs-on: macos-latest`, `environment: production`.
   - Steps (all SonarCloud-clean: pinned third-party SHAs, `--ignore-scripts`, `./node_modules/.bin/cap`):
     - `actions/checkout@v4`
     - `oven-sh/setup-bun@0c5077e51419868618aeaa5fe8019c62421857d6 # v2`
     - `actions/setup-node@v4` (`node-version: "22"`)
     - `bun install --frozen-lockfile --ignore-scripts`
     - Build frontend (`working-directory: app/frontend`) with `VITE_API_MODE: ${{ inputs.api_mode || 'http' }}` and `VITE_SERVER_URL: ${{ inputs.server_url || vars.PUBLIC_BASE_URL }}` (fail fast if `http` and `VITE_SERVER_URL` is empty).
     - Generate & sync iOS project (`working-directory: app/frontend`): `./node_modules/.bin/cap add ios && ./node_modules/.bin/cap sync ios`.
     - Archive unsigned iOS app (`working-directory: app/frontend`):
       `xcodebuild -workspace ios/App/App.xcworkspace -scheme App -configuration Release -sdk iphoneos -archivePath build/App.xcarchive archive CODE_SIGNING_IDENTITY="" CODE_SIGNING_REQUIRED=NO CODE_SIGNING_ALLOWED=NO`
       (Note: Capacitor 7 uses SPM or CocoaPods depending on template; check if `ios/App/App.xcworkspace` exists and fall back to `-project ios/App/App.xcodeproj` if no `.xcworkspace` exists so it works reliably under both CocoaPods and SPM!)
     - Package unsigned `Palabrario.ipa` (`rm -rf Payload Palabrario.ipa && mkdir -p Payload && cp -R build/App.xcarchive/Products/Applications/App.app Payload/App.app && zip -r Palabrario.ipa Payload`).
     - `actions/upload-artifact@v4` (`name: Palabrario-ios-ipa`, `path: app/frontend/Palabrario.ipa`, `if-no-files-found: error`).
     - On `startsWith(github.ref, 'refs/tags/v')`: `softprops/action-gh-release@3bb12739c298aeb8a4eeaf626c5b8d85266b0e65 # v2` attaching `app/frontend/Palabrario.ipa`.
3. **`.sonarcloud.properties`:**
   - Add `SCHEMA_FINAL.sql,sql/**` to `sonar.exclusions` (and remove unused `sonar.issue.ignore.multicriteria*` lines which SonarCloud Automatic Analysis ignores).
