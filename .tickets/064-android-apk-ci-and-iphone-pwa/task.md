# 064 — Phase 2B: Android APK GitHub Actions CI & iPhone Home Screen PWA

| Field | Value |
| :--- | :--- |
| **ID** | `064` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Mobile & Release Engineer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- Create: `app/frontend/public/manifest.webmanifest`, `app/frontend/public/icon.svg`, `.github/workflows/mobile-release.yml`, `.tickets/064-android-apk-ci-and-iphone-pwa/changelog.md`
- Edit: `app/frontend/index.html`, `app/frontend/package.json`, `bun.lock` (via `bun install`), `.gitignore` (ensure `app/frontend/android/` stays untracked since CI generates it cleanly on demand)

Must not touch:
- `app/frontend/src/`, `app/frontend/uno.config.ts`, Go backend, `docker-compose.yml`, `.routing/`, `.agents/`, `MOCK-ENTRY.md`
- **Do not commit or leave a generated `app/frontend/android/` directory on disk.**
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [app/frontend/index.html](../../app/frontend/index.html)
- [app/frontend/package.json](../../app/frontend/package.json)
- [app/frontend/capacitor.config.ts](../../app/frontend/capacitor.config.ts)
- [.gitignore](../../.gitignore)
- [.routing/DESIGN.md](../../.routing/DESIGN.md)

## Task

1. **Add iPhone / Web Installable PWA Manifest & Monochrome Icon (`app/frontend/`):**
   - Create `app/frontend/public/icon.svg`: crisp monochrome Swiss-editorial square (`#000000` background, sharp 90-degree corners, bold white `"P"` monogram, `viewBox="0 0 512 512"`).
   - Create `app/frontend/public/manifest.webmanifest` (valid JSON):
     - `"name": "Palabrario"`, `"short_name": "Palabrario"`, `"description": "Pan-Hispanic Spanish dialectal dictionary, Studio, and Arena"`, `"start_url": "/"`, `"display": "standalone"`, `"background_color": "#FAFAFA"`, `"theme_color": "#000000"`, `"icons"` referencing `/icon.svg` (`image/svg+xml`, `any`) and `/wails.png` (`image/png`, `512x512`).
   - Update `app/frontend/index.html`:
     - Keep `viewport-fit=cover` and `<body class="bg-ground text-side font-sans antialiased min-h-screen">`.
     - Add `<link rel="manifest" href="/manifest.webmanifest"/>`, `<link rel="icon" type="image/svg+xml" href="/icon.svg"/>`, `<link rel="apple-touch-icon" href="/wails.png"/>`, `<meta name="theme-color" content="#000000"/>`, `<meta name="mobile-web-app-capable" content="yes"/>`, `<meta name="apple-mobile-web-app-capable" content="yes"/>`, `<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent"/>`, `<meta name="apple-mobile-web-app-title" content="Palabrario"/>`.

2. **Add `@capacitor/android` Dependency (Minimal — No Committed `android/` Folder):**
   - Add `"@capacitor/android": "^7.0.1"` to `app/frontend/package.json` dependencies and run `bun install` at repo root to update `bun.lock`.
   - Add `app/frontend/android/` to root `.gitignore` so local experimental Android builds never bloat Git.

3. **Create `.github/workflows/mobile-release.yml` (`ubuntu-latest`, Zero-Bloat On-Demand Android APK):**
   - Triggers:
     - `workflow_dispatch` with optional inputs:
       - `server_url` (string, default `""`, description: `"Backend HTTPS/HTTP URL (defaults to APP_URL secret)"`)
       - `api_mode` (choice: `["http", "mock"]`, default `"http"`)
     - `push` on `tags: ["v*"]`
   - Single job `build-android-apk` on `ubuntu-latest`:
     1. `actions/checkout@v4`
     2. `oven-sh/setup-bun@v2`
     3. `actions/setup-node@v4` (`node-version: "22"`, required by `@capacitor/cli`)
     4. `actions/setup-java@v4` (`distribution: "temurin"`, `java-version: "21"`)
     5. `bun install --frozen-lockfile`
     6. Build frontend (`working-directory: app/frontend`) with:
        - `VITE_API_MODE: ${{ inputs.api_mode || 'http' }}`
        - `VITE_SERVER_URL: ${{ inputs.server_url || secrets.APP_URL }}`
        - `run: bun run build`
     7. Generate & sync Android project (`working-directory: app/frontend`):
        - `bunx cap add android`
        - Enable `android:usesCleartextTraffic="true"` on `<application` in `android/app/src/main/AndroidManifest.xml` (so optional LAN HTTP testing also works alongside Azure HTTPS)
        - `bunx cap sync android`
     8. Build APK (`working-directory: app/frontend/android`):
        - `chmod +x gradlew && ./gradlew assembleDebug`
        - Copy `app/build/outputs/apk/debug/app-debug.apk` to `../Palabrario.apk`
     9. Upload artifact via `actions/upload-artifact@v4`: `name: Palabrario-android-apk`, `path: app/frontend/Palabrario.apk`, `if-no-files-found: error`.

## Pitfalls & Non-Goals
- **Do not run `bunx cap add android` locally** (or if tested, delete `app/frontend/android/` before finishing — never leave it in the workspace).
- **Keep `manifest.webmanifest` valid strict JSON** (`JSON.parse` must succeed).
- **Do not run `git commit`, `git push`, or `git merge`.**

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/064-android-apk-ci-and-iphone-pwa/changelog.md` (max 30 lines):
- **Files Changed:** concise list.
- **Verification:** exact commands + exit codes.
