import type { IStudioAPI } from "@/api/contract/studio.contract"
import type {
  AddDeckItemRequest,
  Collection,
  CollectionSearchResult,
  CreateCollectionRequest,
  CreateDeckRequest,
  Deck,
  DeckItem,
  DeckSearchResult,
  StudioDeckSummary,
  UpdateCollectionRequest,
  UpdateDeckRequest,
} from "@bindings/palabrario/pkg/models/index.js"
import { HTTPAPIError, requestJSON } from "./http.client"

function normalizeDeck<T extends Deck>(deck: T): T {
  return {
    ...deck,
    region_names: deck.region_names ?? [],
    items: deck.items ?? [],
  }
}

function normalizeCollection(collection: Collection): Collection {
  return {
    ...collection,
    region_names: collection.region_names ?? [],
    decks: (collection.decks ?? []).map(normalizeDeck),
  }
}

export class HTTPStudioAdapter implements IStudioAPI {
  async listCollections(featured = false): Promise<Collection[]> {
    const path = featured ? "/api/v1/collections?featured=true" : "/api/v1/collections"
    const list = (await requestJSON<Collection[] | null>(path, { method: "GET" })) ?? []
    return list.map(normalizeCollection)
  }

  async listStudioCollections(): Promise<Collection[]> {
    const list =
      (await requestJSON<Collection[] | null>("/api/v1/studio/collections", {
        method: "GET",
      })) ?? []
    return list.map(normalizeCollection)
  }

  async getCollection(id: number): Promise<Collection | null> {
    try {
      const col = await requestJSON<Collection | null>(`/api/v1/collections/${id}`, {
        method: "GET",
      })
      return col ? normalizeCollection(col) : null
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async createCollection(req: CreateCollectionRequest): Promise<Collection> {
    const col = await requestJSON<Collection>("/api/v1/collections", {
      method: "POST",
      body: JSON.stringify(req),
    })
    return normalizeCollection(col)
  }

  async updateCollection(id: number, req: UpdateCollectionRequest): Promise<Collection> {
    const col = await requestJSON<Collection>(`/api/v1/collections/${id}`, {
      method: "PUT",
      body: JSON.stringify(req),
    })
    return normalizeCollection(col)
  }

  async deleteCollection(id: number): Promise<void> {
    await requestJSON<void>(`/api/v1/collections/${id}`, {
      method: "DELETE",
    })
  }

  async saveCollection(id: number): Promise<void> {
    await requestJSON<void>(`/api/v1/collections/${id}/save`, {
      method: "POST",
    })
  }

  async unsaveCollection(id: number): Promise<void> {
    await requestJSON<void>(`/api/v1/collections/${id}/save`, {
      method: "DELETE",
    })
  }

  async listDecks(q?: string, officialOnly?: boolean): Promise<Deck[]> {
    const params = new URLSearchParams()
    if (q) {
      params.set("q", q)
    }
    if (officialOnly) {
      params.set("official_only", "true")
    }
    const qs = params.toString()
    const path = qs ? `/api/v1/decks?${qs}` : "/api/v1/decks"
    const list = (await requestJSON<Deck[] | null>(path, { method: "GET" })) ?? []
    return list.map(normalizeDeck)
  }

  async listStudioDecks(): Promise<StudioDeckSummary[]> {
    const list =
      (await requestJSON<StudioDeckSummary[] | null>("/api/v1/studio/decks", {
        method: "GET",
      })) ?? []
    return list.map(normalizeDeck)
  }

  async getDeck(id: number): Promise<Deck | null> {
    try {
      const deck = await requestJSON<Deck | null>(`/api/v1/decks/${id}`, {
        method: "GET",
      })
      return deck ? normalizeDeck(deck) : null
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async createDeck(req: CreateDeckRequest): Promise<Deck> {
    const deck = await requestJSON<Deck>("/api/v1/decks", {
      method: "POST",
      body: JSON.stringify(req),
    })
    return normalizeDeck(deck)
  }

  async updateDeck(id: number, req: UpdateDeckRequest): Promise<Deck> {
    const deck = await requestJSON<Deck>(`/api/v1/decks/${id}`, {
      method: "PUT",
      body: JSON.stringify(req),
    })
    return normalizeDeck(deck)
  }

  async deleteDeck(id: number): Promise<void> {
    await requestJSON<void>(`/api/v1/decks/${id}`, {
      method: "DELETE",
    })
  }

  async addDeckItem(deckId: number, req: AddDeckItemRequest): Promise<DeckItem> {
    return requestJSON<DeckItem>(`/api/v1/decks/${deckId}/items`, {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async removeDeckItem(deckId: number, senseId: number): Promise<void> {
    await requestJSON<void>(`/api/v1/decks/${deckId}/items/${senseId}`, {
      method: "DELETE",
    })
  }

  async saveDeck(id: number): Promise<void> {
    await requestJSON<void>(`/api/v1/decks/${id}/save`, {
      method: "POST",
    })
  }

  async unsaveDeck(id: number): Promise<void> {
    await requestJSON<void>(`/api/v1/decks/${id}/save`, {
      method: "DELETE",
    })
  }

  async searchDecks(query: string, limit = 20): Promise<DeckSearchResult[]> {
    const params = new URLSearchParams()
    if (query) {
      params.set("q", query)
    }
    if (limit > 0) {
      params.set("limit", String(limit))
    }
    const qs = params.toString()
    const path = qs ? `/api/v1/decks/search?${qs}` : "/api/v1/decks/search"
    return (await requestJSON<DeckSearchResult[] | null>(path, { method: "GET" })) ?? []
  }

  async searchCollections(query: string, limit = 20): Promise<CollectionSearchResult[]> {
    const params = new URLSearchParams()
    if (query) {
      params.set("q", query)
    }
    if (limit > 0) {
      params.set("limit", String(limit))
    }
    const qs = params.toString()
    const path = qs ? `/api/v1/collections/search?${qs}` : "/api/v1/collections/search"
    return (await requestJSON<CollectionSearchResult[] | null>(path, { method: "GET" })) ?? []
  }
}
