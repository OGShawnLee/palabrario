// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { describe, expect, it } from "bun:test"
import { useAsyncResource } from "../useAsyncResource"

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

describe("useAsyncResource", () => {
  it("transitions idle -> loading -> ready on initial load", async () => {
    const res = useAsyncResource<{ id: number; name: string }>()
    expect(res.status.value).toBe("idle")
    expect(res.data.value).toBeNull()
    expect(res.isInitialLoading.value).toBe(false)
    expect(res.isReady.value).toBe(false)

    const d = deferred<{ id: number; name: string }>()
    const pending = res.load(() => d.promise)

    expect(res.status.value).toBe("loading")
    expect(res.isInitialLoading.value).toBe(true)
    expect(res.isRefreshing.value).toBe(false)
    expect(res.isReady.value).toBe(false)

    d.resolve({ id: 1, name: "Sobremesa" })
    const result = await pending

    expect(result).toEqual({ id: 1, name: "Sobremesa" })
    expect(res.status.value).toBe("ready")
    expect(res.data.value).toEqual({ id: 1, name: "Sobremesa" })
    expect(res.error.value).toBeNull()
    expect(res.isInitialLoading.value).toBe(false)
    expect(res.isReady.value).toBe(true)
  })

  it("transitions to not_found when fetcher returns null", async () => {
    const res = useAsyncResource<{ id: number }>({ id: 1 })
    const result = await res.load(async () => null)

    expect(result).toBeNull()
    expect(res.status.value).toBe("not_found")
    expect(res.data.value).toBeNull()
    expect(res.error.value).toBeNull()
    expect(res.isReady.value).toBe(false)
  })

  it("transitions to error and clears data on initial load failure", async () => {
    const res = useAsyncResource<{ id: number }>()
    const result = await res.load(
      async () => {
        throw new Error("Network timeout")
      },
      { fallbackError: "Fallback" },
    )

    expect(result).toBeNull()
    expect(res.status.value).toBe("error")
    expect(res.data.value).toBeNull()
    expect(res.error.value).toBe("Network timeout")
    expect(res.isReady.value).toBe(false)
  })

  it("preserves data and keeps isReady true during in-place refresh", async () => {
    const res = useAsyncResource<{ id: number; title: string }>({ id: 1, title: "Initial" })
    const d = deferred<{ id: number; title: string }>()

    const pending = res.load(() => d.promise, { preserveData: true })
    expect(res.status.value).toBe("refreshing")
    expect(res.isInitialLoading.value).toBe(false)
    expect(res.isRefreshing.value).toBe(true)
    expect(res.isReady.value).toBe(true)
    expect(res.data.value).toEqual({ id: 1, title: "Initial" })

    d.resolve({ id: 1, title: "Updated" })
    await pending

    expect(res.status.value).toBe("ready")
    expect(res.isRefreshing.value).toBe(false)
    expect(res.isReady.value).toBe(true)
    expect(res.data.value).toEqual({ id: 1, title: "Updated" })
  })

  it("preserves existing data while surfacing error when preserveData refresh throws", async () => {
    const res = useAsyncResource<{ id: number; title: string }>({ id: 1, title: "Initial" })
    await res.load(
      async () => {
        throw new Error("Refresh failed")
      },
      { preserveData: true },
    )

    expect(res.status.value).toBe("error")
    expect(res.error.value).toBe("Refresh failed")
    expect(res.data.value).toEqual({ id: 1, title: "Initial" })
  })

  it("discards stale out-of-order responses using monotonic request IDs", async () => {
    const res = useAsyncResource<{ id: number }>()
    const first = deferred<{ id: number }>()
    const second = deferred<{ id: number }>()

    const p1 = res.load(() => first.promise)
    const p2 = res.load(() => second.promise)

    second.resolve({ id: 2 })
    await p2
    expect(res.status.value).toBe("ready")
    expect(res.data.value).toEqual({ id: 2 })

    // Stale first request resolves later — must be ignored
    first.resolve({ id: 1 })
    const staleResult = await p1
    expect(staleResult).toBeNull()
    expect(res.status.value).toBe("ready")
    expect(res.data.value).toEqual({ id: 2 })
  })

  it("discards stale rejections and reset() cancels in-flight requests", async () => {
    const res = useAsyncResource<{ id: number }>()
    const inFlight = deferred<{ id: number }>()

    const pending = res.load(() => inFlight.promise)
    expect(res.status.value).toBe("loading")

    res.reset()
    expect(res.status.value).toBe("idle")
    expect(res.data.value).toBeNull()

    inFlight.reject(new Error("Should be ignored"))
    await pending
    expect(res.status.value).toBe("idle")
    expect(res.error.value).toBeNull()
  })
})
