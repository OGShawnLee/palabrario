# 055 — LAN Dev Proxy, Capacitor Config & Mobile Shell Polish

| Field | Value |
| :--- | :--- |
| **ID** | 055 |
| **Status** | completed |
| **Model** | Gemini 4 Hydrogen, `thinking_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

> **Specification Note:**
> Ticket 3 of 4 for the Capacitor, LAN & iOS suite (`053`–`056`; depends on `053` and `054`). Adds Vite LAN dev proxy (`dev:lan` binding `0.0.0.0:9245` with `/api`, `/ws`, `/uploads` forwarding to Vagrant `:8000`/`:8001`/`:8002`), hides Wails-only `WindowBar.vue` on web/Capacitor runtimes, adds iOS safe-area CSS (`env(safe-area-inset-*)`), installs `@capacitor/ios`, and initializes `capacitor.config.ts` + `ios/`.

## Scope

May create or edit:
- `app/frontend/vite.config.ts` (add `/api`, `/ws`, `/uploads` dev proxy to `127.0.0.1:8000`/`:8001`/`:8002` + optional LAN host env toggle `VITE_DEV_HOST`)
- `app/frontend/package.json` (add `"dev:lan": "vite --host 0.0.0.0"` script and `@capacitor/ios` dependency aligned with `@capacitor/core` `^7.0.1`)
- `app/frontend/capacitor.config.ts` (create: `appId: "app.palabrario.mobile"`, `appName: "Palabrario"`, `webDir: "dist"`)
- `app/frontend/ios/` (generated via `npx cap add ios` + `npx cap sync ios`)
- `app/frontend/src/App.vue` (render `<WindowBar />` only when `isWailsRuntime()` is true; apply `pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]` safe-area classes outside Wails)
- `app/frontend/src/components/TopBar.vue`, `app/frontend/src/layouts/AppLayout.vue`, `app/frontend/src/layouts/AuthLayout.vue` (verify safe-area / iPhone viewport spacing if needed)
- `.tickets/055-lan-proxy-capacitor-config-and-mobile-shell/changelog.md` (create)

Must not touch:
- `core-service/`, `realtime-service/`, `image-service/`, `pkg/`, `app/*.go`
- **No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs

- [app/frontend/vite.config.ts](../../app/frontend/vite.config.ts), [app/frontend/package.json](../../app/frontend/package.json)
- [app/frontend/src/App.vue](../../app/frontend/src/App.vue), [app/frontend/index.html](../../app/frontend/index.html)
- [app/frontend/src/api/config.ts](../../app/frontend/src/api/config.ts) (`isWailsRuntime()`)

## Task

1. **Vite LAN Dev Mode & Proxy:**
   - Configure `server.proxy` in `vite.config.ts`:
     - `"/api"` -> `http://127.0.0.1:8000` (`changeOrigin: true`)
     - `"/uploads"` -> `http://127.0.0.1:8002` (`changeOrigin: true`)
     - `"/ws"` -> `ws://127.0.0.1:8001` (`ws: true`, `changeOrigin: true`)
   - Add `"dev:lan": "VITE_API_MODE=http vite --host 0.0.0.0"` (using `cross-env` or Vite `--mode lan` / `.env.lan` so it works cleanly on Windows PowerShell/cmd without bash-only env syntax!). Recommend `.env.lan` (`VITE_API_MODE=http`) + `"dev:lan": "vite --host 0.0.0.0 --mode lan"`!
2. **Runtime WindowBar Guard & iOS Safe-Area Polish:**
   - Guard `<WindowBar v-if="showWindowBar" />` in `App.vue` (`isWailsRuntime()`), so Safari LAN & iOS Capacitor do not show desktop macOS close/minimize/maximize buttons.
   - Ensure safe-area padding (`env(safe-area-inset-top)`, `env(safe-area-inset-bottom)`) works cleanly on iPhone notch/Dynamic Island without affecting desktop Wails layout.
3. **Capacitor iOS Initialization:**
   - Install `@capacitor/ios@^7.0.1` in `app/frontend/`, add `capacitor.config.ts`, run `bun run build`, and run `npx cap add ios` + `npx cap sync ios`.
4. **Validation:**
   - Run `wails3 task check` (from `app/`) and confirm exit code `0`.

## Verification

All checks in [spec.md](spec.md) must pass.

## Change log

- Created draft ticket `055` for Vite LAN proxy, mobile shell safe-area polish, and Capacitor iOS scaffolding.
