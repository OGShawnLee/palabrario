import type { ArenaRoomEvent, IArenaAPI } from "@/api/contract/arena.contract"
import { isWailsRuntime } from "@/api/config"
import * as Wails from "@bindings/palabrario/app/app.js"
import {
  ArenaQuestion,
  ArenaRoomState,
  type CreateMatchRequest,
  type MatchPackage,
  type MatchReplayDetail,
  MatchSummary,
  type PublicMatchItem,
  RoundResultPayload,
} from "@bindings/palabrario/pkg/models/index.js"
import { Events } from "@wailsio/runtime"

function isNotFoundError(err: unknown): boolean {
  let msg = ""
  if (err instanceof Error) {
    msg = err.message
  } else if (typeof err === "string") {
    msg = err
  }
  const lower = msg.toLowerCase()
  return (
    lower.includes("not found") ||
    lower.includes("no encontrada") ||
    lower.includes("no encontrado") ||
    lower.includes("not_found") ||
    lower.includes("404")
  )
}

function normalizeRoomEvent(raw: unknown): ArenaRoomEvent | null {
  if (!raw || typeof raw !== "object") return null
  const evt = raw as { type?: unknown; payload?: unknown }
  if (typeof evt.type !== "string") return null

  switch (evt.type) {
    case "ROOM_STATE":
      return {
        type: "ROOM_STATE",
        payload: ArenaRoomState.createFrom(evt.payload),
      }
    case "COUNTDOWN": {
      const p = evt.payload as { seconds?: unknown } | undefined
      return {
        type: "COUNTDOWN",
        payload: { seconds: typeof p?.seconds === "number" ? p.seconds : 3 },
      }
    }
    case "QUESTION":
      return {
        type: "QUESTION",
        payload: ArenaQuestion.createFrom(evt.payload),
      }
    case "ROUND_RESULT":
      return {
        type: "ROUND_RESULT",
        payload: RoundResultPayload.createFrom(evt.payload),
      }
    case "PODIUM":
      return {
        type: "PODIUM",
        payload: MatchSummary.createFrom(evt.payload),
      }
    case "ERROR": {
      const p = evt.payload as { error?: unknown } | undefined
      return {
        type: "ERROR",
        payload: {
          error:
            typeof p?.error === "string" && p.error.trim().length > 0
              ? p.error
              : "Unexpected arena room error.",
        },
      }
    }
    default:
      return null
  }
}

export class WailsArenaAdapter implements IArenaAPI {
  async listPublicWaitingMatches(limit = 20): Promise<PublicMatchItem[]> {
    return (await Wails.ListPublicWaitingMatches(limit)) ?? []
  }

  async prepareMatch(req: CreateMatchRequest): Promise<MatchPackage> {
    const pkg = await Wails.PrepareMatch(req)
    if (!pkg) throw new Error("Could not prepare the match")
    return pkg
  }

  async findMatchRoom(roomCode: string): Promise<PublicMatchItem | null> {
    return (await Wails.FindMatchRoom(roomCode)) ?? null
  }

  async joinMatch(roomCode: string): Promise<MatchPackage> {
    const pkg = await Wails.JoinArenaMatch(roomCode)
    if (!pkg) throw new Error("Room not found")
    return pkg
  }

  async listMatchHistory(limit = 20): Promise<MatchSummary[]> {
    return (await Wails.ListMatchHistory(limit)) ?? []
  }

  async getMatchReplay(matchId: string): Promise<MatchReplayDetail | null> {
    try {
      return (await Wails.GetMatchReplay(matchId)) ?? null
    } catch (err) {
      if (isNotFoundError(err)) {
        return null
      }
      throw err
    }
  }

  async connectRoom(roomCode: string): Promise<void> {
    await Wails.ConnectArenaRoom(roomCode)
  }

  async startMatch(): Promise<void> {
    await Wails.StartArenaMatch()
  }

  async submitAnswer(roundNumber: number, selectedOption: string): Promise<void> {
    await Wails.SubmitArenaAnswer(roundNumber, selectedOption)
  }

  async leaveRoom(): Promise<void> {
    await Wails.LeaveArenaRoom()
  }

  onRoomEvent(callback: (event: ArenaRoomEvent) => void): () => void {
    if (!isWailsRuntime()) {
      return () => {}
    }
    return Events.On("arena:ws_message", (ev) => {
      const raw = Array.isArray(ev?.data) ? ev.data[0] : ev?.data
      const normalized = normalizeRoomEvent(raw)
      if (normalized) {
        callback(normalized)
      }
    })
  }

  onRoomClosed(callback: (reason: string) => void): () => void {
    if (!isWailsRuntime()) {
      return () => {}
    }
    return Events.On("arena:ws_closed", (ev) => {
      const raw = Array.isArray(ev?.data) ? ev.data[0] : ev?.data
      const payload = raw as { error?: unknown } | undefined
      const reason =
        typeof payload?.error === "string" && payload.error.trim().length > 0
          ? payload.error
          : "Connection to the arena room closed."
      callback(reason)
    })
  }
}
