# 054 — Spec: Complete `HTTPAdapter` Domain Modules & Arena WebSocket

- [x] All 8 `IPalabrarioAPI` modules (`auth`, `dictionary`, `studio`, `mastery`, `curation`, `governance`, `media`, `arena`) are implemented under `app/frontend/src/api/live/http/` and wired on `HTTPAdapter`.
- [x] `HTTPCurationAdapter`, `HTTPDictionaryAdapter`, `HTTPStudioAdapter`, and `HTTPArenaAdapter` normalize `null` lists to `[]` and map `404` detail reads to `null` while preserving `403`/`409` errors.
- [x] `HTTPMediaAdapter` uploads `FormData` (`category`, `file`) to `image-service` with single-flight `401` refresh support.
- [x] `HTTPArenaAdapter` drives live multiplayer rooms via browser `WebSocket` (`/ws/arena/{roomCode}?token=...`) matching `ArenaRoomView.vue` expectations.
- [x] `wails3 task check` (from `app/`) exits with code `0`.
- [x] `.tickets/054-complete-http-adapter-domain-modules/changelog.md` exists and is populated.
