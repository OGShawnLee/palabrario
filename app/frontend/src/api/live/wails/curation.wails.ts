import type { ICurationAPI } from "@/api/contract/curation.contract"
import * as Wails from "@bindings/palabrario/app/app.js"
import type {
  AdminOverrideStateRequest,
  ContentReport,
  CreateReportRequest,
  ResolveReportRequest,
  SenseDetail,
  SenseQuorumDetail,
  SenseQuorumItem,
  SubmitVoteRequest,
} from "@bindings/palabrario/pkg/models/index.js"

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

export class WailsCurationAdapter implements ICurationAPI {
  async listPendingQueue(region = ""): Promise<SenseQuorumItem[]> {
    return (await Wails.ListPendingQueue(region)) ?? []
  }

  async listMyProposals(state = ""): Promise<SenseQuorumItem[]> {
    return (await Wails.ListMyProposals(state)) ?? []
  }

  async getProposalDetail(senseId: number): Promise<SenseQuorumDetail | null> {
    try {
      return (await Wails.GetProposalDetail(senseId)) ?? null
    } catch (err) {
      if (isNotFoundError(err)) {
        return null
      }
      throw err
    }
  }

  async submitProposal(senseId: number): Promise<SenseQuorumDetail> {
    const detail = await Wails.SubmitProposal(senseId)
    if (!detail) {
      throw new Error("Could not submit draft for review.")
    }
    return detail
  }

  async withdrawProposal(senseId: number): Promise<SenseQuorumDetail> {
    const detail = await Wails.WithdrawProposal(senseId)
    if (!detail) {
      throw new Error("Could not withdraw proposal to draft.")
    }
    return detail
  }

  async submitVote(senseId: number, req: SubmitVoteRequest): Promise<SenseQuorumDetail> {
    const detail = await Wails.SubmitVote(senseId, req)
    if (!detail) {
      throw new Error("Could not submit curation vote.")
    }
    return detail
  }

  async adminOverrideState(senseId: number, req: AdminOverrideStateRequest): Promise<SenseDetail> {
    const sense = await Wails.AdminOverrideState(senseId, req)
    if (!sense) {
      throw new Error("Could not override sense state.")
    }
    return sense
  }

  async createReport(req: CreateReportRequest): Promise<ContentReport> {
    const report = await Wails.CreateReport(req)
    if (!report) {
      throw new Error("Could not submit content report.")
    }
    return report
  }

  async listReports(status = ""): Promise<ContentReport[]> {
    return (await Wails.ListReports(status)) ?? []
  }

  async resolveReport(reportId: string, req: ResolveReportRequest): Promise<ContentReport> {
    const report = await Wails.ResolveReport(reportId, req)
    if (!report) {
      throw new Error("Could not resolve content report.")
    }
    return report
  }
}
