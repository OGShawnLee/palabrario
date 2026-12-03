# 056 — GitHub Actions Unsigned iOS `.ipa` Workflow & Verification Gate

| Field | Value |
| :--- | :--- |
| **ID** | 056 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Build & QA Engineer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 4 of 4 for the Capacitor, LAN & iOS suite (`053`–`056`; depends on `053`–`055`). Implements **Option A**: a GitHub Actions `macos-latest` workflow that builds `HTTPAdapter`, syncs Capacitor iOS, archives an **unsigned** `Palabrario.ipa` (`CODE_SIGNING_ALLOWED=NO`) for Sideloadly / AltStore / SideStore installation on iPhone without needing a local Mac or paid Apple Developer account, plus automated tests for `HTTPAdapter`.

## Scope

May create or edit:
- `.github/workflows/ios-ipa.yml` (create: `workflow_dispatch` with optional `VITE_CORE_API_URL`, `VITE_REALTIME_WS_URL`, `VITE_IMAGE_API_URL` inputs + artifact upload of `Palabrario.ipa`)
- `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts` (create: unit tests for `resolveAdapterKind`, `HTTPAdapter` single-flight `401` refresh, `auth:expired` eviction, `404 -> null` mapping, `403`/`409` error preservation, and `multipart` upload)
- `README.md` or `app/frontend/README-IOS.md` (optional short install notes for LAN dev + Sideloadly/SideStore `.ipa` install)
- `.tickets/056-github-actions-ios-ipa-and-tests/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [.tickets/053-build-http-adapter-core-and-auth/changelog.md](../053-build-http-adapter-core-and-auth/changelog.md)
- [.tickets/054-complete-http-adapter-domain-modules/changelog.md](../054-complete-http-adapter-domain-modules/changelog.md)
- [.tickets/055-lan-proxy-capacitor-config-and-mobile-shell/changelog.md](../055-lan-proxy-capacitor-config-and-mobile-shell/changelog.md)

## Task

1. **Add `.github/workflows/ios-ipa.yml` (Option A — Unsigned `.ipa`):**
   - Trigger via `workflow_dispatch` accepting optional string inputs (`core_api_url`, `realtime_ws_url`, `image_api_url`) so the user can target either a LAN IP (`http://192.168.x.y:8000`) or hosted HTTPS endpoints at build time (`VITE_API_MODE=http`).
   - Run on `macos-latest`: install Bun/Node, install `app/frontend` deps (`bun install`), build `dist/` (`bun run build`), run `bunx cap sync ios` (which installs CocoaPods for `@capacitor/preferences`), run `xcodebuild -workspace ios/App/App.xcworkspace -scheme App -configuration Release -sdk iphoneos -archivePath build/App.xcarchive archive CODE_SIGNING_IDENTITY="" CODE_SIGNING_REQUIRED=NO CODE_SIGNING_ALLOWED=NO`, package `Payload/App.app` into `Palabrario.ipa`, and upload `Palabrario.ipa` with `actions/upload-artifact@v4`.
   - Document in comments / `README-IOS.md` how to sideload `Palabrario.ipa` with Sideloadly or SideStore/AltStore and run `bun run dev:lan` for iPhone Safari LAN testing.
2. **Add `HTTPAdapter` Unit Tests:**
   - Test `resolveAdapterKind()` (`wails` / `http` / `mock`), single-flight `401` refresh across concurrent requests, `403 ACCOUNT_SUSPENDED` / failed-refresh `onSessionExpired` firing, `404 -> null` mapping, `APIError` message/code preservation, and `FormData` upload using `bun test`.
3. **Validation:**
   - Run `bun test` in `app/frontend/`, `wails3 task check` in `app/`, and validate YAML syntax of `.github/workflows/ios-ipa.yml`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `056` for GitHub Actions unsigned `.ipa` workflow and `HTTPAdapter` unit tests.
