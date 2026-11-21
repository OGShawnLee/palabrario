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

export interface IDictionaryAPI {
  getWordOfTheDay(dialect?: string): Promise<WordDetail | null>
  searchWords(query: string, dialect?: string, limit?: number): Promise<WordSearchResult[]>
  getWordById(id: number): Promise<WordDetail | null>
  listRegions(): Promise<Region[]>
  createWord(req: CreateWordProposalRequest): Promise<WordDetail>
  updateWord(id: number, req: UpdateWordRequest): Promise<WordDetail>
  createSense(wordId: number, req: CreateSenseRequest): Promise<SenseDetail>
  updateSense(senseId: number, req: UpdateSenseRequest): Promise<SenseDetail>
  deleteSense(senseId: number): Promise<void>
  createExample(senseId: number, req: CreateExampleInput): Promise<Example>
  updateExample(exampleId: number, req: CreateExampleInput): Promise<Example>
  deleteExample(exampleId: number): Promise<void>
  listConcepts(q?: string): Promise<SemanticConcept[]>
  createConcept(req: CreateConceptRequest): Promise<SemanticConcept>
  linkSenseToConcept(senseId: number, conceptId: number): Promise<void>
  unlinkSenseFromConcept(senseId: number, conceptId: number): Promise<void>
}
