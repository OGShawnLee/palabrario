import type {
  CardReviewResult,
  MasteryDashboard,
  MasteryStage,
  RoundAnswerResult,
  RoundSummaryPayload,
  StartStudyRoundRequest,
  StudyCardItem,
  StudyRoundPayload,
  StudySessionPayload,
  SubmitReviewRequest,
  SubmitRoundAnswerRequest,
  XPTransactionItem,
} from "@bindings/palabrario/pkg/models/index.js"

export interface IMasteryAPI {
  getStudySession(deckId?: number, limit?: number): Promise<StudySessionPayload>
  submitReview(req: SubmitReviewRequest): Promise<CardReviewResult>
  getMasteryDashboard(): Promise<MasteryDashboard>
  listMasteryItems(stage?: MasteryStage): Promise<StudyCardItem[]>
  listXPLedger(limit?: number): Promise<XPTransactionItem[]>
  startStudyRound(req: StartStudyRoundRequest): Promise<StudyRoundPayload>
  submitRoundAnswer(roundId: string, req: SubmitRoundAnswerRequest): Promise<RoundAnswerResult>
  completeStudyRound(roundId: string): Promise<RoundSummaryPayload>
}
