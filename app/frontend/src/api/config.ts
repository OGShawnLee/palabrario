import { Capacitor } from "@capacitor/core"

export type APIMode = "auto" | "wails" | "http" | "mock"

function isForcedMode(value: unknown): value is "wails" | "http" | "mock" {
  return value === "wails" || value === "http" || value === "mock"
}

export function isWailsRuntime(): boolean {
  if (typeof window === "undefined") return false
  const w = window as unknown as {
    chrome?: { webview?: { postMessage?: unknown } }
    webkit?: { messageHandlers?: { external?: { postMessage?: unknown } } }
    wails?: { invoke?: unknown }
    _wails?: { environment?: { OS?: unknown } }
  }
  return (
    typeof w.chrome?.webview?.postMessage === "function" ||
    typeof w.webkit?.messageHandlers?.external?.postMessage === "function" ||
    typeof w.wails?.invoke === "function" ||
    typeof w._wails?.environment?.OS === "string"
  )
}

export function isCapacitorRuntime(): boolean {
  if (typeof window === "undefined") return false
  try {
    return Capacitor.isNativePlatform()
  } catch {
    return false
  }
}

/** Final adapter kind resolved from VITE_API_MODE or runtime auto-detection. */
export function resolveAdapterKind(): "wails" | "http" | "mock" {
  const envMode: unknown = import.meta.env.VITE_API_MODE
  if (isForcedMode(envMode)) return envMode
  if (isWailsRuntime()) return "wails"
  return "http"
}
