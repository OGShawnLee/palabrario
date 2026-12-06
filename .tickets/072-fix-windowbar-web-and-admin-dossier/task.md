# Ticket 072 — Fix Web WindowBar Detection & Redesign `/admin` as Governance Dossier

## Context
Palabrario is live on Azure HTTPS. Two immediate UI regressions need to be fixed:
1. **macOS `WindowBar` renders in regular web browsers:** Importing `@wailsio/runtime` (transitively via `WindowBar.vue` → `@bindings/palabrario/app/app.js`) executes `window._wails = window._wails || {}` in browser preview mode, causing `isWailsRuntime()` in `app/frontend/src/api/config.ts` to return `true` on web/PWA/mobile.
2. **`/admin` (`AdminView.vue` and its 4 tabs) needs a visual overhaul:** The current stacked black pill buttons look rough. The user approved a Swiss-editorial **Governance Dossier** layout (desktop + mobile Figma mockups).

Inspect both approved mockup images before implementing:
- Desktop mockup: `C:\Users\OGSha\.t3\userdata\attachments\30e388cd-031d-4c8e-b69e-40657ae6fb99-346398a0-4301-4676-a507-52e1d8e6c829.png`
- Mobile mockup: `C:\Users\OGSha\.t3\userdata\attachments\30e388cd-031d-4c8e-b69e-40657ae6fb99-23123a4a-f9f6-473d-982f-5726ddfbb129.png`

## Scope
### Allowed files
- `app/frontend/src/api/config.ts`
- `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`
- `app/frontend/src/views/AdminView.vue`
- `app/frontend/src/components/admin/AdminReportsTab.vue`
- `app/frontend/src/components/admin/AdminEditorRequestsTab.vue`
- `app/frontend/src/components/admin/AdminUsersTab.vue`
- `app/frontend/src/components/admin/AdminTicketsTab.vue`
- `.tickets/072-fix-windowbar-web-and-admin-dossier/changelog.md`

### Out of scope
- Do NOT edit `app/frontend/uno.config.ts`, `core-service/`, `app/app.go`, or `e2e/e2e_test.go`.
- Do NOT add new npm/bun packages or non-monochrome colors.

## Requirements

### 1. Fix `isWailsRuntime()` in `app/frontend/src/api/config.ts`
- Match `@wailsio/runtime/dist/system.js`'s real native WebView bridge detection instead of checking bare `w.wails !== undefined || w._wails !== undefined`:
  - Return `true` only when at least one real Wails native bridge marker is present:
    - `typeof w.chrome?.webview?.postMessage === "function"` (Windows WebView2)
    - `typeof w.webkit?.messageHandlers?.external?.postMessage === "function"` (macOS/Linux WKWebView)
    - `typeof w.wails?.invoke === "function"` (Wails native invoke bridge)
    - `typeof w._wails?.environment?.OS === "string"` (Wails native injected runtime environment)
- In `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`:
  - Update existing `resolveAdapterKind()` tests to use a real Wails signal (e.g., `window.wails = { invoke: () => {} }`).
  - Add a dedicated test verifying that browser stubs (`window._wails = {}` and `window.wails = {}` without `invoke`) return `isWailsRuntime() === false` and `resolveAdapterKind() === "http"`, whereas `window._wails = { environment: { OS: "windows" } }` or `window.chrome = { webview: { postMessage: () => {} } }` return `isWailsRuntime() === true` and `resolveAdapterKind() === "wails"`.

### 2. Redesign `/admin` as Governance Dossier
Follow `.routing/DESIGN.md` strictly (monochrome `#FAFAFA`/`#FFFFFF`/`#F5F5F5`/`#000000`/`#E5E5E5`, `rounded-none` everywhere, Sentence case labels—no `uppercase` CSS transforms on eyebrows/labels, zero `flag_emoji` or raw dialect codes).

#### `AdminView.vue`
- **Desktop (`lg:`):** Two-column layout (`lg:grid lg:grid-cols-[220px_1fr] lg:gap-10 items-start`) inside `max-w-6xl mx-auto px-4 pt-6 pb-20`:
  - **Left Rail (`hidden lg:flex flex-col`):**
    - Eyebrow: `Governance index`
    - Numbered vertical `role="tablist"` (`01 Reports`, `02 Editor Requests`, `03 Users & Access`, `04 Invitation Tickets`) with `role="tab"` and `:aria-selected`.
    - Active tab: `#FFFFFF` background, `2px` solid `#000000` left border (`border-l-2 border-main`), bold `#000000` text, hairline bottom divider. Inactive tabs: muted `#525252`, hover `#000000`.
    - Bottom rail caption: `Palabrario / Admin Console` and `Editorial governance` (keeps `"Admin Console"` visible in the DOM for `TestE2E_AdminOrRoleGuard`).
  - **Mobile (`lg:hidden`):**
    - Horizontally scrollable numbered tab bar (`overflow-x-auto flex gap-6 border-b border-light pb-0`) with quiet numeral (`01`..`04`) stacked above the tab label, and a `2px` solid `#000000` bottom indicator on the active tab.
    - Also render a subtle mobile caption containing `Admin Console` so `"Admin Console"` is always present at any viewport.
- **Dossier Header (above active tab):**
  - Top row: active section eyebrow (`01 / Reports`, `02 / Editor Requests`, `03 / Users & Access`, `04 / Invitation Tickets`) on the left, section subtitle (`Content moderation`, `Editor promotion review`, `Role & access directory`, `Institutional invitations`) on the right.
  - Main row: `<h1>` `Governance Dossier` (`text-4xl sm:text-5xl font-black tracking-tight text-main leading-tight`) on the left, large quiet tabular numeral (`01`–`04`, `text-4xl sm:text-5xl font-bold text-dull tabular-nums`) on the right.

#### All 4 Admin Tabs (`AdminReportsTab.vue`, `AdminEditorRequestsTab.vue`, `AdminUsersTab.vue`, `AdminTicketsTab.vue`)
- Replace stacked black box filter pills with a **hairline underline filter bar** (`border-b border-light flex flex-wrap gap-6`, active filter bold `#000000` with `border-b-2 border-main -mb-px pb-2.5`, inactive `#737373` hover `#000000`).
- Render content inside crisp `#FFFFFF` hairline-ruled dossier sheets (`bg-white border border-light rounded-none`) with generous padding (`p-6 sm:p-8`) and hairline internal dividers (`border-t border-light`).
- Preserve **100% of existing API calls, DTO fields, security checks (`isSafeUploadedMediaUrl`, `isSafeImageDataUrl`, `LAST_ADMIN_PROTECTED`), modals, loading/empty/error/notice states**:
  - **`AdminEditorRequestsTab.vue`:** Match the approved Governance Dossier card closely:
    - Sheet header: small label `Request / Editor promotion`, applicant display name/email/institution, right-aligned monochrome status pill (`Pending review` / `Approved` / `Rejected`).
    - Two-column desktop / stacked mobile body separated by hairline rules: left column `01 / Pedagogical justification` (full justification text); right column `02 / Academic credential` (safe preview image if `isSafeUploadedMediaUrl`/`isSafeImageDataUrl`, plus `View Credential` external link).
    - Pending cards include `03 / Review` notes input (optional) and a clean footer action bar (`Reject Request` outline button + `Approve Editor` solid black button) wired to `api.governance.resolveEditorRequest` (keep inline or dialog confirmation clean and error-safe).
  - **`AdminReportsTab.vue`:** Dossier sheet cards with target type + reason + status pill in header, `01 / Report details` body, metadata footer, and `Resolve Report` button opening the existing `AppDialog`.
  - **`AdminUsersTab.vue`:** Search input + underline role filter, hairline-ruled user rows inside a `#FFFFFF` dossier sheet, showing identity, region name (never `flag_emoji` or raw codes), role `<select>`, and `Suspend`/`Reactivate` button.
  - **`AdminTicketsTab.vue`:** Underline filter (`Active` / `All`) + right-aligned `Issue Ticket` black button, hairline-ruled ticket rows inside a `#FFFFFF` dossier sheet with monospace code + copy button, role, institution, uses (`uses / max_uses`), expiry, and `Revoke` button.

## Deliverables
- Updated files in scope.
- `.tickets/072-fix-windowbar-web-and-admin-dossier/changelog.md` summarizing changes and verification output.
