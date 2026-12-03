import type { IDictionaryAPI } from "@/api/contract/dictionary.contract"
import type {
  CreateConceptRequest,
  CreateExampleInput,
  CreateSenseRequest,
  CreateWordProposalRequest,
  Example,
  Region,
  SemanticConcept,
  SenseDetail,
  UpdateSenseRequest,
  UpdateWordRequest,
  WordDetail,
  WordSearchResult,
} from "@bindings/palabrario/pkg/models/index.js"
import { HTTPAPIError, requestJSON } from "./http.client"

export class HTTPDictionaryAdapter implements IDictionaryAPI {
  async getWordOfTheDay(dialect = ""): Promise<WordDetail | null> {
    const cleanDialect = dialect.trim()
    const path = cleanDialect
      ? `/api/v1/words/word-of-the-day?dialect=${encodeURIComponent(cleanDialect)}`
      : "/api/v1/words/word-of-the-day"
    try {
      return (await requestJSON<WordDetail | null>(path, { method: "GET" })) ?? null
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async searchWords(query: string, dialect = "", limit = 20): Promise<WordSearchResult[]> {
    const params = new URLSearchParams()
    params.set("q", query)
    if (dialect.trim()) {
      params.set("dialect", dialect.trim())
    }
    if (limit > 0) {
      params.set("limit", String(limit))
    }
    return (
      (await requestJSON<WordSearchResult[] | null>(
        `/api/v1/words/search?${params.toString()}`,
        { method: "GET" },
      )) ?? []
    )
  }

  async getWordById(id: number): Promise<WordDetail | null> {
    try {
      return (
        (await requestJSON<WordDetail | null>(`/api/v1/words/${id}`, {
          method: "GET",
        })) ?? null
      )
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async listRegions(): Promise<Region[]> {
    return (await requestJSON<Region[] | null>("/api/v1/regions", { method: "GET" })) ?? []
  }

  async createWord(req: CreateWordProposalRequest): Promise<WordDetail> {
    return requestJSON<WordDetail>("/api/v1/words", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async updateWord(id: number, req: UpdateWordRequest): Promise<WordDetail> {
    return requestJSON<WordDetail>(`/api/v1/words/${id}`, {
      method: "PUT",
      body: JSON.stringify(req),
    })
  }

  async createSense(wordId: number, req: CreateSenseRequest): Promise<SenseDetail> {
    return requestJSON<SenseDetail>(`/api/v1/words/${wordId}/senses`, {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async updateSense(senseId: number, req: UpdateSenseRequest): Promise<SenseDetail> {
    return requestJSON<SenseDetail>(`/api/v1/senses/${senseId}`, {
      method: "PUT",
      body: JSON.stringify(req),
    })
  }

  async deleteSense(senseId: number): Promise<void> {
    await requestJSON<void>(`/api/v1/senses/${senseId}`, {
      method: "DELETE",
    })
  }

  async createExample(senseId: number, req: CreateExampleInput): Promise<Example> {
    return requestJSON<Example>(`/api/v1/senses/${senseId}/examples`, {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async updateExample(exampleId: number, req: CreateExampleInput): Promise<Example> {
    return requestJSON<Example>(`/api/v1/examples/${exampleId}`, {
      method: "PUT",
      body: JSON.stringify(req),
    })
  }

  async deleteExample(exampleId: number): Promise<void> {
    await requestJSON<void>(`/api/v1/examples/${exampleId}`, {
      method: "DELETE",
    })
  }

  async listConcepts(q = ""): Promise<SemanticConcept[]> {
    const cleanQ = q.trim()
    const path = cleanQ
      ? `/api/v1/concepts?q=${encodeURIComponent(cleanQ)}`
      : "/api/v1/concepts"
    return (await requestJSON<SemanticConcept[] | null>(path, { method: "GET" })) ?? []
  }

  async createConcept(req: CreateConceptRequest): Promise<SemanticConcept> {
    return requestJSON<SemanticConcept>("/api/v1/concepts", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async linkSenseToConcept(senseId: number, conceptId: number): Promise<void> {
    await requestJSON<void>(`/api/v1/senses/${senseId}/concepts/${conceptId}`, {
      method: "POST",
    })
  }

  async unlinkSenseFromConcept(senseId: number, conceptId: number): Promise<void> {
    await requestJSON<void>(`/api/v1/senses/${senseId}/concepts/${conceptId}`, {
      method: "DELETE",
    })
  }
}
