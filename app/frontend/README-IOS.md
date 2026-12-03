# Palabrario iOS & LAN Testing Guide

## 1. Fast LAN Testing on iPhone Safari

Use the Vite LAN dev server when iterating locally from Windows/Linux without building an `.ipa`:

1. Ensure the backend services (`core-service` on `:8000`, `realtime-service` on `:8001`, `image-service` on `:8002`) are running (e.g., `vagrant up`).
2. Start the frontend LAN server:
   ```bash
   bun run --cwd app/frontend dev:lan
   ```
   `.env.lan` sets `VITE_API_MODE=http`, and `vite.config.ts` binds `0.0.0.0:9245` while proxying `/api`, `/uploads`, and `/ws` to `127.0.0.1`.
3. On your iPhone (connected to the same Wi-Fi network), open Safari and navigate to:
   ```text
   http://<YOUR-LAN-IP>:9245
   ```
   (Tip: in Safari, tap **Share -> Add to Home Screen** for a full-screen PWA-like test shell.)

---

## 2. Building & Sideloading Unsigned `Palabrario.ipa`

The repository includes a GitHub Actions workflow ([`.github/workflows/ios-ipa.yml`](../../.github/workflows/ios-ipa.yml)) that builds an **unsigned** `Palabrario.ipa` on `macos-latest`—no local Mac or paid Apple Developer account is required.

### Triggering the Workflow

1. Open the repository on GitHub and go to **Actions -> Build Unsigned iOS IPA**.
2. Click **Run workflow**.
3. Optionally provide build-time endpoint URLs if not using a reverse proxy:
   - `core_api_url` (e.g. `http://192.168.1.50:8000` or `https://api.palabrario.app`)
   - `realtime_ws_url` (e.g. `ws://192.168.1.50:8001` or `wss://ws.palabrario.app`)
   - `image_api_url` (e.g. `http://192.168.1.50:8002` or `https://img.palabrario.app`)
4. Once the workflow completes, download the **`Palabrario-unsigned-ipa`** artifact and extract `Palabrario.ipa`.

### Installing on iPhone

- **Sideloadly (Windows / macOS):**
  1. Connect your iPhone via USB (or Wi-Fi sync), open Sideloadly, and drag `Palabrario.ipa` into the IPA slot.
  2. Enter your free Apple ID, click **Start**, and trust the developer certificate on your iPhone under **Settings -> General -> VPN & Device Management**.
- **SideStore / AltStore:**
  1. Import `Palabrario.ipa` directly in SideStore or AltStore on your iPhone (or via AltServer).
  2. Free Apple ID certificates expire every 7 days; SideStore/AltStore can refresh them automatically over Wi-Fi.
