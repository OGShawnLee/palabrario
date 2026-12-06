# Changelog — Ticket 085: Modular E2E Suite (Public Catalog, Auth, Profile & Settings)

## Changes
- Created `e2e/helpers_test.go`:
  - Extracted shared browser context setup, `getBaseURL()`, demo credential helpers (`learnerEmail`, `editorEmail`, `adminEmail`, `demoPassword`), `navigateHash`, `waitForURLContains`, `waitForURLNotContains`, `waitForBodyText`, `waitForBodyTextFold`, `waitForSelector`, `waitForNotSelector`, `assertBreadcrumbRooted`, `clickButtonByText`, `setInputValue`, `signIn`, `signOutDesktop`, and `failWithSnapshot`.
- Created `e2e/public_catalog_test.go`:
  - `TestE2E_HomeAndWebRuntimeCheck`: verifies `/` landing content and guards against desktop `WindowBar` (`button[aria-label="Close window"]`) and breadcrumb rendering on `/`.
  - `TestE2E_DictionaryAndWordDetail`: verifies `/dictionary` renders without breadcrumb, navigates to `/dictionary/word/:id`, asserts parent-rooted `Dictionary / <Lemma>` breadcrumb (no `"Home"`), and verifies unauthenticated `Add to Studio` and `Report Word` redirect to `/auth/sign-in?redirect=...`.
  - `TestE2E_GlobalSearchModal`: opens global search modal, searches `"guagua"`, and navigates to `/dictionary/word/:id` with `Dictionary` breadcrumb.
  - `TestE2E_CollectionsAndDecksCatalog`: verifies `/collections` and `/decks` render without breadcrumbs and detail routes (`/collections/:id`, `/decks/:id`) render parent-rooted breadcrumbs without `"Home"`.
  - `TestE2E_PublicProfile`: signs in as learner, opens `/u/:username` via the User menu Profile link (compatible with both mock and live seed usernames), and verifies stats sections render.
- Created `e2e/auth_profile_settings_test.go`:
  - `TestE2E_AuthGuardsAndSignIn`: verifies unauthenticated redirects for `/studio`, `/settings`, `/editor`, `/admin`, invalid credential `[role="alert"]`, valid sign-in to `/dictionary`, and `guestOnly` redirects on `/auth/sign-in` and `/auth/sign-up`.
  - `TestE2E_SignUpFlow`: completes the two-step `/auth/sign-up` flow with a unique timestamped user and signs out cleanly.
  - `TestE2E_SettingsProfileAndSections`: verifies `/settings` sections (`Profile & Anchor Dialect`, `Password`, `Invitation Ticket`, `Editorial Access`), updates display name with confirmation notice, restores the original display name to keep shared seed data clean, and signs out.
- Updated `e2e/e2e_test.go`:
  - Slimmed down to retain `TestE2E_StudioCreateDeck`, `TestE2E_ArenaLobbyAndHistory`, `TestE2E_EditorRoleAccess`, and `TestE2E_AdminOrRoleGuard` using `helpers_test.go`.

## Verification
- `Test-Path` confirmed `e2e/helpers_test.go`, `e2e/public_catalog_test.go`, and `e2e/auth_profile_settings_test.go` exist.
- `VITE_API_MODE=mock bun run --cwd app/frontend build` succeeded (`exit 0`).
- `go test -v -count=1 ./...` in `e2e/` (`GOWORK=off`, `E2E_BASE_URL=http://127.0.0.1:9245` against `app/frontend/dist`) passed all 12 tests (`ok palabrario/e2e 65.832s`, `exit 0`), and the temporary preview server was stopped.
