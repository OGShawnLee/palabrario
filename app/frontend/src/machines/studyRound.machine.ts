import type {
  RoundAnswerResult,
  RoundSummaryPayload,
  StudyRoundPayload,
  StudyRoundQuestion,
} from "@bindings/palabrario/pkg/models/index.js"

export type StudyRoundPhase =
  | "IDLE"
  | "LOADING"
  | "EMPTY"
  | "QUESTION"
  | "SUBMITTING"
  | "REVIEW_REVEAL"
  | "COMPLETING"
  | "ROUND_DOSSIER"
  | "ERROR"

export interface StudyRoundState {
  phase: StudyRoundPhase
  roundId: string | null
  deckId: number | null
  deckTitle: string | null
  mode: string
  totalDue: number
  questions: StudyRoundQuestion[]
  redemptionQueue: StudyRoundQuestion[]
  currentIndex: number
  inRedemptionPass: boolean
  hintRevealed: boolean
  usedHintForCurrent: boolean
  eliminatedOptions: string[]
  preferChoicesOverTyped: boolean
  selectedOption: string | null
  typedAnswer: string
  lastAnswerResult: RoundAnswerResult | null
  currentChain: number
  bestChain: number
  answeredCount: number
  firstTryCorrectCount: number
  redeemedCount: number
  questionStartedAtMs: number
  summary: RoundSummaryPayload | null
  errorMessage: string | null
}

export type StudyRoundEvent =
  | { type: "LOAD_START"; deckId?: number | null; mode?: string }
  | { type: "LOAD_SUCCESS"; payload: StudyRoundPayload; nowMs?: number }
  | { type: "LOAD_ERROR"; message: string }
  | { type: "USE_HINT" }
  | { type: "SWITCH_TO_CHOICES" }
  | { type: "SET_TYPED_ANSWER"; value: string }
  | { type: "SUBMIT_START"; selectedOption: string }
  | { type: "SUBMIT_SUCCESS"; result: RoundAnswerResult }
  | { type: "SUBMIT_ERROR"; message: string }
  | { type: "NEXT_QUESTION"; nowMs?: number }
  | { type: "COMPLETE_START" }
  | { type: "COMPLETE_SUCCESS"; summary: RoundSummaryPayload }
  | { type: "COMPLETE_ERROR"; message: string }

export function createInitialStudyRoundState(): StudyRoundState {
  return {
    phase: "IDLE",
    roundId: null,
    deckId: null,
    deckTitle: null,
    mode: "AUTO",
    totalDue: 0,
    questions: [],
    redemptionQueue: [],
    currentIndex: 0,
    inRedemptionPass: false,
    hintRevealed: false,
    usedHintForCurrent: false,
    eliminatedOptions: [],
    preferChoicesOverTyped: false,
    selectedOption: null,
    typedAnswer: "",
    lastAnswerResult: null,
    currentChain: 0,
    bestChain: 0,
    answeredCount: 0,
    firstTryCorrectCount: 0,
    redeemedCount: 0,
    questionStartedAtMs: 0,
    summary: null,
    errorMessage: null,
  }
}

export function getCurrentQuestion(state: StudyRoundState): StudyRoundQuestion | null {
  const queue = state.inRedemptionPass ? state.redemptionQueue : state.questions
  return queue[state.currentIndex] ?? null
}

export function getProgressLabel(state: StudyRoundState): string {
  const queue = state.inRedemptionPass ? state.redemptionQueue : state.questions
  if (queue.length === 0 || state.currentIndex < 0 || state.currentIndex >= queue.length) {
    return ""
  }
  const position = `${state.currentIndex + 1} / ${queue.length}`
  return state.inRedemptionPass ? `Redemption ${position}` : position
}

export function hasMoreQuestions(state: StudyRoundState): boolean {
  if (!state.inRedemptionPass) {
    return (
      state.currentIndex + 1 < state.questions.length || state.redemptionQueue.length > 0
    )
  }
  return state.currentIndex + 1 < state.redemptionQueue.length
}

export function getRemainingMissedCount(state: StudyRoundState): number {
  if (!state.inRedemptionPass) {
    return state.redemptionQueue.length
  }
  return Math.max(0, state.redemptionQueue.length - state.currentIndex - 1)
}

export function studyRoundReducer(
  state: StudyRoundState,
  event: StudyRoundEvent,
): StudyRoundState {
  switch (event.type) {
    case "LOAD_START":
      return {
        ...createInitialStudyRoundState(),
        phase: "LOADING",
        deckId: event.deckId ?? null,
        mode: event.mode ?? "AUTO",
      }

    case "LOAD_SUCCESS": {
      const questions = event.payload.questions ?? []
      if (questions.length === 0) {
        return {
          ...createInitialStudyRoundState(),
          phase: "EMPTY",
          roundId: event.payload.id_round,
          deckId: event.payload.deck_id ?? null,
          deckTitle: event.payload.deck_title ?? null,
          mode: event.payload.mode,
          totalDue: event.payload.total_due,
          questions: [],
        }
      }
      return {
        ...createInitialStudyRoundState(),
        phase: "QUESTION",
        roundId: event.payload.id_round,
        deckId: event.payload.deck_id ?? null,
        deckTitle: event.payload.deck_title ?? null,
        mode: event.payload.mode,
        totalDue: event.payload.total_due,
        questions,
        currentIndex: 0,
        inRedemptionPass: false,
        questionStartedAtMs: event.nowMs ?? 0,
      }
    }

    case "LOAD_ERROR":
      return {
        ...state,
        phase: "ERROR",
        errorMessage: event.message,
      }

    case "USE_HINT":
      if (state.phase !== "QUESTION") {
        return state
      }
      return {
        ...state,
        hintRevealed: true,
        usedHintForCurrent: true,
      }

    case "SWITCH_TO_CHOICES":
      if (state.phase !== "QUESTION") {
        return state
      }
      return {
        ...state,
        preferChoicesOverTyped: true,
        typedAnswer: "",
      }

    case "SET_TYPED_ANSWER":
      if (state.phase !== "QUESTION") {
        return state
      }
      return {
        ...state,
        typedAnswer: event.value,
      }

    case "SUBMIT_START": {
      if (state.phase !== "QUESTION" || getCurrentQuestion(state) === null) {
        return state
      }
      return {
        ...state,
        phase: "SUBMITTING",
        selectedOption: event.selectedOption,
        errorMessage: null,
      }
    }

    case "SUBMIT_SUCCESS": {
      if (state.phase !== "SUBMITTING") {
        return state
      }
      const current = getCurrentQuestion(state)
      const isCorrect = event.result.is_correct

      let redemptionQueue = state.redemptionQueue
      let answeredCount = state.answeredCount
      let firstTryCorrectCount = state.firstTryCorrectCount
      let redeemedCount = state.redeemedCount

      if (!state.inRedemptionPass) {
        answeredCount += 1
        if (isCorrect) {
          firstTryCorrectCount += 1
        } else if (current) {
          redemptionQueue = [...state.redemptionQueue, current]
        }
      } else if (isCorrect) {
        redeemedCount += 1
      }

      return {
        ...state,
        phase: "REVIEW_REVEAL",
        lastAnswerResult: event.result,
        redemptionQueue,
        currentChain: event.result.current_chain,
        bestChain: event.result.best_chain,
        answeredCount,
        firstTryCorrectCount,
        redeemedCount,
        errorMessage: null,
      }
    }

    case "SUBMIT_ERROR":
      if (state.phase !== "SUBMITTING") {
        return state
      }
      return {
        ...state,
        phase: "QUESTION",
        selectedOption: null,
        errorMessage: event.message,
      }

    case "NEXT_QUESTION": {
      if (state.phase !== "REVIEW_REVEAL") {
        return state
      }
      const resetPerQuestion = {
        hintRevealed: false,
        usedHintForCurrent: false,
        eliminatedOptions: [] as string[],
        preferChoicesOverTyped: false,
        selectedOption: null,
        typedAnswer: "",
        lastAnswerResult: null,
        errorMessage: null,
        questionStartedAtMs: event.nowMs ?? 0,
      }

      if (!state.inRedemptionPass) {
        if (state.currentIndex + 1 < state.questions.length) {
          return {
            ...state,
            ...resetPerQuestion,
            phase: "QUESTION",
            currentIndex: state.currentIndex + 1,
          }
        }
        if (state.redemptionQueue.length > 0) {
          return {
            ...state,
            ...resetPerQuestion,
            phase: "QUESTION",
            inRedemptionPass: true,
            currentIndex: 0,
          }
        }
        return {
          ...state,
          ...resetPerQuestion,
          phase: "COMPLETING",
        }
      }

      if (state.currentIndex + 1 < state.redemptionQueue.length) {
        return {
          ...state,
          ...resetPerQuestion,
          phase: "QUESTION",
          currentIndex: state.currentIndex + 1,
        }
      }

      return {
        ...state,
        ...resetPerQuestion,
        phase: "COMPLETING",
      }
    }

    case "COMPLETE_START":
      return {
        ...state,
        phase: "COMPLETING",
        errorMessage: null,
      }

    case "COMPLETE_SUCCESS":
      return {
        ...state,
        phase: "ROUND_DOSSIER",
        summary: event.summary,
        errorMessage: null,
      }

    case "COMPLETE_ERROR":
      return {
        ...state,
        phase: "ERROR",
        errorMessage: event.message,
      }
  }
}
