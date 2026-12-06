import type { ICurationAPI } from "@/api/contract/curation.contract"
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
import { HTTPAPIError, requestJSON } from "./http.client"

export class HTTPCurationAdapter implements ICurationAPI {
  async listPendingQueue(region = ""): Promise<SenseQuorumItem[]> {
    const path = region
      ? `/api/v1/curation/queue?region=${encodeURIComponent(region)}`
      : "/api/v1/curation/queue"
    return (await requestJSON<SenseQuorumItem[] | null>(path, { method: "GET" })) ?? []
  }

  async listMyProposals(state = ""): Promise<SenseQuorumItem[]> {
    const path = state
      ? `/api/v1/curation/my-proposals?state=${encodeURIComponent(state)}`
      : "/api/v1/curation/my-proposals"
    return (await requestJSON<SenseQuorumItem[] | null>(path, { method: "GET" })) ?? []
  }

  async getProposalDetail(senseId: number): Promise<SenseQuorumDetail | null> {
    try {
      return (
        (await requestJSON<SenseQuorumDetail | null>(
          `/api/v1/curation/senses/${senseId}`,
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

  async submitProposal(senseId: number): Promise<SenseQuorumDetail> {
    return requestJSON<SenseQuorumDetail>(`/api/v1/curation/senses/${senseId}/submit`, {
      method: "POST",
    })
  }

  async withdrawProposal(senseId: number): Promise<SenseQuorumDetail> {
    return requestJSON<SenseQuorumDetail>(`/api/v1/curation/senses/${senseId}/withdraw`, {
      method: "POST",
    })
  }

  async submitVote(senseId: number, req: SubmitVoteRequest): Promise<SenseQuorumDetail> {
    return requestJSON<SenseQuorumDetail>(`/api/v1/curation/senses/${senseId}/vote`, {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async adminOverrideState(senseId: number, req: AdminOverrideStateRequest): Promise<SenseDetail> {
    return requestJSON<SenseDetail>(`/api/v1/curation/senses/${senseId}/state`, {
      method: "PUT",
      body: JSON.stringify(req),
    })
  }

  async createReport(req: CreateReportRequest): Promise<ContentReport> {
    return requestJSON<ContentReport>("/api/v1/reports", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async listReports(status = ""): Promise<ContentReport[]> {
    const path = status
      ? `/api/v1/reports?status=${encodeURIComponent(status)}`
      : "/api/v1/reports"
    return (await requestJSON<ContentReport[] | null>(path, { method: "GET" })) ?? []
  }

  async resolveReport(reportId: string, req: ResolveReportRequest): Promise<ContentReport> {
    return requestJSON<ContentReport>(
      `/api/v1/reports/${encodeURIComponent(reportId)}/resolve`,
      {
        method: "PUT",
        body: JSON.stringify(req),
      },
    )
  }
}
