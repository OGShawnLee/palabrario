import {
  type ArenaQuestion,
  type ArenaRoomState,
  MatchStatus,
  type MatchSummary,
  type RoundResultPayload,
} from "@bindings/palabrario/pkg/models/index.js"

export type RoomStage =
  | "CONNECTING"
  | "WAITING"
  | "COUNTDOWN"
  | "QUESTION"
  | "ROUND_RESULT"
  | "PODIUM"
  | "ERROR"

export type SocketConnectionState = "CONNECTED" | "DISCONNECTED" | "RECONNECTING"

export interface ArenaRoomMachineState {
  stage: RoomStage
  connection: SocketConnectionState
  roomState: ArenaRoomState | null
  countdownSeconds: number
  currentQuestion: ArenaQuestion | null
  roundResult: RoundResultPayload | null
  podiumSummary: MatchSummary | null
  selectedOption: string | null
  isStartingMatch: boolean
  isSubmittingAnswer: boolean
  hasLeftDeliberately: boolean
  hasPodiumArrived: boolean
  actionError: string
  errorMessage: string
}

export type ArenaRoomEvent =
  | { type: "CONNECT_REQUEST"; codeValid: boolean; errorMessage?: string }
  | { type: "CONNECT_FAILED"; errorMessage: string }
  | { type: "ROOM_STATE"; payload: ArenaRoomState }
  | { type: "COUNTDOWN"; seconds: number }
  | { type: "COUNTDOWN_TICK" }
  | { type: "QUESTION"; payload: ArenaQuestion }
  | { type: "ROUND_RESULT"; payload: RoundResultPayload }
  | { type: "PODIUM"; payload: MatchSummary }
  | { type: "SERVER_ERROR"; error: string }
  | { type: "WS_CLOSED" }
  | { type: "RECONNECT_REQUEST" }
  | { type: "RECONNECT_SUCCESS" }
  | { type: "RECONNECT_FAILED"; errorMessage: string }
  | { type: "START_MATCH_REQUEST" }
  | { type: "START_MATCH_SETTLED"; error?: string }
  | { type: "ANSWER_SUBMIT_REQUEST"; option: string }
  | { type: "ANSWER_SUBMIT_SETTLED"; error?: string }
  | { type: "LEAVE_DELIBERATELY" }

export function createInitialArenaRoomState(): ArenaRoomMachineState {
  return {
    stage: "CONNECTING",
    connection: "CONNECTED",
    roomState: null,
    countdownSeconds: 3,
    currentQuestion: null,
    roundResult: null,
    podiumSummary: null,
    selectedOption: null,
    isStartingMatch: false,
    isSubmittingAnswer: false,
    hasLeftDeliberately: false,
    hasPodiumArrived: false,
    actionError: "",
    errorMessage: "",
  }
}

function handleConnectRequest(
  event: Extract<ArenaRoomEvent, { type: "CONNECT_REQUEST" }>,
): ArenaRoomMachineState {
  if (!event.codeValid) {
    return {
      ...createInitialArenaRoomState(),
      stage: "ERROR",
      connection: "DISCONNECTED",
      errorMessage: event.errorMessage || "Invalid room code.",
    }
  }
  return createInitialArenaRoomState()
}

function handleWsClosed(state: ArenaRoomMachineState): ArenaRoomMachineState {
  if (
    state.hasPodiumArrived ||
    state.hasLeftDeliberately ||
    state.stage === "PODIUM" ||
    state.stage === "ERROR"
  ) {
    return state
  }
  return {
    ...state,
    connection: "DISCONNECTED",
  }
}

function handleReconnectRequest(state: ArenaRoomMachineState): ArenaRoomMachineState {
  if (
    state.connection === "RECONNECTING" ||
    state.stage === "PODIUM" ||
    state.stage === "ERROR" ||
    state.hasLeftDeliberately
  ) {
    return state
  }
  return {
    ...state,
    connection: "RECONNECTING",
    actionError: "",
  }
}

function handleAnswerSubmitRequest(
  state: ArenaRoomMachineState,
  option: string,
): ArenaRoomMachineState {
  if (
    state.stage !== "QUESTION" ||
    state.currentQuestion === null ||
    state.selectedOption !== null ||
    state.isSubmittingAnswer
  ) {
    return state
  }
  return {
    ...state,
    selectedOption: option,
    isSubmittingAnswer: true,
    actionError: "",
  }
}

export function transitionArenaRoom(
  state: ArenaRoomMachineState,
  event: ArenaRoomEvent,
): ArenaRoomMachineState {
  switch (event.type) {
    case "CONNECT_REQUEST":
      return handleConnectRequest(event)

    case "CONNECT_FAILED":
      return {
        ...state,
        stage: "ERROR",
        connection: "DISCONNECTED",
        isStartingMatch: false,
        isSubmittingAnswer: false,
        errorMessage: event.errorMessage,
      }

    case "ROOM_STATE": {
      const shouldEnterWaiting =
        state.stage === "CONNECTING" ||
        event.payload.status === MatchStatus.MatchStatusWaiting
      return {
        ...state,
        roomState: event.payload,
        connection: "CONNECTED",
        stage: shouldEnterWaiting ? "WAITING" : state.stage,
      }
    }

    case "COUNTDOWN":
      return {
        ...state,
        stage: "COUNTDOWN",
        connection: "CONNECTED",
        actionError: "",
        countdownSeconds: Math.max(1, event.seconds || 3),
      }

    case "COUNTDOWN_TICK":
      if (state.stage !== "COUNTDOWN" || state.countdownSeconds <= 1) {
        return state
      }
      return {
        ...state,
        countdownSeconds: state.countdownSeconds - 1,
      }

    case "QUESTION":
      return {
        ...state,
        stage: "QUESTION",
        connection: "CONNECTED",
        currentQuestion: event.payload,
        roundResult: null,
        selectedOption: null,
        isSubmittingAnswer: false,
        actionError: "",
      }

    case "ROUND_RESULT":
      return {
        ...state,
        stage: "ROUND_RESULT",
        connection: "CONNECTED",
        roundResult: event.payload,
        isSubmittingAnswer: false,
        roomState: state.roomState
          ? {
              ...state.roomState,
              participants: event.payload.leaderboard,
            }
          : null,
      }

    case "PODIUM":
      return {
        ...state,
        stage: "PODIUM",
        connection: "CONNECTED",
        hasPodiumArrived: true,
        actionError: "",
        podiumSummary: event.payload,
        isStartingMatch: false,
        isSubmittingAnswer: false,
      }

    case "SERVER_ERROR":
      return {
        ...state,
        stage: "ERROR",
        connection: "DISCONNECTED",
        isStartingMatch: false,
        isSubmittingAnswer: false,
        errorMessage: event.error || "Room unavailable.",
      }

    case "WS_CLOSED":
      return handleWsClosed(state)

    case "RECONNECT_REQUEST":
      return handleReconnectRequest(state)

    case "RECONNECT_SUCCESS":
      return {
        ...state,
        connection: "CONNECTED",
      }

    case "RECONNECT_FAILED":
      return {
        ...state,
        stage: "ERROR",
        connection: "DISCONNECTED",
        errorMessage: event.errorMessage,
      }

    case "START_MATCH_REQUEST":
      if (state.stage !== "WAITING" || state.isStartingMatch) {
        return state
      }
      return {
        ...state,
        isStartingMatch: true,
        actionError: "",
      }

    case "START_MATCH_SETTLED":
      return {
        ...state,
        isStartingMatch: false,
        actionError: event.error ?? state.actionError,
      }

    case "ANSWER_SUBMIT_REQUEST":
      return handleAnswerSubmitRequest(state, event.option)

    case "ANSWER_SUBMIT_SETTLED":
      if (event.error) {
        return {
          ...state,
          selectedOption: null,
          isSubmittingAnswer: false,
          actionError: event.error,
        }
      }
      return {
        ...state,
        isSubmittingAnswer: false,
      }

    case "LEAVE_DELIBERATELY":
      return {
        ...state,
        hasLeftDeliberately: true,
        isStartingMatch: false,
        isSubmittingAnswer: false,
      }
  }
}
