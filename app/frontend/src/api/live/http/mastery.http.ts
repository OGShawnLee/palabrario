import type { IMasteryAPI } from "@/api/contract/mastery.contract"
import type {
  CardReviewResult,
  MasteryDashboard,
  MasteryStage,
  StudyCardItem,
  StudySessionPayload,
  SubmitReviewRequest,
  XPTransactionItem,
} from "@bindings/palabrario/pkg/models/index.js"
import { requestJSON } from "./http.client"

export class HTTPMasteryAdapter implements IMasteryAPI {
  async getStudySession(deckId = 0, limit = 15): Promise<StudySessionPayload> {
    const params = new URLSearchParams()
    if (deckId > 0) {
      params.set("deck_id", String(deckId))
    }
    if (limit > 0) {
      params.set("limit", String(limit))
    }
    const qs = params.toString()
    const path = qs ? `/api/v1/studio/study-session?${qs}` : "/api/v1/studio/study-session"
    const payload = await requestJSON<StudySessionPayload>(path, { method: "GET" })
    return {
      ...payload,
      session_cards: payload.session_cards ?? [],
    }
  }

  async submitReview(req: SubmitReviewRequest): Promise<CardReviewResult> {
    return requestJSON<CardReviewResult>("/api/v1/studio/study-session/review", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async getMasteryDashboard(): Promise<MasteryDashboard> {
    return requestJSON<MasteryDashboard>("/api/v1/studio/mastery", {
      method: "GET",
    })
  }

  async listMasteryItems(stage?: MasteryStage): Promise<StudyCardItem[]> {
    const path = stage
      ? `/api/v1/studio/mastery/items?stage=${encodeURIComponent(stage)}`
      : "/api/v1/studio/mastery/items"
    return (await requestJSON<StudyCardItem[] | null>(path, { method: "GET" })) ?? []
  }

  async listXPLedger(limit = 50): Promise<XPTransactionItem[]> {
    const path =
      limit > 0
        ? `/api/v1/studio/xp-ledger?limit=${limit}`
        : "/api/v1/studio/xp-ledger"
    return (await requestJSON<XPTransactionItem[] | null>(path, { method: "GET" })) ?? []
  }
}
