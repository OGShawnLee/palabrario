# 064 — Change Log

## Files Changed
- Created `app/frontend/public/icon.svg`: monochrome Swiss-editorial `#000000` square icon with white `"P"` monogram (`viewBox="0 0 512 512"`).
- Created `app/frontend/public/manifest.webmanifest`: standalone PWA manifest (`background_color: "#FAFAFA"`, `theme_color: "#000000"`, `/icon.svg` and `/wails.png` icons).
- Updated `app/frontend/index.html`: linked `manifest.webmanifest`, `icon.svg`, `apple-touch-icon`, `theme-color`, and Apple/mobile web-app meta tags.
- Updated `app/frontend/package.json` and `bun.lock`: added `"@capacitor/android": "^7.0.1"`.
- Updated `.gitignore`: ignored `app/frontend/android/`.
- Created `.github/workflows/mobile-release.yml`: `ubuntu-latest` workflow for `workflow_dispatch` (`server_url`, `api_mode`) and `v*` tags to build and upload `Palabrario.apk`.

## Verification
- `bun -e "..."` (JSON.parse manifest + Bun.YAML.parse workflow + `android/` absent): exit `0`
- `bun install --frozen-lockfile`: exit `0`
- `bun test` (in `app/frontend/`): exit `0` (14 pass, 0 fail)
- `wails3 task check` (in `app/`): exit `0`
- `git log -n 1 --oneline`: `c0c68ba` (unchanged, no commits made)
