# 056 — Spec: GitHub Actions Unsigned iOS `.ipa` Workflow & Verification Gate

- [x] `.github/workflows/ios-ipa.yml` is valid YAML configured for `macos-latest`, `VITE_API_MODE=http`, `npx cap sync ios`, unsigned `xcodebuild` archive, and `Palabrario.ipa` artifact upload.
- [x] `HTTPAdapter` unit tests pass via `bun test` covering `config.ts`, single-flight `401` refresh, `onSessionExpired`, `404 -> null`, `403`/`409` preservation, and media upload.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/056-github-actions-ios-ipa-and-tests/changelog.md` exists and is populated.
