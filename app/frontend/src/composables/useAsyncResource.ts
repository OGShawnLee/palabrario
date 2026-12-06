import { computed, ref, type ComputedRef, type Ref } from "vue"

export type AsyncResourceStatus =
  | "idle"
  | "loading"
  | "ready"
  | "refreshing"
  | "not_found"
  | "error"

export interface LoadResourceOptions {
  /** Keep existing `data` mounted and enter `"refreshing"` when `data` is non-null. */
  preserveData?: boolean
  /** Fallback error message when a thrown value has no `.message`. */
  fallbackError?: string
}

export interface AsyncResource<T> {
  status: Ref<AsyncResourceStatus>
  data: Ref<T | null>
  error: Ref<string | null>
  isInitialLoading: ComputedRef<boolean>
  isRefreshing: ComputedRef<boolean>
  isReady: ComputedRef<boolean>
  load: (fetcher: () => Promise<T | null>, options?: LoadResourceOptions) => Promise<T | null>
  reset: () => void
}

/**
 * Manages an async resource with explicit status transitions, in-place refresh
 * preservation, and monotonic request-ID cancellation for stale responses.
 *
 * Error contract:
 * - On throw with `preserveData: false` (or `data === null`), clears `data` to `null`
 *   and sets `status = "error"` with `error`.
 * - On throw with `preserveData: true` and existing `data !== null`, preserves `data`
 *   so mounted UI/modals remain intact while setting `status = "error"` and `error`.
 */
export function useAsyncResource<T>(initialData: T | null = null): AsyncResource<T> {
  const status = ref<AsyncResourceStatus>(initialData !== null ? "ready" : "idle")
  const data = ref<T | null>(initialData) as Ref<T | null>
  const error = ref<string | null>(null)
  let latestRequestId = 0

  const isInitialLoading = computed(() => status.value === "loading")
  const isRefreshing = computed(() => status.value === "refreshing")
  const isReady = computed(() => status.value === "ready" || status.value === "refreshing")

  async function load(
    fetcher: () => Promise<T | null>,
    options?: LoadResourceOptions,
  ): Promise<T | null> {
    const requestId = ++latestRequestId
    const preserve = Boolean(options?.preserveData && data.value !== null)
    error.value = null

    if (preserve) {
      status.value = "refreshing"
    } else {
      data.value = null
      status.value = "loading"
    }

    try {
      const result = await fetcher()
      if (requestId !== latestRequestId) return null

      if (result === null || result === undefined) {
        data.value = null
        status.value = "not_found"
        return null
      }

      data.value = result
      status.value = "ready"
      return result
    } catch (err) {
      if (requestId !== latestRequestId) return null

      error.value =
        err instanceof Error && err.message
          ? err.message
          : (options?.fallbackError ?? "Unable to load resource.")
      status.value = "error"
      return null
    }
  }

  function reset() {
    latestRequestId++
    status.value = "idle"
    data.value = null
    error.value = null
  }

  return {
    status,
    data,
    error,
    isInitialLoading,
    isRefreshing,
    isReady,
    load,
    reset,
  }
}
