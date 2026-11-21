import type { IDictionaryAPI } from "@/api/contract/dictionary.contract"
import * as Wails from "@bindings/palabrario/app/app.js"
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

export class WailsDictionaryAdapter implements IDictionaryAPI {
  async getWordOfTheDay(dialect = ""): Promise<WordDetail | null> {
    return (await Wails.GetWordOfTheDay(dialect)) ?? null
  }

  async searchWords(query: string, dialect = "", limit = 20): Promise<WordSearchResult[]> {
    return (await Wails.SearchWords(query, dialect, limit)) ?? []
  }

  async getWordById(id: number): Promise<WordDetail | null> {
    return (await Wails.GetWordDetail(id)) ?? null
  }

  async listRegions(): Promise<Region[]> {
    return (await Wails.ListRegions()) ?? []
  }

  async createWord(req: CreateWordProposalRequest): Promise<WordDetail> {
    const word = await Wails.CreateWord(req)
    if (!word) {
      throw new Error("Could not create word proposal.")
    }
    return word
  }

  async updateWord(id: number, req: UpdateWordRequest): Promise<WordDetail> {
    const word = await Wails.UpdateWord(id, req)
    if (!word) {
      throw new Error("Could not update word.")
    }
    return word
  }

  async createSense(wordId: number, req: CreateSenseRequest): Promise<SenseDetail> {
    const sense = await Wails.CreateSense(wordId, req)
    if (!sense) {
      throw new Error("Could not create sense.")
    }
    return sense
  }

  async updateSense(senseId: number, req: UpdateSenseRequest): Promise<SenseDetail> {
    const sense = await Wails.UpdateSense(senseId, req)
    if (!sense) {
      throw new Error("Could not update sense.")
    }
    return sense
  }

  async deleteSense(senseId: number): Promise<void> {
    await Wails.DeleteSense(senseId)
  }

  async createExample(senseId: number, req: CreateExampleInput): Promise<Example> {
    const example = await Wails.CreateExample(senseId, req)
    if (!example) {
      throw new Error("Could not create example.")
    }
    return example
  }

  async updateExample(exampleId: number, req: CreateExampleInput): Promise<Example> {
    const example = await Wails.UpdateExample(exampleId, req)
    if (!example) {
      throw new Error("Could not update example.")
    }
    return example
  }

  async deleteExample(exampleId: number): Promise<void> {
    await Wails.DeleteExample(exampleId)
  }

  async listConcepts(q = ""): Promise<SemanticConcept[]> {
    return (await Wails.ListConcepts(q)) ?? []
  }

  async createConcept(req: CreateConceptRequest): Promise<SemanticConcept> {
    const concept = await Wails.CreateConcept(req)
    if (!concept) {
      throw new Error("Could not create semantic concept.")
    }
    return concept
  }

  async linkSenseToConcept(senseId: number, conceptId: number): Promise<void> {
    await Wails.LinkSenseToConcept(senseId, conceptId)
  }

  async unlinkSenseFromConcept(senseId: number, conceptId: number): Promise<void> {
    await Wails.UnlinkSenseFromConcept(senseId, conceptId)
  }
}
