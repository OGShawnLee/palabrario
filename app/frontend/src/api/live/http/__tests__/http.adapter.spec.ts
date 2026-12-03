import { Capacitor } from "@capacitor/core"
// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { afterEach, beforeEach, describe, expect, spyOn, test } from "bun:test"
import {
  API_MODE_STORAGE_KEY,
  resolveAdapterKind,
} from "@/api/config"
import { HTTPAdapter } from "@/api/live/http/http.adapter"
import {
  buildCoreUrl,
  buildImageUrl,
  buildRealtimeWsUrl,
  clearServerUrlOverride,
  clearSessionTokens,
  getAccessToken,
  getRefreshToken,
  getServerUrlOverride,
  HTTPAPIError,
  requestJSON,
  SERVER_URL_STORAGE_KEY,
  setServerUrlOverride,
  subscribeSessionExpired,
  updateSessionTokens,
} from "@/api/live/http/http.client"

function createMemoryStorage(): Storage {
  const store = new Map<string, string>()
  return {
    get length() {
      return store.size
    },
    clear() {
      store.clear()
    },
    getItem(key: string) {
      return store.get(key) ?? null
    },
    key(index: number) {
      return Array.from(store.keys())[index] ?? null
    },
    removeItem(key: string) {
      store.delete(key)
    },
    setItem(key: string, value: string) {
      store.set(key, String(value))
    },
  }
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}

const originalFetch = globalThis.fetch
const originalWindow = (globalThis as { window?: unknown }).window
const originalLocalStorage = (globalThis as { localStorage?: Storage }).localStorage
const envObj = import.meta.env as Record<string, unknown>
const originalViteApiMode = envObj.VITE_API_MODE

let isNativeSpy: ReturnType<typeof spyOn> | null = null

beforeEach(async () => {
  const storage = createMemoryStorage()
  ;(globalThis as unknown as { localStorage: Storage }).localStorage = storage
  ;(globalThis as unknown as { window: Record<string, unknown> }).window = {
    location: { protocol: "http:", host: "localhost:9245" },
  }
  envObj.VITE_API_MODE = undefined
  isNativeSpy = spyOn(Capacitor, "isNativePlatform").mockReturnValue(false)
  await clearSessionTokens()
})

afterEach(async () => {
  isNativeSpy?.mockRestore()
  isNativeSpy = null
  globalThis.fetch = originalFetch
  envObj.VITE_API_MODE = originalViteApiMode
  if (originalWindow === undefined) {
    delete (globalThis as { window?: unknown }).window
  } else {
    ;(globalThis as { window?: unknown }).window = originalWindow
  }
  if (originalLocalStorage === undefined) {
    delete (globalThis as { localStorage?: Storage }).localStorage
  } else {
    ;(globalThis as { localStorage?: Storage }).localStorage = originalLocalStorage
  }
  await clearSessionTokens()
})

describe("resolveAdapterKind()", () => {
  test("returns forced mode from localStorage over VITE_API_MODE and runtime", () => {
    envObj.VITE_API_MODE = "mock"
    ;(globalThis as unknown as { window: Record<string, unknown> }).window.wails = {}
    localStorage.setItem(API_MODE_STORAGE_KEY, "http")
    expect(resolveAdapterKind()).toBe("http")

    localStorage.setItem(API_MODE_STORAGE_KEY, "wails")
    expect(resolveAdapterKind()).toBe("wails")

    localStorage.setItem(API_MODE_STORAGE_KEY, "mock")
    expect(resolveAdapterKind()).toBe("mock")
  })

  test("falls back to VITE_API_MODE when localStorage has no forced mode", () => {
    envObj.VITE_API_MODE = "http"
    expect(resolveAdapterKind()).toBe("http")

    envObj.VITE_API_MODE = "wails"
    expect(resolveAdapterKind()).toBe("wails")

    envObj.VITE_API_MODE = "mock"
    expect(resolveAdapterKind()).toBe("mock")
  })

  test("auto-detects wails or defaults to http in browser/capacitor when no override is set", () => {
    expect(resolveAdapterKind()).toBe("http")

    isNativeSpy?.mockReturnValue(true)
    expect(resolveAdapterKind()).toBe("http")

    isNativeSpy?.mockReturnValue(false)
    ;(globalThis as unknown as { window: Record<string, unknown> }).window.wails = {}
    expect(resolveAdapterKind()).toBe("wails")
  })

  test("persists ?api=mock query param to localStorage and resolves to mock", () => {
    ;(globalThis as unknown as { window: Record<string, unknown> }).window.location = {
      protocol: "http:",
      host: "localhost:5173",
      search: "?api=mock",
    }

    expect(resolveAdapterKind()).toBe("mock")
    expect(localStorage.getItem(API_MODE_STORAGE_KEY)).toBe("mock")
  })

  test("clears localStorage on ?api=auto query param and falls back to http", () => {
    localStorage.setItem(API_MODE_STORAGE_KEY, "mock")
    ;(globalThis as unknown as { window: Record<string, unknown> }).window.location = {
      protocol: "http:",
      host: "localhost:5173",
      search: "?api=auto",
    }

    expect(resolveAdapterKind()).toBe("http")
    expect(localStorage.getItem(API_MODE_STORAGE_KEY)).toBeNull()
  })
})

describe("HTTPAdapter requestJSON & auth lifecycle", () => {
  test("performs single-flight 401 refresh across concurrent requests (only 1 /api/v1/auth/refresh call)", async () => {
    await updateSessionTokens("stale-access", "valid-refresh")

    let refreshCount = 0
    let dataCallCount = 0

    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url
      const headers = new Headers(init?.headers)

      if (url.endsWith("/api/v1/auth/refresh")) {
        refreshCount += 1
        // Yield a microtask so concurrent callers all hit the in-flight promise.
        await Promise.resolve()
        return jsonResponse(200, {
          token: "fresh-access",
          refresh_token: "fresh-refresh",
          user: { id: 1, username: "maria" },
        })
      }

      if (url.endsWith("/api/v1/collections")) {
        dataCallCount += 1
        if (headers.get("Authorization") === "Bearer stale-access") {
          return jsonResponse(401, { code: "UNAUTHORIZED", error: "Token expired" })
        }
        if (headers.get("Authorization") === "Bearer fresh-access") {
          return jsonResponse(200, [{ id: 42, title: "Modismos" }])
        }
      }

      return jsonResponse(500, { code: "UNEXPECTED", error: `Unexpected URL: ${url}` })
    }) as typeof fetch

    const results = await Promise.all([
      requestJSON<Array<{ id: number; title: string }>>("/api/v1/collections"),
      requestJSON<Array<{ id: number; title: string }>>("/api/v1/collections"),
      requestJSON<Array<{ id: number; title: string }>>("/api/v1/collections"),
    ])

    expect(refreshCount).toBe(1)
    expect(dataCallCount).toBe(6)
    expect(getAccessToken()).toBe("fresh-access")
    expect(await getRefreshToken()).toBe("fresh-refresh")
    for (const res of results) {
      expect(res).toEqual([{ id: 42, title: "Modismos" }])
    }
  })

  test("evicts session and notifies subscribeSessionExpired on 403 ACCOUNT_SUSPENDED", async () => {
    await updateSessionTokens("active-access", "active-refresh")

    const reasons: string[] = []
    const unsubscribe = subscribeSessionExpired((reason) => {
      reasons.push(reason)
    })

    globalThis.fetch = (async () =>
      jsonResponse(403, {
        code: "ACCOUNT_SUSPENDED",
        error: "Your account has been suspended.",
      })) as typeof fetch

    try {
      await expect(requestJSON("/api/v1/auth/me")).rejects.toMatchObject({
        name: "APIError",
        status: 403,
        code: "ACCOUNT_SUSPENDED",
        message: "Your account has been suspended.",
      })
      expect(getAccessToken()).toBe("")
      expect(await getRefreshToken()).toBe("")
      expect(reasons).toEqual(["Your account has been suspended."])
    } finally {
      unsubscribe()
    }
  })

  test("evicts session and notifies subscribeSessionExpired when 401 refresh fails", async () => {
    await updateSessionTokens("expired-access", "expired-refresh")

    const reasons: string[] = []
    const unsubscribe = subscribeSessionExpired((reason) => {
      reasons.push(reason)
    })

    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url
      if (url.endsWith("/api/v1/auth/refresh")) {
        return jsonResponse(401, {
          code: "REFRESH_EXPIRED",
          error: "Refresh token has expired.",
        })
      }
      return jsonResponse(401, { code: "UNAUTHORIZED", error: "Access token expired." })
    }) as typeof fetch

    try {
      await expect(requestJSON("/api/v1/auth/me")).rejects.toMatchObject({
        name: "APIError",
        status: 401,
        code: "REFRESH_EXPIRED",
        message: "Refresh token has expired.",
      })
      expect(getAccessToken()).toBe("")
      expect(await getRefreshToken()).toBe("")
      expect(reasons).toEqual(["Refresh token has expired."])
    } finally {
      unsubscribe()
    }
  })

  test("maps 404 to null while preserving 403 and 409 APIError code/message", async () => {
    const adapter = new HTTPAdapter()
    await updateSessionTokens("valid-access", "valid-refresh")

    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url
      if (url.endsWith("/api/v1/users/u/ghost")) {
        return jsonResponse(404, { code: "NOT_FOUND", error: "User not found" })
      }
      if (url.endsWith("/api/v1/collections/999")) {
        return jsonResponse(404, { code: "NOT_FOUND", error: "Collection not found" })
      }
      if (url.endsWith("/api/v1/collections/10")) {
        return jsonResponse(403, { code: "FORBIDDEN", error: "Private collection" })
      }
      if (url.endsWith("/api/v1/collections")) {
        return jsonResponse(409, { code: "CONFLICT", error: "Duplicate collection title" })
      }
      return jsonResponse(500, { code: "ERR", error: "Unexpected" })
    }) as typeof fetch

    expect(await adapter.auth.getPublicProfileByUsername("ghost")).toBeNull()
    expect(await adapter.studio.getCollection(999)).toBeNull()

    try {
      await adapter.studio.getCollection(10)
      throw new Error("Expected 403 error")
    } catch (err) {
      expect(err).toBeInstanceOf(HTTPAPIError)
      const apiErr = err as HTTPAPIError
      expect(apiErr.name).toBe("APIError")
      expect(apiErr.status).toBe(403)
      expect(apiErr.code).toBe("FORBIDDEN")
      expect(apiErr.message).toBe("Private collection")
    }

    try {
      await adapter.studio.createCollection({
        title: "Existing",
        description: "",
        region_names: [],
      } as never)
      throw new Error("Expected 409 error")
    } catch (err) {
      expect(err).toBeInstanceOf(HTTPAPIError)
      const apiErr = err as HTTPAPIError
      expect(apiErr.name).toBe("APIError")
      expect(apiErr.status).toBe(409)
      expect(apiErr.code).toBe("CONFLICT")
      expect(apiErr.message).toBe("Duplicate collection title")
    }
  })
})

describe("HTTPMediaAdapter FormData upload", () => {
  test("uploads image bytes as FormData with Bearer token and returns ImageUploadResponse", async () => {
    const adapter = new HTTPAdapter()
    await updateSessionTokens("media-access", "media-refresh")

    const captured: {
      url: string
      method: string
      auth: string
      contentType: string | null
      category: FormDataEntryValue | null
      file: FormDataEntryValue | null
    } = {
      url: "",
      method: "",
      auth: "",
      contentType: null,
      category: null,
      file: null,
    }

    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      captured.url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url
      captured.method = init?.method ?? ""
      const headers = new Headers(init?.headers)
      captured.auth = headers.get("Authorization") ?? ""
      captured.contentType = headers.get("Content-Type")

      if (init?.body instanceof FormData) {
        captured.category = init.body.get("category")
        captured.file = init.body.get("file")
      }

      return jsonResponse(200, {
        url: "/uploads/avatar/photo.png",
        key: "avatar/photo.png",
      })
    }) as typeof fetch

    const result = await adapter.media.uploadImage("avatar", "photo.png", [137, 80, 78, 71])

    expect(captured.url).toBe("/api/v1/images/upload")
    expect(captured.method).toBe("POST")
    expect(captured.auth).toBe("Bearer media-access")
    // Content-Type must NOT be forced to application/json for FormData bodies.
    expect(captured.contentType).toBeNull()
    expect(captured.category).toBe("avatar")
    expect(captured.file).toBeInstanceOf(Blob)
    if (!(captured.file instanceof Blob)) {
      throw new Error("Expected uploaded file to be a Blob")
    }
    expect((captured.file as File).name).toBe("photo.png")
    expect(captured.file.size).toBe(4)
    expect(result).toEqual({
      url: "/uploads/avatar/photo.png",
      key: "avatar/photo.png",
    })
  })

  test("rejects invalid media category before making a network request", async () => {
    const adapter = new HTTPAdapter()
    await expect(
      adapter.media.uploadImage("invalid" as never, "photo.png", [1, 2, 3]),
    ).rejects.toThrow("Invalid category; must be 'avatar', 'credentials', 'word', or 'sense'.")
  })
})

describe("single SERVER_URL and runtime override", () => {
  test("setServerUrlOverride trims trailing slashes and derives wss:// from https://", () => {
    setServerUrlOverride("  https://palabrario.eastus.cloudapp.azure.com///  ")
    expect(getServerUrlOverride()).toBe("https://palabrario.eastus.cloudapp.azure.com")
    expect(localStorage.getItem(SERVER_URL_STORAGE_KEY)).toBe(
      "https://palabrario.eastus.cloudapp.azure.com",
    )
    expect(buildCoreUrl("/api/v1/auth/me")).toBe(
      "https://palabrario.eastus.cloudapp.azure.com/api/v1/auth/me",
    )
    expect(buildImageUrl("/api/v1/images/upload")).toBe(
      "https://palabrario.eastus.cloudapp.azure.com/api/v1/images/upload",
    )
    expect(buildRealtimeWsUrl("/ws/arena")).toBe(
      "wss://palabrario.eastus.cloudapp.azure.com/ws/arena",
    )
  })

  test("setServerUrlOverride derives ws:// from http://", () => {
    setServerUrlOverride("http://192.168.1.42:8080/")
    expect(buildCoreUrl("api/v1/dictionary/word-of-the-day")).toBe(
      "http://192.168.1.42:8080/api/v1/dictionary/word-of-the-day",
    )
    expect(buildRealtimeWsUrl("/ws/arena")).toBe("ws://192.168.1.42:8080/ws/arena")
  })

  test("clearServerUrlOverride falls back to VITE_SERVER_URL and then same-origin/window.location", () => {
    const originalViteServerUrl = envObj.VITE_SERVER_URL
    try {
      setServerUrlOverride("https://override.example.com")
      envObj.VITE_SERVER_URL = "https://env.example.com/"
      expect(buildCoreUrl("/api/v1/health")).toBe("https://override.example.com/api/v1/health")

      clearServerUrlOverride()
      expect(getServerUrlOverride()).toBe("")
      expect(buildCoreUrl("/api/v1/health")).toBe("https://env.example.com/api/v1/health")
      expect(buildImageUrl("/api/v1/images/upload")).toBe(
        "https://env.example.com/api/v1/images/upload",
      )
      expect(buildRealtimeWsUrl("/ws/arena")).toBe("wss://env.example.com/ws/arena")

      delete envObj.VITE_SERVER_URL
      expect(buildCoreUrl("/api/v1/health")).toBe("/api/v1/health")
      expect(buildRealtimeWsUrl("/ws/arena")).toBe("ws://localhost:9245/ws/arena")
    } finally {
      if (originalViteServerUrl === undefined) {
        delete envObj.VITE_SERVER_URL
      } else {
        envObj.VITE_SERVER_URL = originalViteServerUrl
      }
    }
  })
})
