# 061 — Phase 1C: Smart API Mode Resolution (`http` Default + `?api=` Toggle) & Vagrant Caddy Port

| Field | Value |
| :--- | :--- |
| **ID** | `061` |
| **Status** | `completed` |
| **Model** | Gemini 4 Hydrogen, `thought_level: medium` (`gemini-4-hydrogen`) |
| **Role** | Frontend & DevOps Implementer (`implementation`) |
| **Spec** | [spec.md](spec.md) |

## Scope

May create, edit, or delete:
- Edit: `app/frontend/src/api/config.ts`, `app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`, `app/frontend/package.json`, `Vagrantfile`
- Create: `app/frontend/.env.mock`, `.tickets/061-smart-api-mode-resolution-and-vagrant-caddy-port/changelog.md`
- Delete: `app/frontend/.env.lan` (no longer needed since `"http"` is now the browser default)

Must not touch:
- Any Vue views/components, Go backend files, `uno.config.ts`, `.routing/`, `.agents/`, `MOCK-ENTRY.md`
- **No role may commit, push, or merge without explicit user authorization.** Do not run `git commit`, `git push`, or `git merge`.

## Inputs (Raw Material First)

- [app/frontend/src/api/config.ts](../../app/frontend/src/api/config.ts)
- [app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts](../../app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts#L1-L80)
- [app/frontend/package.json](../../app/frontend/package.json)
- [Vagrantfile](../../Vagrantfile#L10-L25)

## Task

1. **Upgrade `resolveAPIMode()` & `resolveAdapterKind()` (`app/frontend/src/api/config.ts`):**
   - Check URL query parameter `?api=` from `window.location.search` (guarded with `typeof window !== "undefined"` and `try/catch`):
     - If `?api=auto`: remove `API_MODE_STORAGE_KEY` from `localStorage` and fall through to `VITE_API_MODE` / `"auto"`.
     - If `?api=wails|http|mock`: persist that value to `localStorage.setItem(API_MODE_STORAGE_KEY, val)` (guarded) and return it immediately.
   - Keep precedence: `?api=` query param $\to$ `localStorage` `palabrario_api_mode` $\to$ `import.meta.env.VITE_API_MODE` $\to$ `"auto"`.
   - In `resolveAdapterKind()`:
     - If forced (`"wails" | "http" | "mock"`), return it.
     - If `isWailsRuntime()`, return `"wails"`.
     - Otherwise (Capacitor, iPhone PWA, Azure Caddy, local `vite dev`), return **`"http"`** (never silently fall back to `"mock"`).

2. **Clean Vite Dev Scripts (`app/frontend/package.json`, `.env.mock`, remove `.env.lan`):**
   - Delete `app/frontend/.env.lan`.
   - Create `app/frontend/.env.mock` containing `VITE_API_MODE=mock`.
   - In `app/frontend/package.json`:
     - Update `"dev:lan"` to `"vite --host 0.0.0.0"` (uses `"http"` default cleanly).
     - Add `"dev:mock": "vite --mode mock"`.

3. **Update Unit Tests (`app/frontend/src/api/live/http/__tests__/http.adapter.spec.ts`):**
   - Update the `"auto"` default test so plain browser (no Wails, no Capacitor) resolves to `"http"` (not `"mock"`).
   - Add tests verifying `?api=mock` persists to `localStorage` and returns `"mock"`, and `?api=auto` clears `localStorage` and falls back to `"http"` (clean up `window.location` / globals in `afterEach`).

4. **Forward Caddy Port in `Vagrantfile`:**
   - Add `config.vm.network "forwarded_port", guest: 8080, host: 8080  # caddy gateway` alongside the existing forwarded ports (`8000`–`5433`).

## Pitfalls & Non-Goals
- **Keep `config.ts` SSR/Bun-test safe:** Guard `window`, `window.location`, and `localStorage` accesses so `bun test` never throws when `window` is undefined or stubbed without `location`.
- **Keep `isCapacitorRuntime()` exported** (used by `http.client.ts` for `@capacitor/preferences`).
- **Do not run `git commit`, `git push`, or `git merge`.**

## Verification

All executable checks in [spec.md](spec.md) must pass.

## Change log

Write `.tickets/061-smart-api-mode-resolution-and-vagrant-caddy-port/changelog.md` (max 30 lines):
- **Files Changed:** concise list.
- **Verification:** exact commands + exit codes.
