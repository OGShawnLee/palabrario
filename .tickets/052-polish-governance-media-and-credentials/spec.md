# 052 — Spec: Harden RN12 Media Validation, Upload-Only Credentials & Safe Previews

- [x] `go test -race -count=1 -v -run TestValidateInternalMediaURL ./internal/service/...` (in `core-service/`) exits with code `0` and proves host-bypass (`https://evil.com/uploads/...`, `//evil.com/uploads/...`), `user@host`, traversal, `javascript:`, `data:`, and bad categories fail with `ErrValidation`, while relative `/uploads/...`, default `:8002` hosts, and `IMAGE_SERVICE_PUBLIC_URL` pass.
- [x] `core-service/internal/service/helpers.go` contains `0` Spanish error strings in `ValidateInternalMediaURL` (uses English `VALIDATION_ERROR`).
- [x] `app/frontend/src/views/SettingsView.vue` contains no `type="url"` / `placeholder="https://..."` credentials text input; credentials are upload-only via `api.media.uploadImage("credentials", ...)`.
- [x] Both `SettingsView.vue` and `AdminEditorRequestsTab.vue` enforce strict `^data:image/(png|jpeg|webp);base64,` matching (rejecting `data:image/svg+xml`) and never bind a `data:` URL to `<a :href>`.
- [x] `app/frontend/src/components/editor/LexiconProposalForm.vue` checks `file.size === 0` and `file.size > 5 * 1024 * 1024` (resetting `input.value = ""`) **before** calling `file.arrayBuffer()`.
- [x] `wails3 task check` (in `app/`) exits with code `0`.
- [x] `bun test` (in `app/frontend/`) exits with code `0`.
- [x] Static hygiene sweep in modified Vue files returns `0` matches for `flag_emoji`, `@bindings/palabrario/app/app`, `rounded--none`, or `button-side-light`.
- [x] `git diff --name-only` (excluding pre-existing `.github/workflows/ios-ipa.yml`) contains only files listed in `task.md` `Scope`, and `git log -n 1 --oneline` is unchanged (`51ca36d`, no unauthorized commits).
- [x] `.tickets/052-polish-governance-media-and-credentials/changelog.md` exists, is concise (<= 45 lines), and records commands + exit codes.
