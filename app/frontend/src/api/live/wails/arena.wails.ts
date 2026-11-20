import type { IArenaAPI } from "@/api/contract/arena.contract"
import * as Wails from "@bindings/palabrario/app/app.js"
import type {
  CreateMatchRequest,
  MatchPackage,
  MatchReplayDetail,
  MatchSummary,
  PublicMatchItem,
} from "@bindings/palabrario/pkg/models/index.js"

function isNotFoundError(err: unknown): boolean {
  const msg = err instanceof Error ? err.message : String(err ?? "")
  const lower = msg.toLowerCase()
  return (
    lower.includes("not found") ||
    lower.includes("no encontrada") ||
    lower.includes("no encontrado") ||
    lower.includes("not_found") ||
    lower.includes("404")
  )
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
}
