// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { describe, expect, it } from "bun:test"
import {
  MasteryStage,
  RoundAnswerResult,
  RoundSummaryPayload,
  StudyCardItem,
  StudyRoundPayload,
  StudyRoundQuestion,
  UserMastery,
} from "@bindings/palabrario/pkg/models/index.js"
import {
  createInitialStudyRoundState,
  getCurrentQuestion,
  getProgressLabel,
  getRemainingMissedCount,
  hasMoreQuestions,
  studyRoundReducer,
} from "../studyRound.machine"

function makeQuestion(senseId: number, lemma: string, acceptsTyped = false): StudyRoundQuestion {
  return new StudyRoundQuestion({
    item_order: senseId,
    id_sense: senseId,
    modality: acceptsTyped ? "DEFINITION_TO_WORD" : "WORD_TO_DEFINITION",
    prompt: `Prompt for ${lemma}`,
    options: [lemma, "Otro", "Cosa", "Algo"],
    accepts_typed_input: acceptsTyped,
    hint_text: `Starts with «${lemma[0]}»`,
    was_due: true,
    card: new StudyCardItem({
      id_sense: senseId,
      id_word: senseId,
      lemma,
      part_of_speech: "sustantivo",
      region_code: "CL",
      region_name: "Chile",
      short_definition: `Meaning of ${lemma}`,
      definition: `Full meaning of ${lemma}`,
    }),
  })
}

function makeAnswerResult(
  senseId: number,
  isCorrect: boolean,
  currentChain: number,
  bestChain: number,
  wasRedemption = false,
): RoundAnswerResult {
  return new RoundAnswerResult({
    id_sense: senseId,
    is_correct: isCorrect,
    correct_answer: "Guagua",
    explanation: "Explanation",
    was_redemption: wasRedemption,
    updated_mastery: new UserMastery({
      id_user: "u1",
      id_sense: senseId,
      progress_stage: isCorrect ? MasteryStage.StageLearning : MasteryStage.StageLearning,
      mastery_percentage: isCorrect ? 40 : 20,
      consecutive_correct: isCorrect ? 1 : 0,
      times_reviewed: 1,
      easiness_factor: 2.5,
      current_interval_days: 1,
    }),
    xp_awarded: isCorrect ? 15 : 5,
    current_chain: currentChain,
    best_chain: bestChain,
    new_total_xp: 1265,
    new_level: 2,
    current_streak: 6,
    card: new StudyCardItem({ id_sense: senseId }),
    newly_unlocked_badges: [],
  })
}

describe("studyRound.machine", () => {
  it("transitions LOADING -> EMPTY when payload has zero questions", () => {
    let state = createInitialStudyRoundState()
    state = studyRoundReducer(state, { type: "LOAD_START", deckId: 5, mode: "DUE" })
    expect(state.phase).toBe("LOADING")

    state = studyRoundReducer(state, {
      type: "LOAD_SUCCESS",
      payload: new StudyRoundPayload({
        id_round: "r-empty",
        deck_id: 5,
        mode: "DUE",
        total_due: 0,
        questions: [],
      }),
    })

    expect(state.phase).toBe("EMPTY")
    expect(getCurrentQuestion(state)).toBeNull()
    expect(getProgressLabel(state)).toBe("")
  })

  it("handles hint activation, typed-to-choices switch, and double-submit guard", () => {
    let state = createInitialStudyRoundState()
    const q1 = makeQuestion(201, "Bacán", true)
    state = studyRoundReducer(state, {
      type: "LOAD_SUCCESS",
      payload: new StudyRoundPayload({
        id_round: "r-1",
        mode: "PRACTICE",
        total_due: 0,
        questions: [q1],
      }),
      nowMs: 1000,
    })

    expect(state.phase).toBe("QUESTION")
    expect(getCurrentQuestion(state)?.id_sense).toBe(201)
    expect(getProgressLabel(state)).toBe("1 / 1")

    state = studyRoundReducer(state, { type: "SET_TYPED_ANSWER", value: "bac" })
    expect(state.typedAnswer).toBe("bac")

    state = studyRoundReducer(state, { type: "SWITCH_TO_CHOICES" })
    expect(state.preferChoicesOverTyped).toBe(true)
    expect(state.typedAnswer).toBe("")

    state = studyRoundReducer(state, { type: "USE_HINT" })
    expect(state.hintRevealed).toBe(true)
    expect(state.usedHintForCurrent).toBe(true)

    state = studyRoundReducer(state, { type: "SUBMIT_START", selectedOption: "Bacán" })
    expect(state.phase).toBe("SUBMITTING")
    expect(state.selectedOption).toBe("Bacán")

    // Double submit while SUBMITTING is ignored
    const afterDoubleSubmit = studyRoundReducer(state, {
      type: "SUBMIT_START",
      selectedOption: "Otro",
    })
    expect(afterDoubleSubmit).toBe(state)
    expect(afterDoubleSubmit.selectedOption).toBe("Bacán")

    // Submit error recovers back to QUESTION
    const errored = studyRoundReducer(state, { type: "SUBMIT_ERROR", message: "Network error" })
    expect(errored.phase).toBe("QUESTION")
    expect(errored.selectedOption).toBeNull()
    expect(errored.errorMessage).toBe("Network error")
  })

  it("queues missed first-try questions into redemptionQueue, avoids infinite loop on second miss, and completes to ROUND_DOSSIER", () => {
    const q1 = makeQuestion(201, "Guagua")
    const q2 = makeQuestion(202, "Che")
    const q3 = makeQuestion(203, "Parce")

    let state = studyRoundReducer(createInitialStudyRoundState(), {
      type: "LOAD_SUCCESS",
      payload: new StudyRoundPayload({
        id_round: "r-2",
        mode: "DUE",
        total_due: 3,
        questions: [q1, q2, q3],
      }),
    })

    // Q1: correct -> chain 1
    state = studyRoundReducer(state, { type: "SUBMIT_START", selectedOption: "Guagua" })
    state = studyRoundReducer(state, {
      type: "SUBMIT_SUCCESS",
      result: makeAnswerResult(201, true, 1, 1),
    })
    expect(state.phase).toBe("REVIEW_REVEAL")
    expect(state.currentChain).toBe(1)
    expect(state.firstTryCorrectCount).toBe(1)
    expect(state.redemptionQueue).toHaveLength(0)

    state = studyRoundReducer(state, { type: "NEXT_QUESTION" })
    expect(state.phase).toBe("QUESTION")
    expect(getProgressLabel(state)).toBe("2 / 3")

    // Q2: miss -> queued for redemption, chain resets to 0
    state = studyRoundReducer(state, { type: "SUBMIT_START", selectedOption: "Wrong" })
    state = studyRoundReducer(state, {
      type: "SUBMIT_SUCCESS",
      result: makeAnswerResult(202, false, 0, 1),
    })
    expect(state.redemptionQueue).toHaveLength(1)
    expect(state.redemptionQueue[0].id_sense).toBe(202)
    expect(getRemainingMissedCount(state)).toBe(1)

    state = studyRoundReducer(state, { type: "NEXT_QUESTION" })
    expect(getProgressLabel(state)).toBe("3 / 3")

    // Q3: miss -> queued for redemption
    state = studyRoundReducer(state, { type: "SUBMIT_START", selectedOption: "Wrong" })
    state = studyRoundReducer(state, {
      type: "SUBMIT_SUCCESS",
      result: makeAnswerResult(203, false, 0, 1),
    })
    expect(state.redemptionQueue).toHaveLength(2)
    expect(hasMoreQuestions(state)).toBe(true)

    // Enter redemption pass -> Q2
    state = studyRoundReducer(state, { type: "NEXT_QUESTION" })
    expect(state.phase).toBe("QUESTION")
    expect(state.inRedemptionPass).toBe(true)
    expect(getCurrentQuestion(state)?.id_sense).toBe(202)
    expect(getProgressLabel(state)).toBe("Redemption 1 / 2")
    expect(getRemainingMissedCount(state)).toBe(1)

    // Redemption Q2: correct -> redeemedCount increments, does NOT re-queue
    state = studyRoundReducer(state, { type: "SUBMIT_START", selectedOption: "Che" })
    state = studyRoundReducer(state, {
      type: "SUBMIT_SUCCESS",
      result: makeAnswerResult(202, true, 0, 1, true),
    })
    expect(state.redeemedCount).toBe(1)
    expect(state.redemptionQueue).toHaveLength(2)

    // Next -> Redemption Q3
    state = studyRoundReducer(state, { type: "NEXT_QUESTION" })
    expect(getCurrentQuestion(state)?.id_sense).toBe(203)
    expect(getProgressLabel(state)).toBe("Redemption 2 / 2")
    expect(hasMoreQuestions(state)).toBe(false)

    // Redemption Q3: miss again -> must NOT re-queue or loop infinitely
    state = studyRoundReducer(state, { type: "SUBMIT_START", selectedOption: "StillWrong" })
    state = studyRoundReducer(state, {
      type: "SUBMIT_SUCCESS",
      result: makeAnswerResult(203, false, 0, 1, true),
    })
    expect(state.redeemedCount).toBe(1)
    expect(state.redemptionQueue).toHaveLength(2)

    // Next -> COMPLETING -> ROUND_DOSSIER
    state = studyRoundReducer(state, { type: "NEXT_QUESTION" })
    expect(state.phase).toBe("COMPLETING")

    const summary = new RoundSummaryPayload({
      id_round: "r-2",
      mode: "DUE",
      total_questions: 3,
      correct_first_try: 1,
      redeemed_count: 1,
      accuracy_percent: 33.3,
      best_chain: 1,
      total_xp_earned: 60,
      new_total_xp: 1310,
      new_level: 2,
    })
    state = studyRoundReducer(state, { type: "COMPLETE_SUCCESS", summary })
    expect(state.phase).toBe("ROUND_DOSSIER")
    expect(state.summary?.redeemed_count).toBe(1)
  })
})
