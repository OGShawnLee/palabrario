# 070 — Acceptance Spec

- [x] `"C:\Program Files\Git\bin\bash.exe" -n scripts/smoke.sh` exits `0`.
- [x] `scripts/smoke.sh` has `0` occurrences of `access_token` and extracts `abc.def.ghi` cleanly from `{"token":"abc.def.ghi","refresh_token":"xyz"}`.
- [x] `.github/workflows/ci.yml` installs `libgtk-4-dev` and `libwebkitgtk-6.0-dev` in `frontend-and-bff` before `Run BFF Go tests` and passes `Bun.YAML.parse` with exit `0`.
- [x] `git log -n 1 --oneline` HEAD is unchanged (`f34fc43`) and `.tickets/070-fix-ci-smoke-token-and-linux-wails-deps/changelog.md` exists.
