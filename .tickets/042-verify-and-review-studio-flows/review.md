# 042 — End-to-End Studio Flows, RBAC & UI/UX Verification Review

| Field | Value |
| :--- | :--- |
| **Ticket** | `042-verify-and-review-studio-flows` |
| **Verdict** | **APPROVED** |
| **Audit Scope** | Studio/Decks suite (`035`–`038`, `043`, `041`; with `039`/`040` SM-2 & Mastery UI deferred) |
| **Reviewed Commits** | `5c2af0a` (`035`), `63c2bb3` (`036`), `f6db0bc` (`037`), `fd91383` (`038`), `4d9495e` (`043`), `e676766` (`041`) |
| **References** | [task.md](task.md), [spec.md](spec.md), [DESIGN.md](../../.routing/DESIGN.md), [API.md](../../.routing/API.md), [ROUTES.md](../../.routing/ROUTES.md), [studio_service.md](../../.routing/services/studio_service.md) |

---

## Executive Summary

All contract parity, backend `RegionNames` hydration, BFF DTO decoding, RBAC (`RN03`, `RN04`, `RN05`), anonymous/session lifecycle routing (`requiresAuth`, `auth:expired` eviction), `AppBreadcrumb` trail consistency, and `DESIGN.md` / ground-rule checks across Tickets `035`–`038`, `043`, and `041` have been verified and **APPROVED**.

Runtime test suites (`core-service/internal/service/...` against `postgres-test :5433`, `app/` Go `-race`, and `wails3 task check` covering Wails bindings, `vue-tsc`, Vite production build, and `go build .`) all exited with code `0`, and zero source files were modified during this read-only review. Six non-blocking polish/pre-existing observations are logged under [Non-Blocking Observations](#non-blocking-observations).

---

## Ticket Traceability Matrix (`035`–`038`, `043`, `041`)

| Ticket | Scope | Status | Verification Evidence |
| :--- | :--- | :--- | :--- |
| **035** | `RegionNames` hydration on write paths; `app_studio.go` `ListMasteryItems` decode fix + alias cleanup; `IStudioAPI` & `IMasteryAPI` parity across `WailsAdapter` and `MockAdapter` | **PASS** | `core-service/internal/service/studio_service.go:260-289,329-345,621-648,702-718`; `studio_mastery_test.go:577-825` (`TestStudioService_DynamicRegionDetection`); `app/app_studio.go:363-376`; `app/app_studio_test.go:15-148`; `studio.contract.ts:15-36`; `mastery.contract.ts:11-17`; `studio.wails.ts:17-143`; `mastery.wails.ts:13-45`; `wails.adapter.ts:8-14`; `mock.adapter.ts:813-1665`. |
| **036** | Studio Hub `/studio` (`All`/`Owned`/`Saved` decks & collections, unsave actions, `Home / Studio` breadcrumb, parameterized `DeckGridItem` & `CollectionGridItem`) | **PASS** | `router/index.ts:104-111`; `views/StudioView.vue:1-392`; `components/decks/DeckGridItem.vue`; `components/collections/CollectionGridItem.vue:24-82`. |
| **037** | Studio Deck Workspace `/studio/decks/:id`, `DeckFormDialog`, `AddSenseToDeckDialog`, `DeleteConfirmDialog`, `RN03`/`RN04`/`RN05` UI controls | **PASS** | `router/index.ts:113-124`; `views/studio/StudioDeckDetailView.vue:1-671`; `components/studio/DeckFormDialog.vue:1-239`; `components/studio/AddSenseToDeckDialog.vue`; `components/studio/DeleteConfirmDialog.vue`. |
| **038** | Studio Collection Workspace `/studio/collections/:id`, `CollectionFormDialog`, `CollectionDeckPickerDialog`, `CollectionDeckItem` extension, ordered `deck_ids` persistence | **PASS** | `router/index.ts:126-137`; `views/studio/StudioCollectionDetailView.vue:1-604`; `components/studio/CollectionFormDialog.vue:1-266`; `components/studio/CollectionDeckPickerDialog.vue`; `components/collections/CollectionDeckItem.vue`. |
| **043** | Public Deck Detail route `/decks/:id`, `Home / Decks / <Deck Title>` breadcrumb, guest-safe save gating, `403`/`404`/network panels, owner `"Open in Studio →"` | **PASS** | `router/index.ts:61-71`; `views/DeckDetailView.vue:1-526`. |
| **041** | Public-to-Studio wiring (`WordOfTheDayCard` + `AddToDeckModal`, `DecksView`, `FeaturedDeckCard`, `CollectionDetailView`, `CollectionAdminBar`, `ProfileLibrarySection`, `CreateMatchDialog`) | **PASS** | `components/dictionary/WordOfTheDayCard.vue:39-46,145-151,203-207`; `components/studio/AddToDeckModal.vue:1-356`; `components/decks/FeaturedDeckCard.vue:49-118`; `views/DecksView.vue:20-95`; `views/CollectionDetailView.vue:30-140`; `components/collections/CollectionAdminBar.vue`; `components/profile/ProfileLibrarySection.vue`; `components/arena/CreateMatchDialog.vue:54-106`. |

---

## 1. Contract & Backend Audit (`035`)

### 1.1 `StudioService` `RegionNames` Write-Path Hydration (`core-service/internal/service/studio_service.go`)
- **`CreateDeck` (`studio_service.go:259-289`):** Initializes `regionNames := []string{}` and `itemCount := 0`; when `len(req.SenseIDs) > 0`, inserts items and re-fetches `s.queries.GetDeckByID(ctx, created.IDDeck)` so `RegionNames` (`nonNilStrings(refreshed.RegionNames)`) and `ItemCount` are populated directly on the returned `*models.Deck`.
- **`UpdateDeck` (`studio_service.go:329-345`):** Re-fetches `s.queries.GetDeckByID(ctx, int32(deckID))` after updating metadata, populating `ItemCount: int(refreshed.ItemCount)` and `RegionNames: nonNilStrings(refreshed.RegionNames)`.
- **`CreateCollection` (`studio_service.go:621-648`):** Initializes `regionNames := []string{}`; when `len(req.DeckIDs) > 0`, links decks and re-fetches `s.queries.GetCollectionByID(ctx, created.IDCollection)`, returning `nonNilStrings(refreshed.RegionNames)`.
- **`UpdateCollection` (`studio_service.go:691-718`):** Updates metadata (and `DeckIDs` when non-nil) and re-fetches `s.queries.GetCollectionByID(ctx, int32(collectionID))` for `nonNilStrings(refreshed.RegionNames)`.
- **Test Verification (`studio_mastery_test.go:577-825`):** `TestStudioService_DynamicRegionDetection` directly asserts empty `[]string{}` and top-3 frequency + alphabetical tiebreak `RegionNames` on the return values of `CreateDeck`, `UpdateDeck`, `CreateCollection`, and `UpdateCollection` against PostgreSQL.

### 1.2 Desktop BFF (`app/app_studio.go` & `app/app_studio_test.go`)
- **`ListMasteryItems` (`app/app_studio.go:363-376`):** Decodes into `var list []models.StudyCardItem` (matching `GET /api/v1/studio/mastery/items`), normalizes `nil` to `[]models.StudyCardItem{}`, and preserves optional `stage` query escaping. Verified by `TestListMasteryItemsDecodesStudyCardItemsWithMasteryAndExamples` (`app/app_studio_test.go:15-113`), including nested `Examples` and `CurrentMastery`.
- **Legacy Alias Removal (`app/app_studio.go:1-393`):** Confirmed all 15 unused 1-line forwarding aliases are removed; canonical Studio/Mastery methods remain cleanly exposed for Wails binding generation (`98 Methods` total across `App`).
- **Error Status Preservation (`app/app_studio_test.go:115-148`):** `TestGetDeckPreserves404And403APIErrors` verifies `GetDeck` propagates `*APIError` with HTTP `404` (`NOT_FOUND`) and `403` (`FORBIDDEN`).

### 1.3 `IStudioAPI` / `IMasteryAPI` Parity & Boundary Isolation
- **Contracts (`studio.contract.ts`, `mastery.contract.ts`, `contract/index.ts`):** All 20 `IStudioAPI` methods and 5 `IMasteryAPI` methods return standard `Promise<T>` values using `@bindings/palabrario/pkg/models/index.js` DTOs (zero `$CancellablePromise` leaks).
- **Wails Live Adapters (`studio.wails.ts`, `mastery.wails.ts`, `wails.adapter.ts:8-14`):** `WailsAdapter` registers both `mastery` and `studio`. `WailsStudioAdapter.getDeck` and `getCollection` (`studio.wails.ts:17-27,38-47,85-94`) map both English and Spanish 404 messages (`"not found"`, `"no encontrada"`, `"no encontrado"`, `"not_found"`, `"404"`) to `null` while rethrowing `403` (`RN04`) and `5xx` errors.
- **Mock Parity (`mock.adapter.ts:813-1665`):** `MockStudioAPI` and `MockMasteryAPI` implement 100% of `IStudioAPI` and `IMasteryAPI` using shared `localStorage` state, session validation (`requireActiveSession`), `RN03`/`RN04`/`RN05` enforcement, top-3 `region_names` recomputation, SM-2 review math, and `SESSION_KEY`/`MOCK_USERS_KEY` XP/level/streak sync.
- **Zero Direct Bindings in UI:** Static grep confirms only pre-existing desktop window controls in `WindowBar.vue:2` import `@bindings/palabrario/app/app.js`; zero views, studio/public components, or composables bypass `@/api`.

---

## 2. Auth, Ownership & Role Matrix (`RN03`, `RN04`, `RN05`)

### 2.1 Anonymous Access Matrix

| Entry Point / Route | Behavior for `Anonymous` Visitor | Evidence |
| :--- | :--- | :--- |
| `/studio`, `/studio/decks/:id`, `/studio/collections/:id` | `router.beforeEach` awaits `init()`; `meta.requiresAuth` redirects to `{ name: "sign-in", query: { redirect: to.fullPath } }` | `app/frontend/src/router/index.ts:104-137,169-173` |
| `/decks` (`DecksView.vue`) | Loads public `listDecks()`; `hydrateStudioDecks()` returns early without calling `listStudioDecks()`; clicking `Save to Studio` redirects to `/auth/sign-in?redirect=/decks` | `app/frontend/src/views/DecksView.vue:20-25,47,63-67` |
| `/decks/:id` (`DeckDetailView.vue`) | Publicly accessible; `hydrateSavedState()` returns early when `!isAuthenticated`; clicking `Save to Studio` redirects to `/auth/sign-in?redirect=${route.fullPath}` | `app/frontend/src/router/index.ts:61-71`; `app/frontend/src/views/DeckDetailView.vue:108-112,211-214` |
| `/collections/:id` (`CollectionDetailView.vue`) | Publicly accessible; `hydrateSavedState()` returns early when `!isAuthenticated`; clicking `Save to Studio` redirects to `/auth/sign-in?redirect=${route.fullPath}` | `app/frontend/src/views/CollectionDetailView.vue:30-34,92-97` |
| `"Add to Studio"` (`WordOfTheDayCard.vue`) | Clicking `"Add to Studio"` on any dictionary/WOTD sense redirects unauthenticated users to `/auth/sign-in?redirect=${route.fullPath}` without opening `AddToDeckModal` | `app/frontend/src/components/dictionary/WordOfTheDayCard.vue:39-46,145-151` |
| `CreateMatchDialog.vue` | Opens cleanly for guests calling only `api.studio.listDecks()` (no `401` `listStudioDecks()` call); submitting redirects to `/auth/sign-in?redirect=/arena` | `app/frontend/src/components/arena/CreateMatchDialog.vue:59-62,81-86` |

### 2.2 Role & Ownership Matrix (`LEARNER` vs `EDITOR` vs `ADMIN`)

| Capability / Rule | `LEARNER` (Non-Owner) | `LEARNER` (Owner) | `EDITOR` (Owner / Non-Owner) | `ADMIN` | Enforcement Evidence |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`RN03` Mutate Deck / Collection** (`Edit`, `Add`, `Remove`, `↑`/`↓`, `Delete`) | **Denied** (`403` backend/mock; hidden in UI; shows `Save`/`Unsave`) | **Allowed** (`canManage = true`) | **Allowed on own**, **Denied on others'** | **Allowed on all** (`RoleAdmin` override) | `studio_service.go:303,359,377,415,662,732`; `mock.adapter.ts:819-825`; `StudioDeckDetailView.vue:175-181,413-463`; `StudioCollectionDetailView.vue:144-150,418-469`; `DeckDetailView.vue:171-177,333-363`; `CollectionDetailView.vue:86-90` |
| **`RN04` Private Resource (`Get` / `Save`)** | **`403 Forbidden`** -> `403 · Private Deck/Collection` alert panel | **Allowed** | **`403 Forbidden`** on others' private resources | **Allowed** | `studio_service.go:142-152,436-438,540-550,750-752`; `mock.adapter.ts:862-864,992-994,1083-1085,1301-1303`; `DeckDetailView.vue:122-125,261-300`; `StudioDeckDetailView.vue:126-129,340-379`; `StudioCollectionDetailView.vue:95-98,344-383` |
| **`RN05` `is_official` & `is_featured` Curation** | Hidden in UI; forced `false` on client, mock, & Go backend | Hidden in UI; forced `false` on client, mock, & Go backend | **Toggles visible**; accepted on backend | **Toggles visible**; accepted on backend | `studio_service.go:243-246,313-316,601-606,672-677`; `mock.adapter.ts:876-879,929-932,1097-1099,1156-1158`; `DeckFormDialog.vue:38-42,89,182-200`; `CollectionFormDialog.vue:38-42,91-92,189-227` |
| **`AddToDeckModal` Target Decks** | N/A if no owned decks (shows Quick Create private deck) | Shows only owned decks (`!d.is_saved_from_community`) | Shows only owned decks (`!d.is_saved_from_community`) | Shows all manageable decks (`!d.is_saved_from_community \|\| isAdmin`) | `AddToDeckModal.vue:61-64,90-93` |

### 2.3 Mid-Session `auth:expired` Eviction While on `/studio*`
- `useAuth.ts:11-15` registers `api.auth.onSessionExpired` once at module initialization, clearing `currentUser.value = null` and setting `sessionNotice.value`.
- `router/index.ts:179-186` watches `currentUser`: whenever `!user && sessionNotice.value && router.currentRoute.value.meta.requiresAuth`, it executes `router.replace({ name: "sign-in", query: { redirect: router.currentRoute.value.fullPath } })`, preserving the Studio destination for post-login return while presenting `sessionNotice`.

---

## 3. Breadcrumb & Route Hygiene Audit

- **`AppBreadcrumb.vue` Hierarchy (`app/frontend/src/components/ui/AppBreadcrumb.vue:14-20` & `router/index.ts`):**
  - `/decks/:id` -> `Home / Decks / <Deck Title>` (`router/index.ts:65-69`, `DeckDetailView.vue:145,168`, reset on unmount/error).
  - `/studio` -> `Home / Studio` (`router/index.ts:109`).
  - `/studio/decks/:id` -> `Home / Studio / <Deck Title>` (`router/index.ts:118-122`, `StudioDeckDetailView.vue:149,172`, reset on unmount/error).
  - `/studio/collections/:id` -> `Home / Studio / <Collection Title>` (`router/index.ts:131-135`, `StudioCollectionDetailView.vue:118,141`, reset on unmount/error).
- **Deferred Study/Mastery Route Hygiene:** Static grep across all `*.vue` and `*.ts` files in `app/frontend/src/` returned **0** occurrences of `/studio/study` or `/studio/mastery`. Pre-existing `Study Deck →` (`FeaturedDeckCard.vue:64`) and `Study First Deck →` (`CollectionDetailView.vue:115-117`) safely route to `/studio` while Tickets `039`/`040` remain deferred.

---

## 4. UI/UX & Ground-Rule Audit (`DESIGN.md` & `ui-ux-audit`)

- **Audit Mode:** Static Code + Type/Build Inspection (`wails3 task check` verified; live desktop Wails window not launched in headless CLI).
- **Regional Flags & Dialect Code Rule (`DESIGN.md:47-49`):**
  - `flag_emoji`, `region_code`, and `country_code` in `views/` and `components/`: **0 matches**.
  - Case-sensitive dialect codes (`MX|CU|CL|AR|CO|ES|CAM|PAN`) in `views/` and `components/`: **0 rendered matches** (single match is non-rendered TypeScript state `anchor_dialect: "MX"` in `SignUpView.vue:24`). All UI region chips and metadata render full region names (`México`, `Cuba`, `Chile`, `Argentina`, etc.).
- **`DESIGN.md` Visual & Structural Compliance:**
  - **Palette & Surfaces (`uno.config.ts:18-42`):** Strictly uses monochrome aliases (`main`, `side`, `dull`, `ground`, `light`, `white`), Satoshi web font (`presetWebFonts` fontshare), sharp `rounded-none` geometry across inputs/buttons/badges/cards, and `badge-main` / `badge-side` for CEFR + full region names.
  - **Numeric & Typographic Hygiene:** Uses `tabular-nums` on card counts, step indices (`01`, `02`), and character counters (`DeckFormDialog.vue:136`, `CollectionFormDialog.vue:143`); uses sentence case and Lucide icons (`Plus`, `Pencil`, `Trash2`, `Bookmark`, `ArrowUp`, `ArrowDown`, `Check`, `Lock`, `X`).
  - **State Matrix Completeness:** `StudioView.vue`, `StudioDeckDetailView.vue`, `StudioCollectionDetailView.vue`, `DeckDetailView.vue`, `AddToDeckModal.vue`, `AddSenseToDeckDialog.vue`, `DeckFormDialog.vue`, `CollectionFormDialog.vue`, `CollectionDeckPickerDialog.vue`, and `DeleteConfirmDialog.vue` all implement explicit loading states, purposeful empty states with CTAs, and `role="alert"` error banners with retry/dismiss controls.
  - **Accessibility & Responsive Layout:** Uses `max-w-6xl mx-auto px-4`, `grid-cols-1 md:grid-cols-2`, and `flex-col sm:flex-row` stacking cleanly from `390px` mobile to `1280px` desktop; icon-only reorder/clear buttons carry explicit `aria-label` attributes (`StudioCollectionDetailView.vue:544,554`, `AddSenseToDeckDialog.vue:205`, `CollectionDeckPickerDialog.vue:108`), and form/modal buttons declare explicit `type="button"` / `type="submit"`.

---

## 5. Verification Commands & Exit Codes

### 5.1 Core-Service Postgres-Backed Race Suite (`:5433`)
- Pre-check: `Test-NetConnection -ComputerName 127.0.0.1 -Port 5433 -InformationLevel Quiet` -> `True` (Vagrant `postgres-test` active on `:5433`).
- Command (from `core-service/`):
  ```powershell
  $env:TEST_DATABASE_URL="postgresql://postgres:postgres@127.0.0.1:5433/postgres?sslmode=disable"; go test -race -count=1 ./internal/service/...
  ```
- Exit code: **`0`**
- Output:
  ```text
  ok  	palabrario/core-service/internal/service	63.805s
  ```
- *(Diagnostic note: Two earlier invocations using default `localhost:5433` hit a transient `10s` `context deadline exceeded` on the first DB test `TestArenaCatalogService_LimitsAndValidation`, while all other tests including every `TestStudioService_*` and `TestMasteryService_*` test passed in `0.49s`–`0.67s`; running `TestArenaCatalogService_LimitsAndValidation` directly passed in `1.21s` / `5.579s` exit `0`, and running the entire package against explicit `127.0.0.1:5433` passed cleanly in `63.805s` exit `0`.)*

### 5.2 Desktop BFF Go Race Suite (`app/`)
- Command (from `app/`): `go test -race -v ./...`
- Exit code: **`0`**
- Output:
  ```text
  === RUN   TestSignInPersistsRefreshTokenAndSignOutClears
  --- PASS: TestSignInPersistsRefreshTokenAndSignOutClears (0.06s)
  === RUN   TestRestartRecoveryGetMeRefreshesPersistedSession
  --- PASS: TestRestartRecoveryGetMeRefreshesPersistedSession (0.04s)
  === RUN   TestGetMeUnauthenticatedAndCorruptFileAndTransientError
  --- PASS: TestGetMeUnauthenticatedAndCorruptFileAndTransientError (0.03s)
  === RUN   TestSingleFlightAutoRefreshAcrossConcurrentRequestsAndUploadImage
  --- PASS: TestSingleFlightAutoRefreshAcrossConcurrentRequestsAndUploadImage (0.05s)
  === RUN   TestSuspendedAccountAndFailedRefreshEvictSession
  --- PASS: TestSuspendedAccountAndFailedRefreshEvictSession (0.05s)
  === RUN   TestUpdateProfileAndRedeemTicketRotateAccessToken
  --- PASS: TestUpdateProfileAndRedeemTicketRotateAccessToken (0.04s)
  === RUN   TestConnectArenaRoomUsesAuthorizationBearerHeader
  --- PASS: TestConnectArenaRoomUsesAuthorizationBearerHeader (0.03s)
  === RUN   TestFindMatchRoomUsesAPIErrorNotFoundAndNetworkErrorSanitized
  --- PASS: TestFindMatchRoomUsesAPIErrorNotFoundAndNetworkErrorSanitized (0.02s)
  === RUN   TestListMasteryItemsDecodesStudyCardItemsWithMasteryAndExamples
  --- PASS: TestListMasteryItemsDecodesStudyCardItemsWithMasteryAndExamples (0.03s)
  === RUN   TestGetDeckPreserves404And403APIErrors
  --- PASS: TestGetDeckPreserves404And403APIErrors (0.01s)
  PASS
  ok  	palabrario/app	5.136s
  ```

### 5.3 Wails Bindings, Type-Check, Vite Build & Go Build (`app/`)
- Command (from `app/`): `wails3 task check`
- Exit code: **`0`**
- Key output:
  ```text
  task: [bindings] wails3 generate bindings -clean=true -ts
  Wails v3.0.0 › Generate Bindings
   INFO  Processed: 264 Packages, 1 Service, 98 Methods, 6 Enums, 75 Models, 0 Events in 59.6344603s.
  task: [check] bun run --cwd frontend type-check
  $ vue-tsc --noEmit
  task: [check] bun run --cwd frontend build
  ✓ 2521 modules transformed.
  ✓ built in 13.47s
  task: [check] go build .
  ```

### 5.4 Static Hygiene & Boundary Greps (`app/frontend/src/`)
- Command (from repo root): PowerShell `Select-String` sweep across `app/frontend/src/`.
- Exit code: **`0`**
- Exact output:
  ```text
  === 1. @bindings/palabrario/app/app in views|components|composables ===
  app\frontend\src\components\WindowBar.vue:2: import { OnClose, OnMaximize, OnMinimize } from "@bindings/palabrario/app/app.js"
  === 2. /studio/study or /studio/mastery in app/frontend/src ===
  === 3. flag_emoji | region_code | country_code in views|components ===
  === 4. Dialect codes MX|CU|CL|AR|CO|ES|CAM|PAN in views|components ===
  app\frontend\src\views\auth\SignUpView.vue:24: anchor_dialect: "MX",
  ```

### 5.5 Read-Only Reviewer Compliance (`git status --short`)
- Prior to writing this report: `M .routing/PROGRESS.md`, `?? .tickets/039-build-studio-study-session/`, `?? .tickets/040-build-studio-mastery-ledger/`, `?? .tickets/042-verify-and-review-studio-flows/`, `?? SERVER-GUIDE.md` — zero Go, TypeScript, Vue, SQL, or `.routing/` files modified by the Reviewer; zero `git commit`, `git push`, or `git merge` commands executed.

---

## Non-Blocking Observations

1. **`SearchModal.vue:196-199` (`selectDeckResult`) Routes Decks to `"/studio"` (Pre-existing from `015`):** Clicking a public deck result in the global search modal still pushes `"/studio"` instead of `` `/decks/${_deck.id_deck}` ``, which triggers an auth redirect for guests instead of opening the new Ticket `043` public deck detail page.
2. **`CollectionDetailView.vue:56-59` Collapses `403` / Network Errors to Not-Found (Pre-existing from `021`):** Unlike `DeckDetailView.vue` and `StudioCollectionDetailView.vue`, `CollectionDetailView.vue` sets `collection.value = null` inside its `catch` block without distinguishing `403 · Private Collection` or retryable network errors.
3. **Minor Vue / CSS Polish Items:**
   - [CollectionGridItem.vue:77](../../app/frontend/src/components/collections/CollectionGridItem.vue#L77): `v-for="region in visibleRegions"` lacks `:key="region"`.
   - [StudioView.vue:296,369](../../app/frontend/src/views/StudioView.vue#L296): `Unsave` buttons (`button-side--light button--small`) omit `cursor-pointer`.
   - [AppDialog.vue:44](../../app/frontend/src/components/ui/AppDialog.vue#L44): Pre-existing class typo `rounded--none` instead of `rounded-none`.
   - [CreateMatchDialog.vue:108](../../app/frontend/src/components/arena/CreateMatchDialog.vue#L108): Pre-existing class typo `button-side-light` instead of `button-side--light`.
4. **Windows `localhost:5433` Cold Test Connection (`core-service/internal/testutil/db.go:21`):** On Windows with Vagrant port-forwarding, `DefaultTestAdminURL` (`@localhost:5433`) occasionally hit the 10s `context deadline exceeded` during initial advisory lock acquisition, whereas explicit `127.0.0.1:5433` via `TEST_DATABASE_URL` completed cleanly in `63.805s`.
