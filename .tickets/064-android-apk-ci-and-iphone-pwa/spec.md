# 064 — Spec: Android APK GitHub Actions CI & iPhone Home Screen PWA

- [x] `app/frontend/public/manifest.webmanifest` exists and parses cleanly as valid JSON with `display: "standalone"`, `background_color: "#FAFAFA"`, and `theme_color: "#000000"`.
- [x] `app/frontend/public/icon.svg` exists and `app/frontend/index.html` links `manifest.webmanifest`, `apple-touch-icon`, `apple-mobile-web-app-capable`, and `theme-color`.
- [x] `app/frontend/package.json` includes `@capacitor/android`, `app/frontend/android/` does not exist on disk, `.gitignore` ignores `app/frontend/android/`, and `bun install --frozen-lockfile` exits with code `0`.
- [x] `.github/workflows/mobile-release.yml` exists, parses cleanly as valid YAML (`Bun.YAML.parse`), targets `ubuntu-latest`, uses `VITE_SERVER_URL`, runs `cap add android` + `cap sync android` + `./gradlew assembleDebug`, and uploads `Palabrario.apk`.
- [x] `bun test` (in `app/frontend/`) and `wails3 task check` (in `app/`) both exit with code `0`.
- [x] `git log -n 1 --oneline` is unchanged (`c0c68ba`, no unauthorized commits) and `.tickets/064-android-apk-ci-and-iphone-pwa/changelog.md` exists (<= 35 lines).
