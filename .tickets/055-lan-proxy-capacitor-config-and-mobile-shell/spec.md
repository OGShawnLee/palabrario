# 055 — Spec: LAN Dev Proxy, Capacitor Config & Mobile Shell Polish

- [x] `vite.config.ts` proxies `/api`, `/ws`, and `/uploads` to local services and `bun run --cwd app/frontend dev:lan` starts Vite on `0.0.0.0:9245` using `HTTPAdapter` (`VITE_API_MODE=http`).
- [x] `App.vue` hides `WindowBar.vue` when `!isWailsRuntime()` and applies iOS safe-area insets cleanly without breaking desktop Wails layout.
- [x] `app/frontend/capacitor.config.ts` and `app/frontend/ios/` exist and `npx cap sync ios` succeeds cleanly.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/055-lan-proxy-capacitor-config-and-mobile-shell/changelog.md` exists and is populated.
