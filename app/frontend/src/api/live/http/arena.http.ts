import type { ArenaRoomEvent, IArenaAPI } from "@/api/contract/arena.contract"
import {
  ArenaQuestion,
  ArenaRoomState,
  type CreateMatchRequest,
  MatchPackage,
  type MatchReplayDetail,
  MatchSummary,
  type PublicMatchItem,
  RoundResultPayload,
} from "@bindings/palabrario/pkg/models/index.js"
import {
  buildRealtimeWsUrl,
  getAccessToken,
  getRefreshToken,
  HTTPAPIError,
  refreshSessionSingleFlight,
  requestJSON,
} from "./http.client"

export type ArenaConnectionState = "connecting" | "connected" | "reconnecting" | "disconnected"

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

export class HTTPArenaAdapter implements IArenaAPI {
  private ws: WebSocket | null = null
  private deliberateClose = false
  private connectionState: ArenaConnectionState = "disconnected"
  private readonly roomEventListeners = new Set<(event: ArenaRoomEvent) => void>()
  private readonly roomClosedListeners = new Set<(reason: string) => void>()

  getConnectionState(): ArenaConnectionState {
    return this.connectionState
  }

  async listPublicWaitingMatches(limit = 20): Promise<PublicMatchItem[]> {
    const path =
      limit > 0
        ? `/api/v1/arena/matches/public?limit=${limit}`
        : "/api/v1/arena/matches/public"
    return (await requestJSON<PublicMatchItem[] | null>(path, { method: "GET" })) ?? []
  }

  async prepareMatch(req: CreateMatchRequest): Promise<MatchPackage> {
    return requestJSON<MatchPackage>("/api/v1/arena/matches/prepare", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async findMatchRoom(roomCode: string): Promise<PublicMatchItem | null> {
    const cleanCode = roomCode.trim().replace(/^#/, "").toUpperCase()
    if (!cleanCode) {
      return null
    }
    try {
      return (
        (await requestJSON<PublicMatchItem | null>(
          `/api/v1/arena/matches/code/${encodeURIComponent(cleanCode)}`,
          { method: "GET" },
        )) ?? null
      )
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async joinMatch(roomCode: string): Promise<MatchPackage> {
    const cleanCode = roomCode.trim()
    if (!cleanCode) {
      throw new Error("Room code is required.")
    }
    return MatchPackage.createFrom({ room_code: cleanCode })
  }

  async listMatchHistory(limit = 20): Promise<MatchSummary[]> {
    const path =
      limit > 0
        ? `/api/v1/arena/matches/history?limit=${limit}`
        : "/api/v1/arena/matches/history"
    return (await requestJSON<MatchSummary[] | null>(path, { method: "GET" })) ?? []
  }

  async getMatchReplay(matchId: string): Promise<MatchReplayDetail | null> {
    try {
      return (
        (await requestJSON<MatchReplayDetail | null>(
          `/api/v1/arena/matches/${encodeURIComponent(matchId)}`,
          { method: "GET" },
        )) ?? null
      )
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async connectRoom(roomCode: string): Promise<void> {
    const cleanCode = roomCode.trim()
    if (!cleanCode) {
      throw new Error("Room code is required.")
    }

    this.disconnectRoom()

    let token = getAccessToken()
    if (!token && (await getRefreshToken())) {
      await refreshSessionSingleFlight("")
      token = getAccessToken()
    }
    if (!token) {
      throw new Error("An active session is required to enter the Arena.")
    }

    const wsUrl = buildRealtimeWsUrl(
      `/ws/arena/${encodeURIComponent(cleanCode)}?token=${encodeURIComponent(token)}`,
    )

    this.deliberateClose = false
    this.connectionState = "connecting"

    await new Promise<void>((resolve, reject) => {
      let settled = false
      const socket = new WebSocket(wsUrl)
      this.ws = socket

      socket.onopen = () => {
        if (this.ws !== socket) {
          socket.close(1000, "Superseded connection")
          return
        }
        this.connectionState = "connected"
        if (!settled) {
          settled = true
          resolve()
        }
      }

      socket.onmessage = (ev) => {
        if (this.ws !== socket) return
        try {
          const parsed = JSON.parse(String(ev.data)) as unknown
          const normalized = normalizeRoomEvent(parsed)
          if (!normalized) return
          for (const listener of this.roomEventListeners) {
            try {
              listener(normalized)
            } catch {
              // Isolate listener errors so all subscribers receive room events.
            }
          }
        } catch {
          // Ignore malformed JSON frames.
        }
      }

      socket.onerror = () => {
        if (!settled) {
          settled = true
          this.connectionState = "disconnected"
          if (this.ws === socket) {
            this.ws = null
          }
          reject(new Error("Failed to connect to the arena room."))
        }
      }

      socket.onclose = (ev) => {
        if (this.ws === socket) {
          this.ws = null
        }
        this.connectionState = "disconnected"

        if (!settled) {
          settled = true
          reject(new Error(ev.reason || "Failed to connect to the arena room."))
          return
        }

        if (this.deliberateClose) {
          return
        }

        const reason = ev.reason?.trim() || "Connection to the arena room closed."
        for (const listener of this.roomClosedListeners) {
          try {
            listener(reason)
          } catch {
            // Isolate listener errors.
          }
        }
      }
    })
  }

  async startMatch(): Promise<void> {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      throw new Error("No active connection to the arena room.")
    }
    this.ws.send(JSON.stringify({ type: "START_MATCH" }))
  }

  async submitAnswer(roundNumber: number, selectedOption: string): Promise<void> {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      throw new Error("No active connection to the arena room.")
    }
    this.ws.send(
      JSON.stringify({
        type: "SUBMIT_ANSWER",
        payload: {
          round_number: roundNumber,
          selected_option: selectedOption,
        },
      }),
    )
  }

  disconnectRoom(): void {
    this.deliberateClose = true
    this.connectionState = "disconnected"
    if (this.ws) {
      const socket = this.ws
      this.ws = null
      try {
        socket.close(1000, "Client left room")
      } catch {
        // Ignore close errors on already-closed sockets.
      }
    }
  }

  async leaveRoom(): Promise<void> {
    this.disconnectRoom()
  }

  onRoomEvent(callback: (event: ArenaRoomEvent) => void): () => void {
    this.roomEventListeners.add(callback)
    return () => {
      this.roomEventListeners.delete(callback)
    }
  }

  onRoomClosed(callback: (reason: string) => void): () => void {
    this.roomClosedListeners.add(callback)
    return () => {
      this.roomClosedListeners.delete(callback)
    }
  }
}
