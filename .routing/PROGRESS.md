# PROGRESS

Work tracker for the minibrario rework. Decisions already made are in `DESIGN.md` and `CONTEXT.md`. Current stance: absolute minimalism. Items below are deferred until the routes are rebuilt.

## Done
- [x] `.tickets/001-translate-domain-infrastructure/` and `.tickets/002-translate-interfaces/` (both `completed`): see Localization below.
- [x] `.tickets/003-scaffold-app/` (`completed`): new app under `app/` (Wails 3, Vue 3, Vite, Bun, UnoCSS) with the Go services and bindings copied from `local-app/`, a Satoshi-based `uno.config.ts` with color aliases and the shortcuts `button`, `button-main`, `button-side`, `field`, and a minimal home page. `wails3 task check` and `wails3 task dev` pass.
- [x] Set up by hand after ticket 003: `@unocss/reset` imported in `main.ts`, `presetWind3`, Satoshi as the font, and the root `Taskfile.yml` `client:*` tasks point to `app`.
- [x] Fontshare setup confirmed working with the UnoCSS web fonts preset.
- [x] `.tickets/004-build-landing-page/` (`completed`): static mobile-first monochrome hero on `/` (`HomeView.vue`), Vue Router hash history setup (`router/index.ts`), and route placeholders for `/auth/sign-in` and `/auth/sign-up`.
- [x] `.tickets/005-build-auth-pages/` (`completed`): two-column mobile-first `AuthLayout.vue` (inverted left editorial panel on desktop), `AuthHeader.vue`, `FormField.vue`, `regions.ts`, reactive `SignInView.vue`, and 2-step `SignUpView.vue` with optional full-name toggle and region grid.
- [x] `.tickets/006-build-window-bar/` (`completed`): frameless window setup (`app/main.go`), Wails v3 window methods (`OnMinimize`, `OnMaximize`, `OnClose` in `app/app_window.go`), and macOS-style `WindowBar.vue` wired into `App.vue`.
- [x] `.tickets/007-build-topbar-and-app-layout/` (`completed`): responsive `TopBar.vue` (`max-w-6xl` + `grid-cols-12` center alignment), `TopBarMobileMenu.vue` (full-screen Reka UI `Dialog`), `TopBarDesktopStatus.vue` (Reka UI user status `Popover`), `TOP-BAR.md` state machine docs, universal `AppLayout.vue` wrapping non-auth routes, and `/dictionary`, `/arena`, `/studio`, `/settings` route placeholders.
- [x] `.tickets/008-translate-readme/` (`completed`): translated `README.md` to English, updated architectural map links to `.routing/`, reworked Section 9 (Project Status & Roadmap), and removed Section 10.
- [x] `.tickets/012-translate-routes-map/` (`completed`): created standalone `.routing/ROUTES.md` canonical route inventory table (9 active/planned routes) and linked from `.routing/CONTEXT.md`.
- [x] `.tickets/013-build-search-modal/` (`completed`): built responsive floating search combobox modal (`SearchModal.vue`) with Reka UI Dialog, `@vueuse/core` shortcuts, dynamic featured entry sync on keyboard navigation, and `--uno` scoped styles.
- [x] `.tickets/016-modularize-domain-services/` (`completed`): modularized monolithic `DOMAIN.md` and `INTERFACES.md` into 8 self-contained `*_service.md` files in `.routing/services/`, rewrote root `DOMAIN.md` as the route dispatcher with `TBD` placeholders, deleted `INTERFACES.md`, and updated all project documentation and active ticket references.
- [x] `.tickets/018-backend-arena-public-rooms/` (`completed`): backend schema, sqlc query, and endpoint `GET /api/v1/arena/matches/public` for listing waiting public matches.
- [x] `.tickets/014-backend-search-fts/` (`completed`): backend schema & sqlc FTS for decks & collections, plus expanded `WordSearchResult` (`part_of_speech`, `region_name`).
- [x] `.tickets/020-audit-service-specs-with-backend/` (`completed`): audited and synchronized all 8 `.routing/services/*_service.md` specifications against authoritative Go source code (`pkg/models/`, `core-service/internal/service/`, `core-service/internal/api/`, and `sql/queries/`).
- [x] `.tickets/009-build-dictionary-route/` (`completed`): built the `/dictionary` route (`DictionaryView.vue`), singleton `useSearchModal.ts` composable, typed `mockWordOfTheDay.ts`, and responsive `WordOfTheDayCard.vue` with dialectal senses, full region names, and cross-regional heteronym equivalents.
- [x] `.tickets/022-scaffold-api-adapter-architecture/` (`completed`): scaffolded the `src/api/` adapter architecture (pure TypeScript contracts, authentic Spanish mock fixtures, live `WailsAdapter`, and runtime mode switcher) for Auth, Dictionary, and Studio.
- [x] `.tickets/015-integrate-search-modal/` (`completed`): frontend integration wiring `SearchModal.vue` and `DictionaryView.vue` to the universal API client (`api.dictionary`, `api.studio`) with debouncing, eliminating all hardcoded mock arrays from views.
- [x] `.tickets/010-build-collections-route/` (`completed`): built the `/collections` public catalog backed by `api.studio.listCollections()`, universal `AppBreadcrumb.vue` mounted in `AppLayout.vue`, `FeaturedCollectionCard.vue`, `CollectionGridItem.vue`, and inspection dialog.
- [x] `.tickets/021-build-collection-detail-route/` (`completed`): built the `/collections/:id` individual learning path detail view backed by `api.studio.getCollection(id)` and `api.auth.getMe()`, dynamic leaf breadcrumb, and retired the temporary dialog.
- [x] `.tickets/011-build-decks-route/` (`completed`): built the `/decks` public catalog backed by `api.studio.listDecks()`, universal breadcrumb `Home / Decks`, `FeaturedDeckCard.vue` with term previews, and `DeckGridItem.vue`.
- [x] `.tickets/023-add-collections-section-to-dictionary/` (`completed`): built broadsheet cultural editorial discovery section (`DictionaryCollectionsSection.vue`) in `DictionaryView.vue`, wired `saveDeck` / `unsaveDeck` across API adapters, and updated `$figma-prompt-craft` skill.
- [x] `.tickets/017-build-arena-route/` (`completed`): built `/arena` lobby route, reusable Dialog components (`AppDialog.vue`, `AppDialogOverlay.vue`), `CreateMatchDialog.vue` (with subtitles), `JoinMatchDialog.vue` (dedicated private room PIN lookup & preview), `PublicRoomsTable.vue`, and end-to-end backend lookup query/endpoint (`GetWaitingMatchByRoomCode` / `GET /api/v1/arena/matches/code/{roomCode}`) with Wails bridge `FindMatchRoom`.
- [x] `.tickets/025-build-word-detail-route/` (`completed`): built `/dictionary/word/:id` (`WordDetailView.vue`) with invalid-id guard, dynamic leaf breadcrumb, parameterized `WordOfTheDayCard.vue` (`eyebrow`, `headingTag`, `footerLink`, softened `Report Word` button), and updated `SearchModal.vue` dictionary navigation.
- [x] `.tickets/026-build-profile-route/` (`completed`): built `/u/:username` (`ProfileView.vue`) in editorial Swiss-broadsheet style, wired `IAuthAPI.getPublicProfileByUsername` across Wails and Mock adapters, rendered unlocked-only achievements with temporary monochrome tier badges, added bottom owner-only strip, and added `"Profile"` links to TopBar menus.
- [x] `.tickets/027-wire-auth-session-and-topbar/` (`completed`): created `useAuth()` singleton composable (`hasActiveSession()` before `getMe()`, deduplicated `init()`), upgraded `MockAuthAPI` with `palabrario_mock_users` persistence, wired `SignInView.vue` and `SignUpView.vue` with `role="alert"` error banners and loading states, and replaced the hardcoded `eponiatowska` placeholder in `TopBar.vue`.
- [x] `.tickets/028-investigate-auth-workflow/` (`completed`): completed read-only full-stack audit of authentication, JWT revocation/staleness, sibling service configs, BFF/frontend divergence, and flaky auth tests in `.tickets/028-investigate-auth-workflow/report.md`.
- [x] `.tickets/029-backend-auth-db-schema/` (`completed`): hardened auth database schema (`accounts.token_version`, `refresh_tokens`, `users.anchor_dialect` FK to `regions(code)`, `CHECK` constraints, `LOWER()` unique indexes), hid suspended profiles in `GetUserProfileByUsername`, added auth/refresh queries in `sql/queries/users.sql`, and regenerated `core-service/internal/db/`.
- [x] `.tickets/030-harden-pkg-auth-and-sibling-services/` (`completed`): added `code` to `pkg/response`, hardened `pkg/auth` (15m default TTL, `TokenVersion`, `TokenType`, refresh helpers, 72-byte bcrypt guard, `ExtractBearerToken`, `ParseCORSAllowedOrigins`/`IsOriginAllowed`), eliminated hardcoded `JWT_SECRET`s and tightened CORS/WS/auth error handling in `realtime-service` and `image-service`, fixed flaky WS/config tests (`-race -count=3` passing), and synced `arena_service.md` & `media_service.md`.
- [x] `.tickets/031-harden-core-service-auth/` (`completed`): implemented short-lived (`15m`) JWTs + rotating `refresh_tokens` (`/auth/refresh`, `/auth/sign-out`), Option B middleware (`is_active`, `token_version`, live DB `role` sync on writes, `/auth/*`, `/governance/*`), `OptionalAuth` `401` on invalid headers, symmetric `SignUp` validation, `PgError` mapping, English `{ "code", "error" }` responses, full HTTP/service tests (`-race -count=1` passing), and `.routing/` docs sync.
- [x] `.tickets/032-harden-wails-bff-auth/` (`completed`): added typed `APIError`, RAM access JWT + atomic `0600` `session.json` refresh token persistence, single-flight `401` auto-refresh, `auth:expired` eviction, WS `Authorization: Bearer` header auth, removed `HasActiveSession` and 14 duplicate aliases, regenerated Wails TS bindings (`wails3 task bindings`), synced `.routing/DOMAIN.md`, and verified `app/app_auth_test.go` (`-race -count=1` passing).

- [x] `.tickets/033-align-frontend-auth-and-guards/` (`completed`): removed `AuthResponse`/`hasActiveSession()` from `IAuthAPI`, aligned `MockAuthAPI` (passwords, suspended fixture/checks, `core-service` validation) & `WailsAuthAdapter` (`"auth:expired"` Events.On, 404 null mapping), wired `onSessionExpired` + `sessionNotice` in `useAuth()`, added `router.beforeEach` session hydration + `requiresAuth`/`guestOnly` guards, tightened `SignUpView`/`ProfileView`/`ArenaView` auth UX, updated `.routing/API.md`, and verified `wails3 task check` exit code `0`.

- [x] `.tickets/034-verify-and-review-auth-refactor/` (`completed`): read-only Reviewer gate `APPROVED` in `review.md`; verified all `DB-*`, `CORE-*`, `SIB-*`, `BFF-*`, and `FE-*` findings against `028/report.md` and confirmed `-race` suites (`pkg`, `realtime-service`, `image-service`, `core-service` on `:5433`, `app`) plus `wails3 task check` all exit `0`.

- [x] `.tickets/024-backend-dynamic-region-detection/` (`completed`): added PostgreSQL/`sqlc` top 1–3 `region_names` aggregation across all 7 Deck/Collection queries, hydrated non-nil `RegionNames []string` in `pkg/models/studio.go`, `studio_service.go`, and `app/app_studio.go`, updated `decks.fixture.ts` & `studio_service.md`, regenerated Wails TS bindings (`wails3 task check` exit `0`), and verified `TestStudioService_DynamicRegionDetection` + `core-service` `-race` tests.

- [x] `.tickets/035-studio-contracts-bff-and-mock-parity/` (`completed`): hydrated `RegionNames` on `StudioService` write paths, fixed `app/app_studio.go` `ListMasteryItems` (`[]models.StudyCardItem`) decode + removed 15 unused aliases, added `app/app_studio_test.go` (`go test -race ./...` passing), expanded `IStudioAPI` + added `IMasteryAPI`, wired `WailsAdapter` (`404 -> null`, `403` preserved) + stateful SM-2 `MockAdapter` parity, updated `.routing/API.md`, and passed `wails3 task check` (`0`). *(DB-backed `TestStudioService_DynamicRegionDetection` queued for Vagrant `postgres-test` `:5433` run in `042`.)*

- [x] `.tickets/036-build-studio-hub-route/` (`completed`): replaced `/studio` placeholder with spacious Swiss-broadsheet Decks & Collections Hub (`All`/`Owned`/`Saved` filters on both, reused parameterized `DeckGridItem.vue` & `CollectionGridItem.vue`, `Home / Studio` breadcrumb, quiet typographic metadata + user-refined `StudioView.vue` / `DeckGridItem.vue`), and passed `wails3 task check` (`0`).
- [x] `.tickets/037-build-studio-deck-workspace/` (`completed`): registered `/studio/decks/:id` (`Home / Studio / <Deck Title>`), built `StudioDeckDetailView.vue`, `DeckFormDialog.vue`, `AddSenseToDeckDialog.vue`, reusable `DeleteConfirmDialog.vue`, `New Deck` trigger in `StudioView.vue` (+ `button-side--light` fix), `RN03`/`RN04`/`RN05` enforcement, and Arena `8+` card readiness CTA; passed `wails3 task check` (`0`).
- [x] `.tickets/038-build-studio-collection-workspace/` (`completed`): registered `/studio/collections/:id` (`Home / Studio / <Collection Title>`), built `StudioCollectionDetailView.vue`, `CollectionFormDialog.vue`, `CollectionDeckPickerDialog.vue`, parameterized `CollectionDeckItem.vue`, `New Collection` trigger in `StudioView.vue`, ordered `deck_ids` persistence with hydrated re-fetch, and `RN03`/`RN04`/`RN05` enforcement; passed `wails3 task check` (`0`).
- [x] `.tickets/043-build-public-deck-detail-route/` (`completed`): registered public `/decks/:id` (`Home / Decks / <Deck Title>`), built `DeckDetailView.vue` with guest-safe `getDeck`, authenticated `listStudioDecks` hydration, `Save to Studio` sign-in redirect for guests, `"Open in Studio →"` for owners/`ADMIN`, and `"Play in Arena →"` for `8+` card decks; passed `wails3 task check` (`0`).
- [x] `.tickets/041-wire-public-to-studio-flows/` (`completed`): created `AddToDeckModal.vue` (`WordOfTheDayCard.vue`), wired live save hydration & `/decks/:id` links across `DecksView.vue`, `FeaturedDeckCard.vue`, `DeckGridItem.vue`, `CollectionDetailView.vue`, `CollectionAdminBar.vue`, and `ProfileLibrarySection.vue` (leaving `"Study ..."` labels untouched until `039`), updated `CreateMatchDialog.vue` with auth-safe Studio+public decks (+ user `CollectionGridItem.vue` alignment); passed `wails3 task check` (`0`).
- [x] `.tickets/042-verify-and-review-studio-flows/` (`completed`): read-only Reviewer gate `APPROVED` in `review.md` for active Studio/Decks routes (`035`–`038`, `043`, `041`); verified Vagrant `:5433` `core-service` `-race`, `app` `-race`, and `wails3 task check` (`0`); applied 6 post-review polish fixes (`SearchModal.vue` `/decks/:id`, `CollectionDetailView.vue` `403`/network error panels, `CollectionGridItem.vue` `:key`, `StudioView.vue` `cursor-pointer`, `AppDialog.vue` `rounded-none`, `CreateMatchDialog.vue` `button-side--light`) with `vue-tsc` & Vite build (`0`).
- [x] `.tickets/019-build-arena-history-route/` (`completed`): added `listMatchHistory` & `getMatchReplay` across `IArenaAPI`, `WailsArenaAdapter`, and `MockArenaAPI` (Spanish fixtures incl. `WORD_TO_IMAGE` SVG), built `/arena/history` (`ArenaHistoryView.vue`) and reusable `MatchReplayDialog.vue` with `border-light` surfaces and mapped full region names; passed `wails3 task check` (`0`).
- [x] `.tickets/044-arena-live-contracts-bff-and-mock-sim/` (`completed`): cleaned `arena_catalog_service.go` fallback prompts (`FormatFallbackWordToDefinition` with full `RegionName` only), hardened `ConnectArenaRoom` `404`/`403` errors + `app_arena_test.go` (`14/14` `-race`), wired live WS bridge (`IArenaAPI` / `WailsArenaAdapter`), and built stateful offline simulator (`mock.arena-socket.ts` + `MockArenaAPI`); passed `wails3 task check` (`0`).
- [x] `.tickets/045-build-arena-live-room-route/` (`completed`): registered `/arena/room/:roomCode` (`requiresAuth`), auth-gated `/arena` & `JoinMatchDialog` into live rooms, and built `ArenaRoomView.vue` + `ArenaRoomLobby`, `ArenaQuestionStage` (`1–4` keys + `WORD_TO_IMAGE`), `ArenaRoundResult`, and `ArenaPodium` (`MatchReplayDialog` handoff) with post-`PODIUM` socket-close guard; passed `wails3 task check` (`0`).
- [x] `.tickets/047-governance-curation-media-contracts-and-mock-parity/` (`completed`): added `IGovernanceAPI`, `ICurationAPI`, `IMediaAPI`, `IAuthAPI` profile/password, and `IDictionaryAPI` authoring/concepts across contracts, `WailsAdapter`, and stateful `MockAdapter` (`RN02`, `RN06`–`RN08`, `LAST_ADMIN_PROTECTED`), added `app_governance_test.go` (`19/19` `-race`), updated `.routing/API.md`, and passed `wails3 task check` (`0`).
- [x] `.tickets/048-build-editor-workspace-and-role-guards/` (`completed`): added `meta.allowedRoles` guard, role-gated `TopBar` links, `/editor` (`EditorView.vue`, `ProposalReviewDialog.vue`, 3-step `LexiconProposalForm.vue` with `field-sizing: content`), and mock proposal/dictionary sync parity; verified via `wails3 task check` (`0`) and live browser checks.
- [x] `.tickets/049-build-admin-governance-console/` (`completed`): registered `/admin` (`ADMIN` only) and built `AdminView.vue`, `AdminReportsTab.vue`, `AdminEditorRequestsTab.vue`, `AdminUsersTab.vue` (`LAST_ADMIN_PROTECTED`), and `AdminTicketsTab.vue`; verified via `wails3 task check` (`0`) and live browser checks.
- [x] `.tickets/050-build-settings-and-learner-governance-flows/` (`completed`): replaced `/settings` placeholder with `SettingsView.vue` (profile/avatar, anchor dialect, password, `CU04` ticket redemption, `CU02`/`RN02` editor application) and wired `ReportContentDialog.vue` in `WordOfTheDayCard.vue`; verified via `wails3 task check` (`0`) and live browser checks.
- [x] `.tickets/051-verify-and-review-governance-flows/` (`completed`): read-only Reviewer gate `APPROVED` in `review.md` for `047`–`050`; verified `app` `-race` (`19/19`), `core-service` `-race` vs. `:5433`, `wails3 task check` (`0`), RBAC, and `DESIGN.md` ground rules (4 non-blocking notes captured in `052`).
- [x] `.tickets/046-verify-and-review-arena-flows/` (`completed`): read-only Reviewer & `ui-ux-audit` gate for Arena (`019`, `044`, `045`) — `app` `-race`, `realtime-service` `-race`, `wails3 task check` (`0`), and all static/WS/UI audits passed with zero code defects (`:5433` DB timeout waived by user).
- [x] `.tickets/053-build-http-adapter-core-and-auth/` (`completed`): added `"http"` `APIMode`, `isCapacitorRuntime()`, `http.client.ts` (`@capacitor/preferences` + `localStorage` fallback, single-flight `401` refresh, `auth:expired` eviction), `HTTPAuthAdapter`, and `HTTPAdapter` shell; passed `wails3 task check` (`0`).
- [x] `.tickets/054-complete-http-adapter-domain-modules/` (`completed`): implemented `HTTPDictionaryAdapter`, `HTTPStudioAdapter`, `HTTPMasteryAdapter`, `HTTPCurationAdapter`, `HTTPGovernanceAdapter`, `HTTPMediaAdapter`, and `HTTPArenaAdapter` (REST + browser `WebSocket`) on `HTTPAdapter`; passed `wails3 task check` (`0`).
- [x] `.tickets/055-lan-proxy-capacitor-config-and-mobile-shell/` (`completed`): added Vite LAN proxy (`dev:lan`, `.env.lan`), runtime `WindowBar` guard + iOS safe-area CSS (`App.vue`, `TopBar.vue`), `capacitor.config.ts`, and `@capacitor/ios` (`ios/`); passed `wails3 task check` (`0`).
- [x] `.tickets/056-github-actions-ios-ipa-and-tests/` (`completed`): added `.github/workflows/ios-ipa.yml` (Option A unsigned `Palabrario.ipa`), `README-IOS.md`, and `HTTPAdapter` `bun test` suite (`9/9` pass); passed `wails3 task check` (`0`).

## In progress

## Draft tickets
- [ ] `.tickets/052-polish-governance-media-and-credentials/` (`draft`): align `credentials_url` validation (`RN12`), support `data:image/` credential previews in `AdminEditorRequestsTab.vue`, and check 5 MB file size pre-read in `LexiconProposalForm.vue`.

## Deferred tickets (Spaced Repetition Redesign)
- [ ] `.tickets/039-build-studio-study-session/` (`deferred`): interactive study session runner (`/studio/study`) deferred until SM-2 is replaced with a more engaging spaced-repetition mechanic.
- [ ] `.tickets/040-build-studio-mastery-ledger/` (`deferred`): mastery stage table, XP ledger, and achievements view (`/studio/mastery`) deferred alongside `039`.

## Next steps
- [x] Run `task test:up` (Vagrant) and `go test -race ./internal/service/...` in `core-service/` to verify DB-backed `TestStudioService_DynamicRegionDetection` against `:5433` (verified in `042`).
- [ ] Optionally rebuild/sync `core-service` on the running Vagrant VM (`task rebuild:core`) if testing live desktop flows against it.
- [ ] Execute the Arena End-to-End suite (`019`, `044`, `045`, `046`), then build `/settings` or revisit the spaced-repetition redesign (`039`/`040`).
- [x] Surface `region_names` metadata badges in Collection/Deck UI cards once desired (completed across `036`–`038`, `041`, and `043`).
- [ ] Decide what happens to the Capacitor adapter (`live/http/`) during the frontend rebuild (prepared cleanly by `IAuthAPI` changes in Ticket `033`).

## Agent workflow
- [x] Expanded router-worker pipeline (`CONTEXT.md`, `.claude/skills/router/SKILL.md`, `.claude/skills/ticket/SKILL.md`): **Investigator (`research`) → Ticket(s) → Implementer (`implementation`) → Reviewer (`review`) → Router verification**.
  - Tickets: one folder per feature or task under `.tickets/`, committed to Git only with explicit user authorization. Each has `task.md` (what to do and the context needed) and `spec.md` (how to check it is done).
  - Ticket status: `draft`, `in-progress`, or `completed`.
  - No role (Router, Investigator, Implementer, Translator, or Reviewer) may commit, push, or merge without explicit user authorization.
  - Execution: sequential while shared abstractions and auth contracts are being stabilized.
  - Ticket template: Header, Scope (with explicit no-commit rule), Inputs, Task, Verification (`spec.md`), Change log / Report.

## Localization and documentation
- [ ] Translate the codebase documentation to English (`.context/`, `README.md`, `AGENT_WORKFLOW.md`, `proposals/`). Translators: Gemini 3.8 Flash. Flash tends to delete large chunks, so each translation ticket must check that the translated length is within 100 lines of the Spanish original.
  - [x] `.tickets/001-translate-domain-infrastructure/` (`completed`) — translated `.context/DOMAIN.md` (excluding section 3.6) to `.routing/DOMAIN.md` and `.context/INFRASTRUCTURE.md` to `.routing/INFRASTRUCTURE.md`.
  - [x] `.tickets/002-translate-interfaces/` (`completed`) — translated `.context/INTERFACES.md` into `.routing/INTERFACES.md`.
  - Pending translation targets: `AGENT_WORKFLOW.md`, `proposals/`.
- [ ] Create a terminology glossary before translating, so technical terms (RBAC, FTS, SM-2, quorum) stay consistent.
  - Proposed entries from `001-translate-domain-infrastructure` (pending user review): `Canonical Lemma` (*Lema Canónico*), `Sense` (*Acepción / Sentido Dialectal*), `Anchor Dialect` (*Dialecto Ancla*), `Engaging Cultural Blurb` (*Reseña Cultural Amena*), `Transdialectal Heteronymy` (*Heteronimia Transdialectal*), `Prompt` (*Reactivo*), `Deck` (*Baraja*), `Ledger` (*Libro mayor*).
  - Proposed entries from `002-translate-interfaces` (pending user review): `Invitation Ticket` (*Boleto de invitación*), `Internal Prompt` (*Reactivo interno*), `Batch Flush` (*Descarga por lotes*), `Session Vault` (*Bóveda de sesión*).

## Design system gaps
- [ ] Define the remaining component classes (cards, lists, tables, dividers, feedback messages) when their routes are built.
- [x] `field` border color defined (`border-dull`, `#737373`).
- [x] Contrast increased: theme colors are now `main` (`black`), `side` (`#404040`), and `dull` (`#737373`, ~4.6:1 contrast on white).
- [x] `header` shortcut added to `uno.config.ts` (`h-12 px-4 flex items-center justify-between border-b border-light`).
- [x] `section-label` shortcut added to `uno.config.ts` (`text-sm font-bold text-dull mb-3`) and all-caps styling discouraged in `DESIGN.md`.
- [x] `badge`, `badge-main`, and `badge-side` shortcuts added to `uno.config.ts` for monochrome metadata and CEFR tags.
- [x] `button-side--light` and `button--small` shortcuts added to `uno.config.ts`.
- [x] `dialog-overlay` shortcut added to `uno.config.ts` for modal and dialog backdrops.
- [ ] The Satoshi font loads from the Fontshare CDN at runtime, so the app needs network access for it. Decide whether to self-host it.

## Scaffold follow-ups
- [ ] `app/build/config.yml` still has template values: company, product identifier, description, and copyright.
- [x] Added negation rule `!app/build/` to root `.gitignore` so Wails build configuration is tracked.
- [ ] The `summary:` texts in `app/Taskfile.yml` are still in Spanish.
- [x] Moved `@unocss/reset` from the root `package.json` to `app/frontend/package.json`.

## Hover and focus states
- [ ] Define one focus indicator for all interactive elements (monochrome, visible, keyboard-operable). Required by RNF-USA-01 and WCAG 2.4.7. Do not remove focus styling.
- [ ] Decide hover behavior (currently: none planned, optional).
- [ ] Decide active/pressed behavior (currently: none planned, optional).

## Loading states
- [ ] Every operation over 200 ms shows a loading indicator (RNF-USA-02).
- [ ] Define the loading indicator style (spinner or skeleton) in monochrome.
- [ ] Arena round timer needs a visible countdown state.

## Medal coloring
- [ ] Medal tiers (Bronze, Silver, Gold, Platinum, Diamond) currently depend on color. In monochrome, differentiate them by label, weight, or shape (currently rendered as temporary monochrome `badge-side` labels on `/u/:username`).
- [ ] Decide the permanent monochrome medal tier visual treatment (weight, border, or iconography) before the achievements route is rebuilt.
