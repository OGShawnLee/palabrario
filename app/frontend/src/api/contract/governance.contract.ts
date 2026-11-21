import type {
  CreateEditorRequestDTO,
  CreateTicketRequest,
  EditorRequest,
  InvitationTicket,
  RedeemTicketRequest,
  ResolveEditorRequestDTO,
  UpdateUserRoleOrStatusRequest,
  UserProfile,
} from "@bindings/palabrario/pkg/models/index.js"

export interface IGovernanceAPI {
  redeemInvitationTicket(req: RedeemTicketRequest): Promise<UserProfile>
  createEditorRequest(req: CreateEditorRequestDTO): Promise<EditorRequest>
  listMyEditorRequests(): Promise<EditorRequest[]>
  listEditorRequests(status?: string): Promise<EditorRequest[]>
  resolveEditorRequest(id: string, req: ResolveEditorRequestDTO): Promise<EditorRequest>
  createInvitationTicket(req: CreateTicketRequest): Promise<InvitationTicket>
  listInvitationTickets(activeOnly?: boolean): Promise<InvitationTicket[]>
  revokeInvitationTicket(id: string): Promise<void>
  listUsers(q?: string, role?: string, limit?: number, offset?: number): Promise<UserProfile[]>
  updateUserRoleOrStatus(id: string, req: UpdateUserRoleOrStatusRequest): Promise<UserProfile>
}
