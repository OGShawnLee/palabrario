import { Preferences } from "@capacitor/preferences"
import { isCapacitorRuntime } from "@/api/config"
import type { AuthResponse } from "@bindings/palabrario/pkg/models/index.js"

const REFRESH_TOKEN_STORAGE_KEY = "palabrario_refresh_token"
export const SERVER_URL_STORAGE_KEY = "palabrario_server_url"
const DEFAULT_EXPIRED_MESSAGE = "Your session has expired. Please sign in again."

function normalizeBaseUrl(raw: unknown): string {
  if (typeof raw !== "string") return ""
  return raw.trim().replace(/\/+$/, "")
}

function normalizePath(path: string): string {
  return path.startsWith("/") ? path : `/${path}`
}

function toWsBaseUrl(raw: string): string {
  const clean = normalizeBaseUrl(raw)
  if (!clean) return ""
  if (/^https:\/\//i.test(clean)) {
    return `wss://${clean.slice(8)}`
  }
  if (/^http:\/\//i.test(clean)) {
    return `ws://${clean.slice(7)}`
  }
  return clean
}

export function getServerUrlOverride(): string {
  try {
    if (typeof localStorage !== "undefined") {
      return normalizeBaseUrl(localStorage.getItem(SERVER_URL_STORAGE_KEY))
    }
  } catch {
    // localStorage may be unavailable.
  }
  return ""
}

export function setServerUrlOverride(url: string): void {
  const clean = normalizeBaseUrl(url)
  try {
    if (typeof localStorage !== "undefined") {
      if (clean) {
        localStorage.setItem(SERVER_URL_STORAGE_KEY, clean)
      } else {
        localStorage.removeItem(SERVER_URL_STORAGE_KEY)
      }
    }
  } catch {
    // localStorage may be unavailable.
  }
}

export function clearServerUrlOverride(): void {
  try {
    if (typeof localStorage !== "undefined") {
      localStorage.removeItem(SERVER_URL_STORAGE_KEY)
    }
  } catch {
    // localStorage may be unavailable.
  }
}

export function buildCoreUrl(path: string): string {
  const base =
    getServerUrlOverride() ||
    normalizeBaseUrl(import.meta.env.VITE_CORE_API_URL) ||
    normalizeBaseUrl(import.meta.env.VITE_SERVER_URL)
  return `${base}${normalizePath(path)}`
}

export function buildImageUrl(path: string): string {
  const base =
    getServerUrlOverride() ||
    normalizeBaseUrl(import.meta.env.VITE_IMAGE_API_URL) ||
    normalizeBaseUrl(import.meta.env.VITE_SERVER_URL)
  return `${base}${normalizePath(path)}`
}

export function buildRealtimeWsUrl(path: string): string {
  const normalized = normalizePath(path)
  const wsBase =
    toWsBaseUrl(getServerUrlOverride()) ||
    normalizeBaseUrl(import.meta.env.VITE_REALTIME_WS_URL) ||
    toWsBaseUrl(normalizeBaseUrl(import.meta.env.VITE_SERVER_URL))
  if (wsBase) {
    return `${wsBase}${normalized}`
  }
  if (typeof window !== "undefined") {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:"
    return `${protocol}//${window.location.host}${normalized}`
  }
  return normalized
}

export class HTTPAPIError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = "APIError"
    this.status = status
    this.code = code
  }
}

export type { HTTPAPIError as APIError }

// Access token lives strictly in RAM; never persisted to disk.
let accessToken = ""
let refreshInFlight: Promise<AuthResponse | null> | null = null
const sessionExpiredListeners = new Set<(reason: string) => void>()

export function getAccessToken(): string {
  return accessToken
}

export function subscribeSessionExpired(callback: (reason: string) => void): () => void {
  sessionExpiredListeners.add(callback)
  return () => {
    sessionExpiredListeners.delete(callback)
  }
}

function notifySessionExpired(reason: string): void {
  const message = reason.trim().length > 0 ? reason : DEFAULT_EXPIRED_MESSAGE
  for (const listener of sessionExpiredListeners) {
    try {
      listener(message)
    } catch {
      // Isolate listener errors so all subscribers receive the notification.
    }
  }
}

export async function getRefreshToken(): Promise<string> {
  if (isCapacitorRuntime()) {
    const { value } = await Preferences.get({ key: REFRESH_TOKEN_STORAGE_KEY })
    return value?.trim() ?? ""
  }
  try {
    if (typeof localStorage !== "undefined") {
      return localStorage.getItem(REFRESH_TOKEN_STORAGE_KEY)?.trim() ?? ""
    }
  } catch {
    // localStorage may be unavailable.
  }
  return ""
}

async function persistRefreshToken(token: string): Promise<void> {
  const clean = token.trim()
  if (isCapacitorRuntime()) {
    if (clean) {
      await Preferences.set({ key: REFRESH_TOKEN_STORAGE_KEY, value: clean })
    } else {
      await Preferences.remove({ key: REFRESH_TOKEN_STORAGE_KEY })
    }
    return
  }
  try {
    if (typeof localStorage !== "undefined") {
      if (clean) {
        localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, clean)
      } else {
        localStorage.removeItem(REFRESH_TOKEN_STORAGE_KEY)
      }
    }
  } catch {
    // localStorage may be unavailable.
  }
}

export async function updateSessionTokens(newAccessToken: string, newRefreshToken: string): Promise<void> {
  accessToken = newAccessToken.trim()
  await persistRefreshToken(newRefreshToken)
}

export async function clearSessionTokens(): Promise<void> {
  accessToken = ""
  await persistRefreshToken("")
}

async function parseAPIError(response: Response): Promise<HTTPAPIError> {
  let code = `HTTP_${response.status}`
  let message = response.statusText || "Request failed."

  try {
    const body = (await response.json()) as {
      code?: unknown
      error?: unknown
      message?: unknown
    }
    if (typeof body?.code === "string" && body.code.trim().length > 0) {
      code = body.code.trim()
    }
    if (typeof body?.error === "string" && body.error.trim().length > 0) {
      message = body.error.trim()
    } else if (typeof body?.message === "string" && body.message.trim().length > 0) {
      message = body.message.trim()
    }
  } catch {
    // Response body may be empty or non-JSON; keep HTTP status fallback.
  }

  return new HTTPAPIError(response.status, code, message)
}

export async function refreshSessionSingleFlight(staleAccessToken?: string): Promise<AuthResponse | null> {
  if (staleAccessToken !== undefined) {
    if (staleAccessToken === "" && accessToken !== "") {
      return null
    }
    if (staleAccessToken !== "" && accessToken !== "" && accessToken !== staleAccessToken) {
      return null
    }
  }

  if (refreshInFlight) {
    return refreshInFlight
  }

  refreshInFlight = (async (): Promise<AuthResponse | null> => {
    const refreshToken = await getRefreshToken()
    if (!refreshToken) {
      await clearSessionTokens()
      notifySessionExpired(DEFAULT_EXPIRED_MESSAGE)
      throw new HTTPAPIError(401, "UNAUTHORIZED", DEFAULT_EXPIRED_MESSAGE)
    }

    let response: Response
    try {
      response = await fetch(buildCoreUrl("/api/v1/auth/refresh"), {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Accept: "application/json",
        },
        body: JSON.stringify({ refresh_token: refreshToken }),
      })
    } catch {
      throw new HTTPAPIError(
        0,
        "NETWORK_ERROR",
        "Unable to reach the Palabrario server. Please check your connection.",
      )
    }

    if (!response.ok) {
      const apiErr = await parseAPIError(response)
      if (response.status === 401 || response.status === 403) {
        await clearSessionTokens()
        notifySessionExpired(apiErr.message)
      }
      throw apiErr
    }

    const authResp = (await response.json()) as AuthResponse
    await updateSessionTokens(authResp.token ?? "", authResp.refresh_token ?? "")
    return authResp
  })().finally(() => {
    refreshInFlight = null
  })

  return refreshInFlight
}

export interface RequestJSONOptions extends RequestInit {
  baseUrl?: "core" | "image"
  skipAuth?: boolean
  retryOnUnauthorized?: boolean
}

export async function requestJSON<T>(path: string, options: RequestJSONOptions = {}): Promise<T> {
  const {
    baseUrl = "core",
    skipAuth = false,
    retryOnUnauthorized = true,
    headers: customHeaders,
    ...fetchInit
  } = options

  const url = baseUrl === "image" ? buildImageUrl(path) : buildCoreUrl(path)
  const headers = new Headers(customHeaders)
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json")
  }
  if (
    fetchInit.body !== undefined &&
    !(fetchInit.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json")
  }

  const sentToken = !skipAuth ? accessToken : ""
  const tokenWasSent = sentToken.length > 0
  if (tokenWasSent) {
    headers.set("Authorization", `Bearer ${sentToken}`)
  }

  let response: Response
  try {
    response = await fetch(url, {
      ...fetchInit,
      headers,
    })
  } catch {
    throw new HTTPAPIError(
      0,
      "NETWORK_ERROR",
      "Unable to reach the Palabrario server. Please check your connection.",
    )
  }

  if (!response.ok) {
    const apiErr = await parseAPIError(response)
    const isRefreshEndpoint = normalizePath(path) === "/api/v1/auth/refresh"

    if (response.status === 401) {
      if (retryOnUnauthorized && tokenWasSent && !isRefreshEndpoint && (await getRefreshToken())) {
        await refreshSessionSingleFlight(sentToken)
        return requestJSON<T>(path, {
          ...options,
          retryOnUnauthorized: false,
        })
      }
      if (tokenWasSent) {
        await clearSessionTokens()
        notifySessionExpired(apiErr.message)
      }
    } else if (response.status === 403 && apiErr.code === "ACCOUNT_SUSPENDED") {
      await clearSessionTokens()
      notifySessionExpired(apiErr.message)
    }

    throw apiErr
  }

  if (response.status === 204) {
    return undefined as T
  }

  return (await response.json()) as T
}
