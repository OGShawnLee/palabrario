// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { describe, expect, it } from "bun:test"
import {
  ArenaParticipant,
  MatchStatus,
  type ArenaQuestion,
  type ArenaRoomState,
  type MatchSummary,
  type RoundResultPayload,
} from "@bindings/palabrario/pkg/models/index.js"
import {
  createInitialArenaRoomState,
  transitionArenaRoom,
} from "../arenaRoom.machine"

function makeRoomState(status: MatchStatus = MatchStatus.MatchStatusWaiting): ArenaRoomState {
  return {
    room_code: "ABC123",
    deck_id: 1,
    deck_title: "Modismos",
    status,
    total_rounds: 3,
    round_time_sec: 15,
    current_round: 0,
    participants: [
      new ArenaParticipant({
        id_user: "user-1",
        user_name: "host",
        name: "Host",
        score: 0,
        is_host: true,
      }),
    ],
  }
}

const sampleQuestion: ArenaQuestion = {
  round_number: 1,
  modality: "DEFINITION_TO_WORD",
  prompt: "Conversación después de comer",
  options: ["Sobremesa", "Madrugada", "Siesta", "Tertulia"],
  explanation: "Sobremesa es la charla tras la comida.",
  time_limit_secs: 15,
}

const sampleRoundResult: RoundResultPayload = {
  round_number: 1,
  id_sense: 101,
  correct_option: "Sobremesa",
  explanation: "Sobremesa es la charla tras la comida.",
  leaderboard: [
    new ArenaParticipant({
      id_user: "user-1",
      user_name: "host",
      name: "Host",
      score: 100,
      is_host: true,
    }),
  ],
}

const samplePodium: MatchSummary = {
  id_match: "match-10",
  room_code: "ABC123",
  id_deck: 1,
  deck_title: "Modismos",
  winner_user_id: "user-1",
  status: MatchStatus.MatchStatusFinished,
  total_rounds: 3,
  round_time_sec: 15,
  podium: [
    new ArenaParticipant({
      id_user: "user-1",
      user_name: "host",
      name: "Host",
      score: 300,
      is_host: true,
    }),
  ],
  finished_at: "2026-12-06T00:00:00Z",
}

describe("arenaRoom.machine", () => {
  it("handles invalid and valid CONNECT_REQUEST and CONNECT_FAILED", () => {
    const initial = createInitialArenaRoomState()
    const invalid = transitionArenaRoom(initial, {
      type: "CONNECT_REQUEST",
      codeValid: false,
      errorMessage: "Invalid room code.",
    })
    expect(invalid.stage).toBe("ERROR")
    expect(invalid.connection).toBe("DISCONNECTED")
    expect(invalid.errorMessage).toBe("Invalid room code.")

    const connecting = transitionArenaRoom(invalid, {
      type: "CONNECT_REQUEST",
      codeValid: true,
    })
    expect(connecting.stage).toBe("CONNECTING")
    expect(connecting.connection).toBe("CONNECTED")
    expect(connecting.errorMessage).toBe("")

    const failed = transitionArenaRoom(connecting, {
      type: "CONNECT_FAILED",
      errorMessage: "Room not found.",
    })
    expect(failed.stage).toBe("ERROR")
    expect(failed.connection).toBe("DISCONNECTED")
    expect(failed.errorMessage).toBe("Room not found.")
  })

  it("transitions through WAITING -> COUNTDOWN -> QUESTION -> ROUND_RESULT -> PODIUM", () => {
    let state = createInitialArenaRoomState()

    state = transitionArenaRoom(state, {
      type: "ROOM_STATE",
      payload: makeRoomState(MatchStatus.MatchStatusWaiting),
    })
    expect(state.stage).toBe("WAITING")

    state = transitionArenaRoom(state, { type: "COUNTDOWN", seconds: 3 })
    expect(state.stage).toBe("COUNTDOWN")
    expect(state.countdownSeconds).toBe(3)

    state = transitionArenaRoom(state, { type: "COUNTDOWN_TICK" })
    expect(state.countdownSeconds).toBe(2)
    state = transitionArenaRoom(state, { type: "COUNTDOWN_TICK" })
    expect(state.countdownSeconds).toBe(1)
    state = transitionArenaRoom(state, { type: "COUNTDOWN_TICK" })
    expect(state.countdownSeconds).toBe(1)

    state = transitionArenaRoom(state, { type: "QUESTION", payload: sampleQuestion })
    expect(state.stage).toBe("QUESTION")
    expect(state.selectedOption).toBeNull()

    state = transitionArenaRoom(state, {
      type: "ROUND_RESULT",
      payload: sampleRoundResult,
    })
    expect(state.stage).toBe("ROUND_RESULT")
    expect(state.roomState?.participants[0]?.score).toBe(100)

    state = transitionArenaRoom(state, { type: "PODIUM", payload: samplePodium })
    expect(state.stage).toBe("PODIUM")
    expect(state.hasPodiumArrived).toBe(true)
    expect(state.connection).toBe("CONNECTED")
    expect(state.podiumSummary).toEqual(samplePodium)
  })

  it("updates roomState on ROOM_STATE without regressing QUESTION, ROUND_RESULT, or PODIUM", () => {
    const activePayload = makeRoomState(MatchStatus.MatchStatusInProgress)

    let state = createInitialArenaRoomState()
    state = transitionArenaRoom(state, { type: "QUESTION", payload: sampleQuestion })
    state = transitionArenaRoom(state, { type: "ROOM_STATE", payload: activePayload })
    expect(state.stage).toBe("QUESTION")
    expect(state.roomState).toEqual(activePayload)

    state = transitionArenaRoom(state, { type: "ROUND_RESULT", payload: sampleRoundResult })
    state = transitionArenaRoom(state, { type: "ROOM_STATE", payload: activePayload })
    expect(state.stage).toBe("ROUND_RESULT")

    state = transitionArenaRoom(state, { type: "PODIUM", payload: samplePodium })
    state = transitionArenaRoom(state, { type: "ROOM_STATE", payload: activePayload })
    expect(state.stage).toBe("PODIUM")
  })

  it("handles disconnect/reconnect and ignores WS_CLOSED after PODIUM or deliberate leave", () => {
    let state = createInitialArenaRoomState()
    state = transitionArenaRoom(state, {
      type: "ROOM_STATE",
      payload: makeRoomState(MatchStatus.MatchStatusWaiting),
    })

    // Mid-match disconnect -> DISCONNECTED -> RECONNECTING -> CONNECTED
    state = transitionArenaRoom(state, { type: "WS_CLOSED" })
    expect(state.connection).toBe("DISCONNECTED")

    state = transitionArenaRoom(state, { type: "RECONNECT_REQUEST" })
    expect(state.connection).toBe("RECONNECTING")
    // Duplicate reconnect ignored
    expect(transitionArenaRoom(state, { type: "RECONNECT_REQUEST" })).toBe(state)

    state = transitionArenaRoom(state, { type: "RECONNECT_SUCCESS" })
    expect(state.connection).toBe("CONNECTED")

    // Reconnect failure moves to ERROR
    const reconnErr = transitionArenaRoom(
      transitionArenaRoom(state, { type: "WS_CLOSED" }),
      { type: "RECONNECT_FAILED", errorMessage: "Timeout" },
    )
    expect(reconnErr.stage).toBe("ERROR")
    expect(reconnErr.errorMessage).toBe("Timeout")

    // Post-podium WS_CLOSED does NOT mark disconnected
    const podiumState = transitionArenaRoom(state, {
      type: "PODIUM",
      payload: samplePodium,
    })
    const afterPodiumClose = transitionArenaRoom(podiumState, { type: "WS_CLOSED" })
    expect(afterPodiumClose.connection).toBe("CONNECTED")
    expect(afterPodiumClose.stage).toBe("PODIUM")

    // Deliberate leave WS_CLOSED does NOT mark disconnected
    const leftState = transitionArenaRoom(state, { type: "LEAVE_DELIBERATELY" })
    expect(leftState.hasLeftDeliberately).toBe(true)
    const afterLeaveClose = transitionArenaRoom(leftState, { type: "WS_CLOSED" })
    expect(afterLeaveClose.connection).toBe("CONNECTED")
  })

  it("enforces START_MATCH_REQUEST and ANSWER_SUBMIT_REQUEST guards", () => {
    const connecting = createInitialArenaRoomState()
    // Ignored when not WAITING
    expect(transitionArenaRoom(connecting, { type: "START_MATCH_REQUEST" })).toBe(connecting)

    let waiting = transitionArenaRoom(connecting, {
      type: "ROOM_STATE",
      payload: makeRoomState(MatchStatus.MatchStatusWaiting),
    })
    waiting = transitionArenaRoom(waiting, { type: "START_MATCH_REQUEST" })
    expect(waiting.isStartingMatch).toBe(true)
    // Duplicate start ignored while in-flight
    expect(transitionArenaRoom(waiting, { type: "START_MATCH_REQUEST" })).toBe(waiting)

    waiting = transitionArenaRoom(waiting, {
      type: "START_MATCH_SETTLED",
      error: "Need 2 players",
    })
    expect(waiting.isStartingMatch).toBe(false)
    expect(waiting.actionError).toBe("Need 2 players")

    // Answer submit ignored outside QUESTION
    expect(
      transitionArenaRoom(waiting, {
        type: "ANSWER_SUBMIT_REQUEST",
        option: "Sobremesa",
      }),
    ).toBe(waiting)

    let question = transitionArenaRoom(waiting, {
      type: "QUESTION",
      payload: sampleQuestion,
    })
    question = transitionArenaRoom(question, {
      type: "ANSWER_SUBMIT_REQUEST",
      option: "Sobremesa",
    })
    expect(question.selectedOption).toBe("Sobremesa")
    expect(question.isSubmittingAnswer).toBe(true)

    // Duplicate answer ignored while already selected/submitting
    expect(
      transitionArenaRoom(question, {
        type: "ANSWER_SUBMIT_REQUEST",
        option: "Siesta",
      }),
    ).toBe(question)

    // Error reverts selectedOption so player can retry
    question = transitionArenaRoom(question, {
      type: "ANSWER_SUBMIT_SETTLED",
      error: "Network error",
    })
    expect(question.selectedOption).toBeNull()
    expect(question.isSubmittingAnswer).toBe(false)
    expect(question.actionError).toBe("Network error")
  })

  it("handles SERVER_ERROR cleanly", () => {
    const state = transitionArenaRoom(createInitialArenaRoomState(), {
      type: "SERVER_ERROR",
      error: "Host closed room.",
    })
    expect(state.stage).toBe("ERROR")
    expect(state.connection).toBe("DISCONNECTED")
    expect(state.errorMessage).toBe("Host closed room.")
  })
})
