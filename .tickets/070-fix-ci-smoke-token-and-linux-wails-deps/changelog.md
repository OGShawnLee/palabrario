# 070 Changelog — Fix CI `smoke.sh` `"token"` Field & Linux Wails GTK4/WebKitGTK Deps

## Files Changed
- `scripts/smoke.sh`: Changed `sed` extraction pattern and log messages from `"access_token"` to `"token"` to match `AuthResponse.Token` (`json:"token"`).
- `.github/workflows/ci.yml`: Added `pkg-config libgtk-4-dev libwebkitgtk-6.0-dev` installation step in `frontend-and-bff` before `Run BFF Go tests`.

## Verification
- `"C:\Program Files\Git\bin\bash.exe" -n scripts/smoke.sh`: exit `0`.
- Inline `sed` extraction on `{"token":"abc.def.ghi","refresh_token":"xyz"}` in Git Bash: exit `0` (`TOKEN=abc.def.ghi`), `0` occurrences of `access_token` in `scripts/smoke.sh`.
- `Bun.YAML.parse` on `.github/workflows/ci.yml`: exit `0` (`[ "backend", "frontend-and-bff", "fullstack-e2e", "e2e" ]`).
- `git log -n 1 --oneline`: `f34fc43` (unchanged).
