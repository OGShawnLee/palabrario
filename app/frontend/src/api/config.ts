import { Capacitor } from "@capacitor/core"

export type APIMode = "auto" | "wails" | "http" | "mock"

export const API_MODE_STORAGE_KEY = "palabrario_api_mode"

function isForcedMode(value: unknown): value is "wails" | "http" | "mock" {
  return value === "wails" || value === "http" || value === "mock"
}

/**
 * Resolution order:
 * 1. `?api=` URL query param (`wails` | `http` | `mock` persists to localStorage; `auto` clears it)
 * 2. localStorage "palabrario_api_mode" ("wails" | "http" | "mock")
 * 3. VITE_API_MODE build-time variable ("wails" | "http" | "mock")
 * 4. "auto" (WailsAdapter inside Wails, HTTPAdapter otherwise)
 */
export function resolveAPIMode(): APIMode {
  let clearedByQuery = false
  try {
    if (typeof window !== "undefined" && typeof window.location?.search === "string") {
      const param = new URLSearchParams(window.location.search).get("api")
      if (param === "auto") {
        clearedByQuery = true
        try {
          if (typeof localStorage !== "undefined") {
            localStorage.removeItem(API_MODE_STORAGE_KEY)
          }
        } catch {
          // localStorage may be unavailable; fall through.
        }
      } else if (isForcedMode(param)) {
        try {
          if (typeof localStorage !== "undefined") {
            localStorage.setItem(API_MODE_STORAGE_KEY, param)
          }
        } catch {
          // localStorage may be unavailable; still return query override.
        }
        return param
      }
    }
  } catch {
    // window.location or URLSearchParams may be unavailable; fall through.
  }

  if (!clearedByQuery) {
    try {
      if (typeof localStorage !== "undefined") {
        const saved = localStorage.getItem(API_MODE_STORAGE_KEY)
        if (isForcedMode(saved)) return saved
      }
    } catch {
      // localStorage may be unavailable; fall through.
    }
  }

  const envMode: unknown = import.meta.env.VITE_API_MODE
  if (isForcedMode(envMode)) return envMode

  return "auto"
}

export function isWailsRuntime(): boolean {
  if (typeof window === "undefined") return false
  const w = window as unknown as { wails?: unknown; _wails?: unknown }
  return w.wails !== undefined || w._wails !== undefined
}

export function isCapacitorRuntime(): boolean {
  if (typeof window === "undefined") return false
  try {
    return Capacitor.isNativePlatform()
  } catch {
    return false
  }
}

/** Final adapter kind after applying auto-detection. */
export function resolveAdapterKind(): "wails" | "http" | "mock" {
  const mode = resolveAPIMode()
  if (isForcedMode(mode)) return mode
  if (isWailsRuntime()) return "wails"
  return "http"
}
