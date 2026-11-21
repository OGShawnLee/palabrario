import type { IGovernanceAPI } from "@/api/contract/governance.contract"
import * as Wails from "@bindings/palabrario/app/app.js"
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

export class WailsGovernanceAdapter implements IGovernanceAPI {
  async redeemInvitationTicket(req: RedeemTicketRequest): Promise<UserProfile> {
    const profile = await Wails.RedeemInvitationTicket(req)
    if (!profile) {
      throw new Error("Could not redeem invitation ticket.")
    }
    return profile
  }

  async createEditorRequest(req: CreateEditorRequestDTO): Promise<EditorRequest> {
    const created = await Wails.CreateEditorRequest(req)
    if (!created) {
      throw new Error("Could not submit editor promotion request.")
    }
    return created
  }

  async listMyEditorRequests(): Promise<EditorRequest[]> {
    return (await Wails.ListMyEditorRequests()) ?? []
  }

  async listEditorRequests(status = ""): Promise<EditorRequest[]> {
    return (await Wails.ListEditorRequests(status)) ?? []
  }

  async resolveEditorRequest(id: string, req: ResolveEditorRequestDTO): Promise<EditorRequest> {
    const resolved = await Wails.ResolveEditorRequest(id, req)
    if (!resolved) {
      throw new Error("Could not resolve editor promotion request.")
    }
    return resolved
  }

  async createInvitationTicket(req: CreateTicketRequest): Promise<InvitationTicket> {
    const ticket = await Wails.CreateInvitationTicket(req)
    if (!ticket) {
      throw new Error("Could not create invitation ticket.")
    }
    return ticket
  }

  async listInvitationTickets(activeOnly = false): Promise<InvitationTicket[]> {
    return (await Wails.ListInvitationTickets(activeOnly)) ?? []
  }

  async revokeInvitationTicket(id: string): Promise<void> {
    await Wails.RevokeInvitationTicket(id)
  }

  async listUsers(q = "", role = "", limit = 20, offset = 0): Promise<UserProfile[]> {
    return (await Wails.ListUsers(q, role, limit, offset)) ?? []
  }

  async updateUserRoleOrStatus(
    id: string,
    req: UpdateUserRoleOrStatusRequest,
  ): Promise<UserProfile> {
    const user = await Wails.UpdateUserRoleOrStatus(id, req)
    if (!user) {
      throw new Error("Could not update user role or status.")
    }
    return user
  }
}
