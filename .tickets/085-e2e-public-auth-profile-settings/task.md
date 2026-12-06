# Ticket 085 — Modular E2E Suite: Public Catalog, Auth, Profile & Settings (`e2e/`)

## Context
`e2e/e2e_test.go` currently holds all 6 basic smoke tests in a single file. We are modularizing `e2e/` into clean, route-grouped test files covering all **19 live routes** in `.routing/ROUTES.md` while maintaining **100% compatibility** with both the mock build (`task test:e2e`) and the live full-stack Docker Compose CI job (`fullstack-e2e`).

This ticket extracts shared helpers into `e2e/helpers_test.go` and builds comprehensive E2E coverage for the **Public Catalog, Auth, Profile & Settings** routes:
`/`, `/dictionary`, `/dictionary/word/:id`, `/collections`, `/collections/:id`, `/decks`, `/decks/:id`, `/u/:username`, `/auth/sign-in`, `/auth/sign-up`, `/settings`, `SearchModal`, and parent-rooted `AppBreadcrumb`.

## Scope
### Allowed files
- `e2e/helpers_test.go` (new)
- `e2e/public_catalog_test.go` (new)
- `e2e/auth_profile_settings_test.go` (new)
- `e2e/e2e_test.go` (slimmed down to keep only the existing Studio/Arena/Editor/Admin tests until Tickets `086` and `087` migrate them)
- `.tickets/085-e2e-public-auth-profile-settings/changelog.md`

### Out of scope
- Do NOT edit `app/frontend/src/`, `core-service/`, `SCHEMA_FINAL.sql`, or `.github/workflows/`.
- Do NOT break any existing test in `e2e/e2e_test.go`.
- Do NOT run `git commit` or `git push`.

## Requirements
1. **Extract `e2e/helpers_test.go`:**
   - Move shared browser context creation, `getBaseURL()`, demo credentials (`learnerEmail`, `editorEmail`, `adminEmail`, `demoPassword`), `navigateHash`, `waitForURLContains`, `waitForBodyText`, `waitForSelector`, `waitForNotSelector` (helper to verify elements like `Home` breadcrumb or `WindowBar` are absent), `clickButtonByText`, `signIn`, `signOutDesktop`, and `failWithSnapshot`.
   - Ensure `e2e/` compiles cleanly as package `e2e`.
2. **Build `e2e/public_catalog_test.go`:**
   - **Home (`/`) & Web Runtime Check:** Landing page renders cleanly with NO `WindowBar` (`Close window` button must NOT exist in browser DOM — regression guard for Ticket `072`!).
   - **Dictionary (`/dictionary`) & Word Detail (`/dictionary/word/:id`):**
     - Word of the Day renders with no breadcrumb on `/dictionary`.
     - Clicking `See full entry` navigates to `/dictionary/word/:id`, renders parent-rooted breadcrumb (`Dictionary / <Lemma>`, NO `"Home"` link!).
     - Unauthenticated clicking `Add to Studio` or `Report Word` redirects to `/auth/sign-in?redirect=...`.
   - **Global `SearchModal` (`Ctrl+K` / Search button):** Opens modal, searches `"guagua"`, navigates to `/dictionary/word/:id`.
   - **Collections (`/collections`, `/collections/:id`) & Decks (`/decks`, `/decks/:id`):**
     - `/collections` renders featured collection (`Explore Collection`) with no breadcrumb; navigating into collection detail renders `Collections / <Title>` breadcrumb (no `"Home"`).
     - `/decks` renders featured deck (`Featured Deck`) with no breadcrumb; navigating into deck detail renders `Decks / <Title>` breadcrumb (no `"Home"`).
   - **Public Profile (`/u/:username`):** Navigating to a valid public profile (e.g., `/u/gael_mx` or clicking profile link after sign-in) renders user identity and stats cleanly.
3. **Build `e2e/auth_profile_settings_test.go`:**
   - **Auth Guards (`requiresAuth` & `guestOnly`):**
     - Unauthenticated `/studio`, `/settings`, `/editor`, `/admin` redirect to `/auth/sign-in`.
     - Invalid credentials show `[role="alert"]`.
     - Valid learner sign-in redirects to `/dictionary`; visiting `/auth/sign-in` or `/auth/sign-up` while authenticated redirects away (`guestOnly` guard).
   - **Sign Up (`/auth/sign-up`):** Unauthenticated visit renders Sign Up form, validates inputs cleanly, and registers a fresh unique user (`e2e-<timestamp>@palabrario.org`) OR signs in cleanly.
   - **Settings (`/settings`):**
     - Loads authenticated user profile (`learnerEmail()`), updates display name and saves with confirmation notice, verifies Security (password) section, Invitation Ticket section, and Editorial Access (apply for Editor) section render cleanly.
     - Desktop sign-out clears session and redirects cleanly.
4. **Live-DB & Mock Compatibility:**
   - Every test must pass against `VITE_API_MODE=mock` AND remain safe against `sql/seed_dev.sql` (avoid hardcoding mock-only IDs or mutating shared demo passwords permanently).

## Deliverables
- `e2e/helpers_test.go`, `e2e/public_catalog_test.go`, `e2e/auth_profile_settings_test.go`, updated `e2e/e2e_test.go`.
- `.tickets/085-e2e-public-auth-profile-settings/changelog.md`.
