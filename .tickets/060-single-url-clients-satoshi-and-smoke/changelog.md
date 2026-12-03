# Changelog — 060 Single SERVER_URL Clients, Android Local CORS, Self-Hosted Satoshi & Smoke Script

## Files Changed
- `pkg/auth/http.go`: Added `https://localhost` and `http://localhost` to `DefaultDevCORSOrigins()`.
- `pkg/auth/auth_test.go`: Updated default origin count assertion (7) and added `https://localhost` and `http://localhost` CORS assertions.
- `app/app.go`: Added `resolveBackendURLs(serverURL, coreURL, realtimeURL, imageURL)` and wired `PALABRARIO_SERVER_URL` into `NewApp()`.
- `app/app_auth_test.go`: Added `TestResolveBackendURLs` covering defaults, `http://localhost:8080`, `https://palabrario.eastus.cloudapp.azure.com/`, and explicit overrides.
- `app/frontend/src/api/live/http/http.client.ts`: Added `SERVER_URL_STORAGE_KEY`, `getServerUrlOverride`, `setServerUrlOverride`, `clearServerUrlOverride`, `VITE_SERVER_URL` fallback, and `http(s)` -> `ws(s)` derivation.
- `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`: Added 3 unit tests for `setServerUrlOverride`, `clearServerUrlOverride`, and `VITE_SERVER_URL` fallback.
- `app/frontend/public/fonts/Satoshi-Variable.woff2`: Downloaded Satoshi Variable WOFF2 (42588 bytes, `wOF2` header).
- `app/frontend/src/assets/fonts.css`: Added `@font-face` for `'Satoshi'`.
- `app/frontend/src/main.ts`: Imported `./assets/fonts.css`.
- `app/frontend/uno.config.ts`: Replaced `presetWebFonts` with `theme.fontFamily.sans` (`Satoshi`), preserving all colors and shortcuts.
- `scripts/smoke.sh`: Added POSIX bash smoke test against Caddy gateway.
- `Taskfile.yml`: Added `smoke` task invoking `bash ./scripts/smoke.sh {{.CLI_ARGS}}`.

## Verification
- `cd pkg && go test -race -count=1 ./...` -> exit `0` (`ok palabrario/pkg/auth 14.684s`)
- `cd app && go test -race -count=1 ./...` -> exit `0` (`ok palabrario/app 3.735s`)
- `cd app/frontend && bun test` -> exit `0` (`12 pass, 0 fail`)
- `Satoshi-Variable.woff2` check -> `42588 bytes, Magic: wOF2`
- `cd app && wails3 task check` -> exit `0` (0 Fontshare network fetches during Vite build)
- `"C:\Program Files\Git\bin\bash.exe" -n scripts/smoke.sh` -> exit `0`
- `git log -n 1 --oneline` -> `834e878 docs(readme): rewrite README.md in plain technical prose (058)` (no unauthorized commits)
