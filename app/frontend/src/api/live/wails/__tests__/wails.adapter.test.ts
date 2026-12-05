// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { beforeEach, describe, expect, mock, test } from "bun:test"
import type {
  CreateCollectionRequest,
  CreateDeckRequest,
  CreateWordProposalRequest,
} from "@bindings/palabrario/pkg/models/index.js"

const mockBindings = {
  GetWordOfTheDay: mock(async () => null as unknown),
  SearchWords: mock(async () => null as unknown),
  GetWordDetail: mock(async () => null as unknown),
  ListRegions: mock(async () => null as unknown),
  CreateWord: mock(async () => null as unknown),
  ListCollections: mock(async () => null as unknown),
  ListStudioCollections: mock(async () => null as unknown),
  GetCollection: mock(async () => null as unknown),
  CreateCollection: mock(async () => null as unknown),
  ListDecks: mock(async () => null as unknown),
  ListStudioDecks: mock(async () => null as unknown),
  GetDeck: mock(async () => null as unknown),
  CreateDeck: mock(async () => null as unknown),
  SearchDecks: mock(async () => null as unknown),
  SearchCollections: mock(async () => null as unknown),
}

mock.module("@bindings/palabrario/app/app.js", () => mockBindings)

const { WailsDictionaryAdapter } = await import("@/api/live/wails/dictionary.wails")
const { WailsStudioAdapter } = await import("@/api/live/wails/studio.wails")

beforeEach(() => {
  for (const fn of Object.values(mockBindings)) {
    fn.mockReset()
    fn.mockImplementation(async () => null)
  }
})

describe("WailsDictionaryAdapter parity", () => {
  test("normalizes null/undefined list returns to []", async () => {
    const adapter = new WailsDictionaryAdapter()

    mockBindings.SearchWords.mockResolvedValueOnce(null)
    expect(await adapter.searchWords("guagua")).toEqual([])

    mockBindings.SearchWords.mockResolvedValueOnce(undefined)
    expect(await adapter.searchWords("che")).toEqual([])

    mockBindings.ListRegions.mockResolvedValueOnce(null)
    expect(await adapter.listRegions()).toEqual([])

    mockBindings.ListRegions.mockResolvedValueOnce(undefined)
    expect(await adapter.listRegions()).toEqual([])
  })

  test("normalizes null/undefined single-item lookups to null", async () => {
    const adapter = new WailsDictionaryAdapter()

    mockBindings.GetWordOfTheDay.mockResolvedValueOnce(null)
    expect(await adapter.getWordOfTheDay()).toBeNull()

    mockBindings.GetWordOfTheDay.mockResolvedValueOnce(undefined)
    expect(await adapter.getWordOfTheDay("MX")).toBeNull()

    mockBindings.GetWordDetail.mockResolvedValueOnce(null)
    expect(await adapter.getWordById(999)).toBeNull()

    mockBindings.GetWordDetail.mockResolvedValueOnce(undefined)
    expect(await adapter.getWordById(999)).toBeNull()
  })

  test("createWord throws when binding returns null", async () => {
    const adapter = new WailsDictionaryAdapter()
    mockBindings.CreateWord.mockResolvedValueOnce(null)

    await expect(
      adapter.createWord({ lemma: "prueba" } as unknown as CreateWordProposalRequest),
    ).rejects.toThrow("Could not create word proposal.")
  })
})

describe("WailsStudioAdapter parity", () => {
  test("normalizes null/undefined list and search returns to []", async () => {
    const adapter = new WailsStudioAdapter()

    mockBindings.ListCollections.mockResolvedValueOnce(null)
    expect(await adapter.listCollections()).toEqual([])

    mockBindings.ListDecks.mockResolvedValueOnce(undefined)
    expect(await adapter.listDecks()).toEqual([])

    mockBindings.SearchDecks.mockResolvedValueOnce(null)
    expect(await adapter.searchDecks("rioplatense")).toEqual([])

    mockBindings.SearchCollections.mockResolvedValueOnce(undefined)
    expect(await adapter.searchCollections("mexicano")).toEqual([])
  })

  test("getCollection and getDeck return null on 404 / not found errors", async () => {
    const adapter = new WailsStudioAdapter()

    mockBindings.GetCollection.mockRejectedValueOnce(new Error("404: collection not found"))
    expect(await adapter.getCollection(42)).toBeNull()

    mockBindings.GetCollection.mockRejectedValueOnce(new Error("Colección no encontrada"))
    expect(await adapter.getCollection(43)).toBeNull()

    mockBindings.GetDeck.mockRejectedValueOnce(new Error("deck not found"))
    expect(await adapter.getDeck(42)).toBeNull()

    mockBindings.GetDeck.mockRejectedValueOnce(new Error("HTTP 404"))
    expect(await adapter.getDeck(43)).toBeNull()
  })

  test("getCollection and getDeck re-throw on 403 / forbidden and 500 errors", async () => {
    const adapter = new WailsStudioAdapter()

    mockBindings.GetCollection.mockRejectedValueOnce(new Error("403 forbidden"))
    await expect(adapter.getCollection(10)).rejects.toThrow("403 forbidden")

    mockBindings.GetCollection.mockRejectedValueOnce(new Error("500 internal server error"))
    await expect(adapter.getCollection(11)).rejects.toThrow("500 internal server error")

    mockBindings.GetDeck.mockRejectedValueOnce(new Error("403 forbidden"))
    await expect(adapter.getDeck(10)).rejects.toThrow("403 forbidden")

    mockBindings.GetDeck.mockRejectedValueOnce(new Error("500 internal server error"))
    await expect(adapter.getDeck(11)).rejects.toThrow("500 internal server error")
  })

  test("createDeck and createCollection throw when binding returns null", async () => {
    const adapter = new WailsStudioAdapter()

    mockBindings.CreateDeck.mockResolvedValueOnce(null)
    await expect(
      adapter.createDeck({ title: "Test Deck" } as unknown as CreateDeckRequest),
    ).rejects.toThrow("Could not create deck.")

    mockBindings.CreateCollection.mockResolvedValueOnce(null)
    await expect(
      adapter.createCollection({ title: "Test Collection" } as unknown as CreateCollectionRequest),
    ).rejects.toThrow("Could not create collection.")
  })
})
