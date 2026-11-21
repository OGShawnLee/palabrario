# 047 — Spec: Governance, Curation, Lexicon Authoring & Media Contracts + Mock Parity

- [x] `app/app_governance_test.go` passes under `go test -race -v ./...` in `app/`.
- [x] `IPalabrarioAPI` exposes `curation`, `governance`, `media`, updated `auth` (`updateProfile`, `changePassword`), and updated `dictionary` authoring/concept methods using `@bindings/palabrario/pkg/models/index.js` DTOs (zero `$CancellablePromise` leaks).
- [x] `WailsAdapter` and `MockAdapter` have 100% method parity across all new contracts, enforcing `RN02`, `RN06`, `RN07`, `RN08`, and `LAST_ADMIN_PROTECTED` offline.
- [x] `.routing/API.md` documents the new contracts and mock fixtures.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/047-governance-curation-media-contracts-and-mock-parity/changelog.md` exists and is populated.
