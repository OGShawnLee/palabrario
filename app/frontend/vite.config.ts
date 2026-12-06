import Vue from "@vitejs/plugin-vue"
import UnoCSS from "unocss/vite"
import Wails from "@wailsio/runtime/plugins/vite"
import path from "node:path"
import { fileURLToPath } from "node:url"
import { defineConfig } from "vite"

const currentDir = import.meta.dirname ?? path.dirname(fileURLToPath(import.meta.url))

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    Vue(),
    UnoCSS(),
    Wails("./bindings"),
  ],
  resolve: {
    alias: {
      "@": path.resolve(currentDir, "./src"),
      "@bindings": path.resolve(currentDir, "./bindings"),
    },
  },
  server: {
    host: process.env.VITE_DEV_HOST || "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    proxy: {
      "/api/v1/images": {
        target: "http://127.0.0.1:8002",
        changeOrigin: true,
      },
      "/api": {
        target: "http://127.0.0.1:8000",
        changeOrigin: true,
      },
      "/uploads": {
        target: "http://127.0.0.1:8002",
        changeOrigin: true,
      },
      "/ws": {
        target: "ws://127.0.0.1:8001",
        ws: true,
        changeOrigin: true,
      },
    },
  },
})
