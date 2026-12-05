# 070 — Fix CI `smoke.sh` `"token"` Field & Linux Wails GTK4/WebKitGTK Deps

| Field | Value |
| :--- | :--- |
| **ID** | `070` |
| **Status** | `completed` |
| **Model** | `gemini-4-hydrogen` (`medium` thinking — warm reuse from Ticket `069`) |
| **Role** | CI & DevOps Fix Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope
May create or edit:
- `scripts/smoke.sh` (fix `"access_token"` $\to$ `"token"` to match `pkg/models/auth.go:25`)
- `.github/workflows/ci.yml` (install `libgtk-4-dev libwebkitgtk-6.0-dev` on `ubuntu-latest` before `go test -race` in `app/` inside `frontend-and-bff`)
- `.tickets/070-fix-ci-smoke-token-and-linux-wails-deps/changelog.md` (create)

Must not touch:
- Any other file; no Go application code, no `app/frontend/`.
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)
- [pkg/models/auth.go](../../pkg/models/auth.go#L24-L28) (`AuthResponse.Token` serializes as `json:"token"`)
- [scripts/smoke.sh](../../scripts/smoke.sh#L36-L52)
- [.github/workflows/ci.yml](../../.github/workflows/ci.yml#L53-L80)

## Task
1. In `scripts/smoke.sh`:
   - Change line 41 sed pattern from `.*"access_token"[[:space:]]*:[[:space:]]*"\([^"]*\)".*` to `.*"token"[[:space:]]*:[[:space:]]*"\([^"]*\)".*`.
   - Update lines 43 and 46 log messages from `access_token` to `token`.
   - Verify syntax with `"C:\Program Files\Git\bin\bash.exe" -n scripts/smoke.sh` and test extraction with a quick inline JSON sample `{"token":"abc.def.ghi","refresh_token":"xyz"}` via Git Bash to prove `"token"` matches `"abc.def.ghi"` (and NOT `refresh_token`).
2. In `.github/workflows/ci.yml` (`frontend-and-bff` job):
   - Add a step right before `Run BFF Go tests`:
     ```yaml
     - name: Install Wails v3 Linux system dependencies
       run: sudo apt-get update && sudo apt-get install -y pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
     ```
   - Validate `.github/workflows/ci.yml` with `Bun.YAML.parse`.

## Pitfalls & Non-Goals
- Be careful with regex greediness in `sed`! In `{"token":"abc","refresh_token":"xyz"}`, `.*"token"` would match `refresh_token` if `"refresh_token"` wasn't prefixed with `refresh_` — wait: `"refresh_token"` ends with `token"`, NOT `"token"` (because of the leading quote `"` before `token`!). Still, test `{"token":"abc.def.ghi","refresh_token":"xyz"}` explicitly in Git Bash to be 100% certain `TOKEN` equals `abc.def.ghi`.

## Verification
All executable checks in [spec.md](spec.md) must pass.

## Change log
Write `.tickets/070-fix-ci-smoke-token-and-linux-wails-deps/changelog.md` (max ~25 lines).
