# Ticket 072 Changelog — Fix Web WindowBar Detection & Redesign `/admin` as Governance Dossier

## Changed Files

1. `app/frontend/src/api/config.ts`
   - Replaced bare `w.wails !== undefined || w._wails !== undefined` check in `isWailsRuntime()` with real native WebView bridge detection:
     - `typeof w.chrome?.webview?.postMessage === "function"` (Windows WebView2)
     - `typeof w.webkit?.messageHandlers?.external?.postMessage === "function"` (macOS/Linux WKWebView)
     - `typeof w.wails?.invoke === "function"` (Wails native invoke bridge)
     - `typeof w._wails?.environment?.OS === "string"` (Wails native injected runtime environment)

2. `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`
   - Updated `resolveAdapterKind()` tests to use `window.wails = { invoke: () => {} }`.
   - Added `"ignores bare browser stubs without real native Wails bridge markers"` test verifying `window._wails = {}` / `window.wails = {}` resolve to `isWailsRuntime() === false` and `"http"`, while `window._wails = { environment: { OS: "windows" } }` and `window.chrome = { webview: { postMessage: () => {} } }` resolve to `isWailsRuntime() === true` and `"wails"`.

3. `app/frontend/src/views/AdminView.vue`
   - Redesigned `/admin` as a Swiss-editorial **Governance Dossier** (`max-w-6xl mx-auto px-4 pt-6 pb-20`).
   - Desktop (`lg:`): 2-column layout (`lg:grid lg:grid-cols-[220px_1fr] lg:gap-10 items-start`) with left `Governance index` vertical numbered `role="tablist"` (`01 Reports`, `02 Editor Requests`, `03 Users & Access`, `04 Invitation Tickets`) and `Palabrario / Admin Console` caption.
   - Mobile (`lg:hidden`): horizontally scrollable numbered tab bar with bottom `2px` active indicator and `Palabrario / Admin Console` caption.
   - Dossier header: section eyebrow (`01 / Reports` .. `04 / Invitation Tickets`), section subtitle, `<h1>` `Governance Dossier`, and large tabular section numeral (`01`–`04`).

4. `app/frontend/src/components/admin/AdminEditorRequestsTab.vue`
   - Replaced black box filter pills with hairline underline filter bar (`Pending`, `Approved`, `Rejected`, `All`).
   - Redesigned cards as `#FFFFFF` hairline-ruled dossier sheets (`Request / Editor promotion`, monochrome status pill, `01 / Pedagogical justification` + `02 / Academic credential` 2-column body with `isSafeUploadedMediaUrl` / `isSafeImageDataUrl` guards, inline `03 / Review` optional notes textarea, and `Reject Request` / `Approve Editor` footer action bar wired to `api.governance.resolveEditorRequest`).

5. `app/frontend/src/components/admin/AdminReportsTab.vue`
   - Replaced black box filter pills with hairline underline filter bar (`Pending`, `Hidden`, `Amended`, `Dismissed`, `All`).
   - Redesigned report cards as `#FFFFFF` dossier sheets with target type + reason + status pill header, `01 / Report details` body, metadata footer, and `Resolve Report` button opening the existing `AppDialog`.

6. `app/frontend/src/components/admin/AdminUsersTab.vue`
   - Replaced black box role filter pills with hairline underline filter bar (`All`, `Learner`, `Editor`, `Admin`) paired with the search input.
   - Rendered user rows inside a `#FFFFFF` hairline-ruled dossier sheet (`divide-y divide-light`), preserving `formatRegionName` (full region names, no flags/raw codes), role `<select>`, `Suspend`/`Reactivate` buttons, and `LAST_ADMIN_PROTECTED` error handling.

7. `app/frontend/src/components/admin/AdminTicketsTab.vue`
   - Replaced black box filter pills with hairline underline filter bar (`Active`, `All`) and right-aligned `Issue Ticket` button.
   - Rendered ticket rows inside a `#FFFFFF` hairline-ruled dossier sheet (`divide-y divide-light`), preserving monospace code + copy button, role/status badges, usage/expiration metadata, `Revoke` action, and both `AppDialog` modals.

## Verification Results

- `Select-String -Path app/frontend/src/api/config.ts -Pattern "w\._wails !== undefined"` -> `0` matches.
- `Select-String -Path app/frontend/src/views/AdminView.vue,app/frontend/src/components/admin/AdminReportsTab.vue,app/frontend/src/components/admin/AdminEditorRequestsTab.vue,app/frontend/src/components/admin/AdminUsersTab.vue,app/frontend/src/components/admin/AdminTicketsTab.vue -Pattern "\buppercase\b"` -> `0` matches.
- `bun test` in `app/frontend` -> `19 pass, 0 fail` (80 expect() calls across 2 files, exit `0`).
- `bun run --cwd app/frontend build` -> built cleanly (`exit 0`).
- `VITE_API_MODE=mock bun run --cwd app/frontend build` + `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245`) -> all 6 E2E tests passed (`ok palabrario/e2e 23.977s`, `exit 0`), preview server stopped cleanly afterward.
