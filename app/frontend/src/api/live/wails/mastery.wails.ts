import type { IMasteryAPI } from "@/api/contract/mastery.contract"
import * as Wails from "@bindings/palabrario/app/app.js"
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

export class WailsMasteryAdapter implements IMasteryAPI {
  async getStudySession(deckId = 0, limit = 15): Promise<StudySessionPayload> {
    const payload = await Wails.GetStudySession(deckId, limit)
    if (!payload) {
      throw new Error("Could not load study session.")
    }
    return payload
  }

  async submitReview(req: SubmitReviewRequest): Promise<CardReviewResult> {
    const result = await Wails.SubmitReview(req)
    if (!result) {
      throw new Error("Could not submit review.")
    }
    return result
  }

  async getMasteryDashboard(): Promise<MasteryDashboard> {
    const dashboard = await Wails.GetMasteryDashboard()
    if (!dashboard) {
      throw new Error("Could not load mastery dashboard.")
    }
    return dashboard
  }

  async listMasteryItems(stage?: MasteryStage): Promise<StudyCardItem[]> {
    return (await Wails.ListMasteryItems(stage ?? "")) ?? []
  }

  async listXPLedger(limit = 50): Promise<XPTransactionItem[]> {
    return (await Wails.ListXPLedger(limit)) ?? []
  }

  async startStudyRound(req: StartStudyRoundRequest): Promise<StudyRoundPayload> {
    const payload = await Wails.StartStudyRound(req)
    if (!payload) {
      throw new Error("Could not start study round.")
    }
    return {
      ...payload,
      questions: payload.questions ?? [],
    }
  }

  async submitRoundAnswer(
    roundId: string,
    req: SubmitRoundAnswerRequest,
  ): Promise<RoundAnswerResult> {
    const result = await Wails.SubmitRoundAnswer(roundId, req)
    if (!result) {
      throw new Error("Could not submit round answer.")
    }
    return {
      ...result,
      newly_unlocked_badges: result.newly_unlocked_badges ?? [],
    }
  }

  async completeStudyRound(roundId: string): Promise<RoundSummaryPayload> {
    const summary = await Wails.CompleteStudyRound(roundId)
    if (!summary) {
      throw new Error("Could not complete study round.")
    }
    return {
      ...summary,
      xp_breakdown: summary.xp_breakdown ?? [],
      word_deltas: summary.word_deltas ?? [],
      round_achievements: summary.round_achievements ?? [],
    }
  }
}
