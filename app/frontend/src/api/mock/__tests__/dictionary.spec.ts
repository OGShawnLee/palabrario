// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { beforeEach, describe, expect, it } from "bun:test"
import { WordGender } from "@bindings/palabrario/pkg/models/index.js"
import { MOCK_ADMIN_EMAIL } from "../fixtures/governance.fixture"
import { MOCK_DEMO_PASSWORD, MOCK_EDITOR_EMAIL } from "../fixtures/user.fixture"
import { MockAdapter } from "../mock.adapter"

function installFreshStorage() {
  const store = new Map<string, string>()
  globalThis.localStorage = {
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

describe("MockDictionaryAPI (CU05-CU06)", () => {
  let api: MockAdapter

  beforeEach(() => {
    installFreshStorage()
    api = new MockAdapter()
  })

  it("getWordOfTheDay returns a valid WordDetail", async () => {
    const wotd = await api.dictionary.getWordOfTheDay()
    expect(wotd).not.toBeNull()
    expect(wotd?.lemma.length).toBeGreaterThan(0)
  })

  it("searchWords filters by dialect and respects limit", async () => {
    const limited = await api.dictionary.searchWords("a", "", 2)
    expect(limited.length).toBeLessThanOrEqual(2)

    const clResults = await api.dictionary.searchWords("bacan", "CL", 10)
    expect(clResults.length).toBeGreaterThan(0)
    expect(clResults[0]?.lemma.toLowerCase()).toContain("bac")
  })

  it("getWordById returns WordDetail for valid ID and null for missing ID", async () => {
    const validWord = await api.dictionary.getWordById(101)
    expect(validWord).not.toBeNull()
    expect(validWord?.id_word).toBe(101)

    const missingWord = await api.dictionary.getWordById(999999)
    expect(missingWord).toBeNull()
  })

  it("listRegions returns non-empty regions with full names", async () => {
    const regions = await api.dictionary.listRegions()
    expect(regions.length).toBeGreaterThan(0)
    for (const r of regions) {
      expect(r.name.length).toBeGreaterThan(2)
    }
  })

  it("createWord sets DRAFT and PROPOSED for EDITOR", async () => {
    await api.auth.signIn({ email: MOCK_EDITOR_EMAIL, password: MOCK_DEMO_PASSWORD })
    const editorDraft = await api.dictionary.createWord({
      lemma: "Fome",
      part_of_speech: "adjetivo",
      gender: WordGender.GenderNeutral,
      initial_sense: {
        region_code: "CL",
        short_definition: "Aburrido o sin gracia",
        definition: "Que carece de interés o resulta desagradable.",
        cefr_level: "B1",
        usage_frequency: "EVERYDAY",
        is_primary: true,
        is_taboo_or_vulgar: false,
        submit_for_review: false,
      },
    })
    expect(editorDraft.senses[0]?.state).toBe("DRAFT")

    const editorProposed = await api.dictionary.createWord({
      lemma: "Pololo",
      part_of_speech: "sustantivo masculino",
      gender: WordGender.GenderMale,
      initial_sense: {
        region_code: "CL",
        short_definition: "Pareja sentimental o trabajo ocasional",
        definition: "Novio o enamorado; también trabajo temporal.",
        cefr_level: "B2",
        usage_frequency: "EVERYDAY",
        is_primary: true,
        is_taboo_or_vulgar: false,
        submit_for_review: true,
      },
    })
    expect(editorProposed.senses[0]?.state).toBe("PROPOSED")
  })

  it("createWord sets APPROVED directly for ADMIN", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
    const adminApproved = await api.dictionary.createWord({
      lemma: "Sobremesa",
      part_of_speech: "sustantivo femenino",
      gender: WordGender.GenderFemale,
      initial_sense: {
        region_code: "ES",
        short_definition: "Charla tras la comida",
        definition: "Tiempo que se pasa conversando en la mesa después de comer.",
        cefr_level: "B2",
        usage_frequency: "COMMON",
        is_primary: true,
        is_taboo_or_vulgar: false,
        submit_for_review: true,
      },
    })
    expect(adminApproved.senses[0]?.state).toBe("APPROVED")
  })

  it("updateWord sets and clears image_url", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
    const withImage = await api.dictionary.updateWord(101, {
      lemma: "Bacán",
      part_of_speech: "adjetivo",
      gender: WordGender.GenderNeutral,
      etymology: null,
      friendly_blurb: "Expresión coloquial.",
      image_url: "https://example.com/bacan.jpg",
      origin_region_code: "CL",
    })
    expect(withImage.image_url).toBe("https://example.com/bacan.jpg")

    const clearedImage = await api.dictionary.updateWord(101, {
      lemma: withImage.lemma,
      part_of_speech: withImage.part_of_speech,
      gender: WordGender.GenderNeutral,
      etymology: null,
      friendly_blurb: withImage.friendly_blurb ?? null,
      image_url: null,
      origin_region_code: "CL",
    })
    expect(clearedImage.image_url).toBeNull()
  })

  it("supports Sense CRUD (createSense, updateSense, deleteSense)", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })

    const createdSense = await api.dictionary.createSense(101, {
      region_code: "MX",
      short_definition: "Sentido adicional de prueba",
      definition: "Definición detallada para pruebas de CRUD de acepciones.",
      cultural_note: null,
      image_url: null,
      cefr_level: "B2",
      usage_frequency: "COMMON",
      is_primary: false,
      is_taboo_or_vulgar: false,
      submit_for_review: true,
    })
    expect(createdSense.id_word).toBe(101)
    expect(createdSense.state).toBe("APPROVED")

    const updatedSense = await api.dictionary.updateSense(createdSense.id_sense, {
      region_code: "MX",
      short_definition: "Sentido actualizado",
      definition: "Definición actualizada para pruebas.",
      cultural_note: "Nota cultural",
      image_url: null,
      cefr_level: "C1",
      usage_frequency: "RARE",
      is_primary: false,
      is_taboo_or_vulgar: false,
    })
    expect(updatedSense.short_definition).toBe("Sentido actualizado")
    expect(updatedSense.cefr_level).toBe("C1")

    await api.dictionary.deleteSense(createdSense.id_sense)
    const afterSenseDelete = await api.dictionary.getWordById(101)
    expect(afterSenseDelete?.senses.some((s) => s.id_sense === createdSense.id_sense)).toBe(false)
  })

  it("supports Example CRUD (createExample, updateExample, deleteExample)", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
    const word = await api.dictionary.getWordById(101)
    const senseId = word!.senses[0].id_sense

    const ex = await api.dictionary.createExample(senseId, {
      sentence: "Esta es una oración de ejemplo válida.",
      source: "Corpus prueba",
    })
    expect(ex.sentence).toBe("Esta es una oración de ejemplo válida.")

    const updatedEx = await api.dictionary.updateExample(ex.id_example, {
      sentence: "Oración de ejemplo modificada correctamente.",
      source: null,
    })
    expect(updatedEx.sentence).toBe("Oración de ejemplo modificada correctamente.")

    await api.dictionary.deleteExample(ex.id_example)
    const afterExDelete = await api.dictionary.getWordById(101)
    const targetSense = afterExDelete?.senses.find((s) => s.id_sense === senseId)
    expect(targetSense?.examples.some((e) => e.id_example === ex.id_example)).toBe(false)
  })

  it("lists and creates semantic concepts and persists concept_ids on getWordById and getProposalDetail", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })

    const concepts = await api.dictionary.listConcepts("public")
    expect(concepts.some((c) => c.concept_key === "public_bus")).toBe(true)

    const newConcept = await api.dictionary.createConcept({
      concept_key: "morning_coffee",
      universal_description: "Café bebido al despertar por la mañana",
    })
    expect(newConcept.id_concept).toBeGreaterThan(0)

    const word = await api.dictionary.createWord({
      lemma: "Tinto",
      part_of_speech: "sustantivo masculino",
      gender: WordGender.GenderMale,
      initial_sense: {
        region_code: "CO",
        short_definition: "Café negro",
        definition: "Taza de café negro sin leche.",
        cefr_level: "A2",
        usage_frequency: "EVERYDAY",
        is_primary: true,
        is_taboo_or_vulgar: false,
        submit_for_review: true,
      },
    })
    const senseId = word.senses[0].id_sense

    await api.dictionary.linkSenseToConcept(senseId, newConcept.id_concept)
    const hydratedWord = await api.dictionary.getWordById(word.id_word)
    expect(hydratedWord?.senses[0]?.concept_ids).toContain(newConcept.id_concept)

    const hydratedProposal = await api.curation.getProposalDetail(senseId)
    expect(hydratedProposal?.proposal.concept_ids).toContain(newConcept.id_concept)

    await api.dictionary.unlinkSenseFromConcept(senseId, newConcept.id_concept)
    const afterUnlink = await api.dictionary.getWordById(word.id_word)
    expect(afterUnlink?.senses[0]?.concept_ids).not.toContain(newConcept.id_concept)
  })
})
