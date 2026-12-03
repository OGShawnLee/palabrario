# 052 — Harden RN12 Media Validation, Upload-Only Credentials & Safe Previews

| Field | Value |
| :--- | :--- |
| **ID** | `052` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Full-Stack Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create or edit:
- `core-service/internal/service/helpers.go` (harden `ValidateInternalMediaURL` host check + English `VALIDATION_ERROR` messages)
- `core-service/internal/service/helpers_test.go` (create: table-driven unit tests for `ValidateInternalMediaURL`)
- `app/frontend/src/views/SettingsView.vue` (upload-only credentials flow + strict `png|jpeg|webp` data-URL preview)
- `app/frontend/src/components/admin/AdminEditorRequestsTab.vue` (safe `<img>` preview for `/uploads/credentials/...` and strict mock `data:image/(png|jpeg|webp);base64,` uploads)
- `app/frontend/src/components/editor/LexiconProposalForm.vue` (pre-read `0` / `> 5 MB` guard before `file.arrayBuffer()`)
- `.tickets/052-polish-governance-media-and-credentials/changelog.md` (create)

Must not touch:
- Any file outside the list above (including `app/frontend/uno.config.ts`, `SCHEMA_FINAL.sql`, `image-service/`, `realtime-service/`, `app/*.go`, `.routing/`, `.github/`).
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [core-service/internal/service/helpers.go](../../core-service/internal/service/helpers.go#L69-L117) (`ValidateInternalMediaURL`)
- [core-service/internal/service/governance_service.go](../../core-service/internal/service/governance_service.go#L50-L96) (`CreateEditorRequest`)
- [core-service/internal/service/service_test.go](../../core-service/internal/service/service_test.go#L470-L520) (existing `RN12` assertions)
- [app/frontend/src/views/SettingsView.vue](../../app/frontend/src/views/SettingsView.vue#L289-L395) and [SettingsView.vue#L800-L935](../../app/frontend/src/views/SettingsView.vue#L800-L935)
- [app/frontend/src/components/admin/AdminEditorRequestsTab.vue](../../app/frontend/src/components/admin/AdminEditorRequestsTab.vue#L58-L63) and [AdminEditorRequestsTab.vue#L195-L220](../../app/frontend/src/components/admin/AdminEditorRequestsTab.vue#L195-L220)
- [app/frontend/src/components/editor/LexiconProposalForm.vue](../../app/frontend/src/components/editor/LexiconProposalForm.vue#L160-L193)
- [.routing/DESIGN.md](../../.routing/DESIGN.md) (monochrome tokens & shortcuts)

## Task

1. **Harden `ValidateInternalMediaURL` (`core-service/internal/service/helpers.go`):**
   - Preserve optional behavior (`nil` or whitespace-only string returns `nil`).
   - Reject any URL containing `javascript:`, `data:`, `..`, control characters, whitespace inside the URL, or scheme-relative prefix `//`.
   - When `parsed.Scheme == "" && parsed.Host == ""`: allow only relative paths starting with `/uploads/{category}/{filename}` where `{category}` is in `{avatar, avatars, credentials, word, sense}` and `{filename}` is non-empty.
   - When `parsed.Scheme != "" || parsed.Host != ""`: require `parsed.Scheme` to be `"http"` or `"https"`, require `parsed.User == nil`, and require `strings.ToLower(parsed.Host)` to match an allowed host:
     - Default local dev hosts: `"localhost:8002"`, `"127.0.0.1:8002"`, `"image-service:8002"`.
     - Plus the parsed host of `os.Getenv("IMAGE_SERVICE_PUBLIC_URL")` and `os.Getenv("IMAGE_SERVICE_URL")` when non-empty.
   - Also validate the cleaned path `/uploads/{category}/{filename}` for absolute URLs.
   - Return English errors using `NewDomainErrorWithCode(ErrValidation, "VALIDATION_ERROR", ...)` (preserving `errors.Is(err, ErrValidation)`).

2. **Add Unit Tests (`core-service/internal/service/helpers_test.go`):**
   - Write table-driven `TestValidateInternalMediaURL` (no DB required) covering:
     - Valid: `nil`, `""`, `"/uploads/credentials/doc.webp"`, `"http://localhost:8002/uploads/credentials/doc.png"`, `"http://127.0.0.1:8002/uploads/avatars/a.webp"`, `"http://image-service:8002/uploads/word/w.webp"`, and a custom host configured via `t.Setenv("IMAGE_SERVICE_PUBLIC_URL", "https://img.palabrario.app")`.
     - Invalid (`errors.Is(err, ErrValidation)`): `"https://evil.com/uploads/credentials/nsfw.jpg"`, `"//evil.com/uploads/credentials/nsfw.jpg"`, `"https://orcid.org/0000-0001-2345-6789"`, `"http://user@localhost:8002/uploads/credentials/doc.png"`, `"http://localhost:8002/uploads/../secret.env"`, `"javascript:alert(1)"`, `"data:image/png;base64,AAAA"`, `"/uploads/unknown/a.png"`, `"/uploads/credentials/"`.

3. **Make Credentials Upload-Only & Tighten Data-URL Check (`app/frontend/src/views/SettingsView.vue`):**
   - Remove the free-text `<input id="editor-credentials-url" type="url" ...>` so learners can **only** attach credentials by uploading an image through `api.media.uploadImage("credentials", ...)` (ensuring every image passes `image-service` `RN12` NSFW/EXIF/WebP filtering).
   - Update the section label/hint in English (e.g., label `"Academic credentials image (optional)"`, hint `"Upload a clear image of your faculty ID, diploma, or institutional credentials (JPG, PNG, or WebP, max 5 MB)."`).
   - Keep the upload button (`"Upload Credentials Image"` / `"Replace Credentials Image"` when `applicationForm.credentials_url` is set), `"Clear"` button, `role="alert"` error banner for `credentialsError`, and inline `<img>` preview for both uploaded internal media URLs (`/uploads/...` or `http(s)://.../uploads/...`) and strict mock data URLs.
   - Tighten `isImageDataUrl` from `startsWith("data:image/")` to strict `/^data:image\/(png|jpeg|webp);base64,[a-z0-9+/=]+$/i` (blocking `data:image/svg+xml`).
   - In the submitted applications list, render `<img>` previews safely for both uploaded internal media URLs and strict mock image data URLs; render `"View credentials"` `<a :href>` only for uploaded http(s)/relative `/uploads/` URLs, never for `data:` URLs.

4. **Safe Credentials Previews in Admin Console (`app/frontend/src/components/admin/AdminEditorRequestsTab.vue`):**
   - Add `isSafeUploadedMediaUrl(url)` (allows relative `/uploads/...` or `http(s)://.../uploads/...`, rejecting `..`, `javascript:`, `data:`) and `isSafeImageDataUrl(url)` (strict `/^data:image\/(png|jpeg|webp);base64,[a-z0-9+/=]+$/i`).
   - When `isSafeUploadedMediaUrl(req.credentials_url)` is true: render an inline `<img>` thumbnail (`max-h-28 w-auto border border-light object-cover`) alongside the `"View credentials"` external link (`target="_blank" rel="noopener noreferrer"`).
   - When `isSafeImageDataUrl(req.credentials_url)` is true: render **only** the `<img>` thumbnail preview (`max-h-28 w-auto border border-light object-cover`) — never pass `data:` URLs into `<a :href>`.

5. **Pre-Read 5 MB File Size Guard (`app/frontend/src/components/editor/LexiconProposalForm.vue`):**
   - Add `const MAX_IMAGE_BYTES = 5 * 1024 * 1024`.
   - In `handleImageUpload`, validate `file.size === 0` (`"Selected image is empty."`) and `file.size > MAX_IMAGE_BYTES` (`"Image must be 5 MB or smaller."`) **before** setting `isUploadingWordImage` / `isUploadingSenseImage` to `true` or calling `file.arrayBuffer()`.
   - On early return, set `mediaError.value` and reset `input.value = ""`.

## Pitfalls & Non-Goals
- **Do not allow external `https://` URLs** in `ValidateInternalMediaURL` — every user-submitted image must flow through `image-service` so `RN12` NSFW filtering and EXIF stripping are never bypassed.
- **Do not break existing Go tests** that use `http://localhost:8002/uploads/...` (`governance_reports_test.go`, `service_test.go`).
- **Never allow `data:image/svg+xml`** and **never bind any `data:` URL to `<a :href>`** (XSS risk).
- **Keep monochrome `DESIGN.md` styling:** `rounded-none`, `border-light`, `button-side button--small`, English UI copy, zero emojis/flags.
- **Do not touch `uno.config.ts`** or any files outside `Scope`.

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/052-polish-governance-media-and-credentials/changelog.md` (max 40 lines):
- **Files Changed:** path + 1-line summary per file.
- **Verification:** exact command + exit code + 1-line summary (do not paste full Vite asset listings).
- **Proposals / Issues:** any blockers or follow-ups.
