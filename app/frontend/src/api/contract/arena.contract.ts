import type {
  ArenaQuestion,
  ArenaRoomState,
  CreateMatchRequest,
  MatchPackage,
  MatchReplayDetail,
  MatchSummary,
  PublicMatchItem,
  RoundResultPayload,
} from "@bindings/palabrario/pkg/models/index.js"

export type ArenaRoomEvent =
  | { type: "ROOM_STATE"; payload: ArenaRoomState }
  | { type: "COUNTDOWN"; payload: { seconds: number } }
  | { type: "QUESTION"; payload: ArenaQuestion }
  | { type: "ROUND_RESULT"; payload: RoundResultPayload }
  | { type: "PODIUM"; payload: MatchSummary }
  | { type: "ERROR"; payload: { error: string } }

export interface IArenaAPI {
  listPublicWaitingMatches(limit?: number): Promise<PublicMatchItem[]>
  prepareMatch(req: CreateMatchRequest): Promise<MatchPackage>
  findMatchRoom(roomCode: string): Promise<PublicMatchItem | null>
  joinMatch(roomCode: string): Promise<MatchPackage>
  listMatchHistory(limit?: number): Promise<MatchSummary[]>
  getMatchReplay(matchId: string): Promise<MatchReplayDetail | null>
  connectRoom(roomCode: string): Promise<void>
  startMatch(): Promise<void>
  submitAnswer(roundNumber: number, selectedOption: string): Promise<void>
  leaveRoom(): Promise<void>
  onRoomEvent(callback: (event: ArenaRoomEvent) => void): () => void
  onRoomClosed(callback: (reason: string) => void): () => void
}
