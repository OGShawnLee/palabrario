# 052 Changelog — Polish Governance Media & Credentials

## Files Changed
- `core-service/internal/service/helpers.go`: Hardened `ValidateInternalMediaURL` with host allowlist (`localhost:8002`, `127.0.0.1:8002`, `image-service:8002`, `IMAGE_SERVICE_PUBLIC_URL`, `IMAGE_SERVICE_URL`), scheme/userinfo/whitespace/control-char/`//` checks, and English `VALIDATION_ERROR` messages.
- `core-service/internal/service/helpers_test.go`: Added table-driven `TestValidateInternalMediaURL` covering valid relative/internal/env hosts and invalid bypass/traversal/scheme/category cases.
- `app/frontend/src/views/SettingsView.vue`: Removed free-text credentials URL input (upload-only via `api.media.uploadImage("credentials", ...)`), tightened `isImageDataUrl` to `png|jpeg|webp`, and gated `<a>` links with `isSafeUploadedMediaUrl`.
- `app/frontend/src/components/admin/AdminEditorRequestsTab.vue`: Replaced `isSafeExternalUrl` with `isSafeUploadedMediaUrl` and `isSafeImageDataUrl`, rendering inline `<img>` previews without binding `data:` URLs to `<a :href>`.
- `app/frontend/src/components/editor/LexiconProposalForm.vue`: Added `MAX_IMAGE_BYTES` (5 MB) and `0`-byte pre-read guards in `handleImageUpload` before `file.arrayBuffer()`.

## Verification
- `cd core-service; go test -race -count=1 -v -run TestValidateInternalMediaURL ./internal/service/...` → exit code `0` (21/21 subtests passed).
- `cd app/frontend; bun test` → exit code `0` (9 pass, 0 fail).
- `cd app; wails3 task check` → exit code `0` (bindings, `vue-tsc --noEmit`, `vite build --mode production`, `go build .`).
- Static hygiene sweep (`flag_emoji`, `@bindings/palabrario/app/app`, `rounded--none`, `button-side-light`) → `0` matches.
- `git diff --name-only` & `git log -n 1 --oneline` → only scoped files (+ pre-existing `.github/workflows/ios-ipa.yml`, `.routing/PROGRESS.md`), HEAD unchanged at `51ca36d`.

## Proposals / Issues
- None.
