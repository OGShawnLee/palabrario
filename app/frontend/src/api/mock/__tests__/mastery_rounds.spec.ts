// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { beforeEach, describe, expect, it } from "bun:test"
import { MasteryStage, WordGender } from "@bindings/palabrario/pkg/models/index.js"
import { MOCK_ADMIN_EMAIL } from "../fixtures/governance.fixture"
import { MOCK_DEMO_PASSWORD, MOCK_EDITOR_EMAIL, MOCK_LEARNER_EMAIL } from "../fixtures/user.fixture"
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

function getCorrectOptionForQuestion(
  api: MockAdapter,
  roundId: string,
  senseId: number,
): string {
  // Helper reads mock storage to verify exact/accent-tolerant grading cleanly in tests
  const raw = globalThis.localStorage.getItem("palabrario_mock_study_rounds")
  const rounds = raw ? (JSON.parse(raw) as Array<{ id_round: string; items: Array<{ id_sense: number; correct_answer: string }> }>) : []
  const round = rounds.find((r) => r.id_round === roundId)
  const item = round?.items.find((i) => i.id_sense === senseId)
  if (!item) throw new Error(`Missing item ${senseId} in round ${roundId}`)
  void api
  return item.correct_answer
}

describe("MockMasteryAPI study rounds & milestone parity", () => {
  let api: MockAdapter

  beforeEach(() => {
    installFreshStorage()
    api = new MockAdapter()
  })

  it("hydrates all 12 canonical achievements with milestones on MasteryDashboard", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })
    const dashboard = await api.mastery.getMasteryDashboard()

    expect(dashboard.achievements).toHaveLength(12)
    const slugs = dashboard.achievements.map((a) => a.code)
    expect(slugs).toContain("primeros_pasos")
    expect(slugs).toContain("chilango_master")
    expect(slugs).toContain("ojo_critico")
    expect(slugs).toContain("answer_chain_5")
    expect(slugs).toContain("answer_chain_10")
    expect(slugs).toContain("daily_streak")
    expect(slugs).toContain("sense_mastered")
    expect(slugs).toContain("clean_sweep")
    expect(slugs).toContain("redemption_arc")
    expect(slugs).toContain("dialect_bridge")
    expect(slugs).toContain("polyglot_explorer")
    expect(slugs).toContain("deck_finisher")

    const dailyStreak = dashboard.achievements.find((a) => a.code === "daily_streak")
    expect(dailyStreak?.milestones?.length).toBeGreaterThanOrEqual(4)
    expect(dailyStreak?.milestones?.[0]?.is_reached).toBe(true)
  })

  it("enforces RN04 private deck access and AUTO due vs PRACTICE fallback", async () => {
    // Editor creates a private deck
    await api.auth.signIn({ email: MOCK_EDITOR_EMAIL, password: MOCK_DEMO_PASSWORD })
    const privateDeck = await api.studio.createDeck({
      title: "Private Editor Deck",
      description: "Internal",
      is_public: false,
      is_official: false,
    })
    await api.studio.addDeckItem(privateDeck.id_deck, { id_sense: 201 })

    // Learner is blocked by RN04
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })
    await expect(
      api.mastery.startStudyRound({ id_deck: privateDeck.id_deck, limit: 10, mode: "AUTO" }),
    ).rejects.toThrow("RN04")

    // Learner starts AUTO round on their own studio cards (Camila has due cards)
    const autoDueRound = await api.mastery.startStudyRound({ limit: 10, mode: "AUTO" })
    expect(autoDueRound.mode).toBe("DUE")
    expect(autoDueRound.questions.length).toBeGreaterThan(0)
    for (const q of autoDueRound.questions) {
      const uniqueNormalized = new Set(q.options.map((o) => o.trim().toLowerCase()))
      expect(uniqueNormalized.size).toBe(q.options.length)
      expect(q.hint_text.length).toBeGreaterThan(0)
    }

    // Create a 1-card deck with a non-due MASTERED sense (211 for Camila is due in +30d)
    const masteredDeck = await api.studio.createDeck({
      title: "Single Mastered Card",
      description: "Test fallback",
      is_public: false,
      is_official: false,
    })
    await api.studio.addDeckItem(masteredDeck.id_deck, { id_sense: 211 })

    const fallbackRound = await api.mastery.startStudyRound({
      id_deck: masteredDeck.id_deck,
      limit: 10,
      mode: "AUTO",
    })
    expect(fallbackRound.mode).toBe("PRACTICE")
    expect(fallbackRound.total_due).toBe(0)
    expect(fallbackRound.questions).toHaveLength(1)
    expect(fallbackRound.questions[0].modality).toBe("DEFINITION_TO_WORD")
    expect(fallbackRound.questions[0].accepts_typed_input).toBe(true)
  })

  it("supports accent-tolerant grading, double-submit guard, hint Hard(2) downgrade, practice-safe SM-2, and redemption", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    // 1. Practice round on non-due MASTERED card 211 ("Che") — interval must NOT inflate
    const deck = await api.studio.createDeck({
      title: "Practice Safety Deck",
      description: "SM-2 safety",
      is_public: false,
      is_official: false,
    })
    await api.studio.addDeckItem(deck.id_deck, { id_sense: 211 })
    await api.studio.addDeckItem(deck.id_deck, { id_sense: 221 }) // 221 is "Bacán" (due)

    const round = await api.mastery.startStudyRound({
      id_deck: deck.id_deck,
      limit: 10,
      mode: "PRACTICE",
    })
    expect(round.questions).toHaveLength(2)

    // Card 211 is MASTERED and not due -> practice correct preserves interval (42 days) and awards 10 XP
    const q211 = round.questions.find((q) => q.id_sense === 211)!
    const ans211 = await api.mastery.submitRoundAnswer(round.id_round, {
      id_sense: 211,
      selected_option: "  che ",
      used_hint: false,
      is_redemption: false,
      time_spent_ms: 2500,
    })
    expect(ans211.is_correct).toBe(true)
    expect(ans211.xp_awarded).toBe(10)
    expect(ans211.updated_mastery.current_interval_days).toBe(42)
    expect(ans211.updated_mastery.progress_stage).toBe(MasteryStage.StageMastered)

    // Double-submit guard on 211
    await expect(
      api.mastery.submitRoundAnswer(round.id_round, {
        id_sense: 211,
        selected_option: "Che",
        used_hint: false,
        is_redemption: false,
        time_spent_ms: 1000,
      }),
    ).rejects.toThrow("already been answered")

    // Card 221 ("Bacán") missed first try -> lapses to interval 1, chain resets to 0
    const resMiss = await api.mastery.submitRoundAnswer(round.id_round, {
      id_sense: 221,
      selected_option: "DEFINITELY_WRONG",
      used_hint: false,
      is_redemption: false,
      time_spent_ms: 3000,
    })
    expect(resMiss.is_correct).toBe(false)
    expect(resMiss.current_chain).toBe(0)
    expect(resMiss.updated_mastery.current_interval_days).toBe(1)
    expect(resMiss.updated_mastery.consecutive_correct).toBe(0)

    // Redemption on 221 with accent-stripped + hint -> is_correct true, redeemed_count 1, hint used
    const correct221 = getCorrectOptionForQuestion(api, round.id_round, 221)
    const accentStripped = correct221
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .toLowerCase()
    const resRedeem = await api.mastery.submitRoundAnswer(round.id_round, {
      id_sense: 221,
      selected_option: accentStripped,
      used_hint: true,
      is_redemption: true,
      time_spent_ms: 2000,
    })
    expect(resRedeem.is_correct).toBe(true)
    expect(resRedeem.was_redemption).toBe(true)
    expect(resRedeem.xp_awarded).toBe(10)

    // Complete round & verify idempotency
    const xpBeforeComplete = (await api.mastery.getMasteryDashboard()).total_xp
    const summary1 = await api.mastery.completeStudyRound(round.id_round)
    const xpAfterFirstComplete = (await api.mastery.getMasteryDashboard()).total_xp

    expect(summary1.total_questions).toBe(2)
    expect(summary1.correct_first_try).toBe(1)
    expect(summary1.redeemed_count).toBe(1)
    expect(summary1.word_deltas).toHaveLength(2)
    expect(summary1.xp_breakdown.length).toBeGreaterThanOrEqual(2)
    expect(summary1.closest_milestone).not.toBeNull()
    expect(xpAfterFirstComplete).toBeGreaterThan(xpBeforeComplete)

    // Idempotent second call must NOT double-award XP
    const summary2 = await api.mastery.completeStudyRound(round.id_round)
    const xpAfterSecondComplete = (await api.mastery.getMasteryDashboard()).total_xp
    expect(xpAfterSecondComplete).toBe(xpAfterFirstComplete)
    expect(summary2.total_xp_earned).toBe(summary1.total_xp_earned)
  })

  it("downgrades SM-2 quality to Hard (2) when hint is used on a due card", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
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
        submit_for_review: false,
      },
    })
    const senseId = word.senses[0].id_sense
    const deck = await api.studio.createDeck({
      title: "Hint Test Deck",
      description: "Hint",
      is_public: false,
      is_official: false,
    })
    await api.studio.addDeckItem(deck.id_deck, { id_sense: senseId })

    const round = await api.mastery.startStudyRound({
      id_deck: deck.id_deck,
      limit: 5,
      mode: "DUE",
    })
    const correct = getCorrectOptionForQuestion(api, round.id_round, senseId)

    // Fast answer (1000ms) WOULD be Easy (4 -> 20 XP), but used_hint: true downgrades to Hard (2 -> 15 XP)
    const result = await api.mastery.submitRoundAnswer(round.id_round, {
      id_sense: senseId,
      selected_option: correct,
      used_hint: true,
      is_redemption: false,
      time_spent_ms: 1000,
    })
    expect(result.is_correct).toBe(true)
    expect(result.xp_awarded).toBe(15)
  })
})
