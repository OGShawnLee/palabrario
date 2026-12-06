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

export interface ICurationAPI {
  listPendingQueue(region?: string): Promise<SenseQuorumItem[]>
  listMyProposals(state?: string): Promise<SenseQuorumItem[]>
  getProposalDetail(senseId: number): Promise<SenseQuorumDetail | null>
  submitProposal(senseId: number): Promise<SenseQuorumDetail>
  withdrawProposal(senseId: number): Promise<SenseQuorumDetail>
  submitVote(senseId: number, req: SubmitVoteRequest): Promise<SenseQuorumDetail>
  adminOverrideState(senseId: number, req: AdminOverrideStateRequest): Promise<SenseDetail>
  createReport(req: CreateReportRequest): Promise<ContentReport>
  listReports(status?: string): Promise<ContentReport[]>
  resolveReport(reportId: string, req: ResolveReportRequest): Promise<ContentReport>
}
