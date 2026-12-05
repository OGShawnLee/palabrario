import type { IPalabrarioAPI } from "./contract"
import { resolveAdapterKind } from "./config"
import { HTTPAdapter } from "./live/http/http.adapter"
import { WailsAdapter } from "./live/wails/wails.adapter"
import { MockAdapter } from "./mock/mock.adapter"

export type { APIMode } from "./config"

function createAPIInstance(): IPalabrarioAPI {
  const kind = resolveAdapterKind()
  console.info(`[Palabrario] API adapter: ${kind}`)
  if (kind === "wails") return new WailsAdapter()
  if (kind === "http") return new HTTPAdapter()
  return new MockAdapter()
}

export const api: IPalabrarioAPI = createAPIInstance()
export * from "./contract"
