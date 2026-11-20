import type {
  CreateMatchRequest,
  MatchPackage,
  MatchReplayDetail,
  MatchSummary,
  PublicMatchItem,
} from "@bindings/palabrario/pkg/models/index.js"

export interface IArenaAPI {
  listPublicWaitingMatches(limit?: number): Promise<PublicMatchItem[]>
  prepareMatch(req: CreateMatchRequest): Promise<MatchPackage>
  findMatchRoom(roomCode: string): Promise<PublicMatchItem | null>
  joinMatch(roomCode: string): Promise<MatchPackage>
  listMatchHistory(limit?: number): Promise<MatchSummary[]>
  getMatchReplay(matchId: string): Promise<MatchReplayDetail | null>
}
