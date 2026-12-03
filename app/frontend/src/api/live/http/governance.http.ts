import type { IGovernanceAPI } from "@/api/contract/governance.contract"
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
import {
  getAccessToken,
  getRefreshToken,
  refreshSessionSingleFlight,
  requestJSON,
  updateSessionTokens,
} from "./http.client"

type RedeemTicketResponse =
  | UserProfile
  | {
      user: UserProfile
      token?: string
      access_token?: string
      refresh_token?: string
    }

function isAuthEnvelope(
  payload: RedeemTicketResponse,
): payload is {
  user: UserProfile
  token?: string
  access_token?: string
  refresh_token?: string
} {
  return (
    typeof payload === "object" &&
    payload !== null &&
    "user" in payload &&
    payload.user !== undefined
  )
}

export class HTTPGovernanceAdapter implements IGovernanceAPI {
  async redeemInvitationTicket(req: RedeemTicketRequest): Promise<UserProfile> {
    const payload = await requestJSON<RedeemTicketResponse>(
      "/api/v1/governance/tickets/redeem",
      {
        method: "POST",
        body: JSON.stringify(req),
      },
    )

    if (isAuthEnvelope(payload)) {
      const nextAccess = payload.token ?? payload.access_token ?? getAccessToken()
      const nextRefresh = payload.refresh_token ?? (await getRefreshToken())
      await updateSessionTokens(nextAccess, nextRefresh)
      return payload.user
    }

    // Rotate access token after ticket redemption so JWT claims reflect the new role immediately.
    if (await getRefreshToken()) {
      try {
        await refreshSessionSingleFlight()
      } catch {
        // Best-effort rotation; redemption already succeeded.
      }
    }

    return payload
  }

  async createEditorRequest(req: CreateEditorRequestDTO): Promise<EditorRequest> {
    return requestJSON<EditorRequest>("/api/v1/governance/editor-requests", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async listMyEditorRequests(): Promise<EditorRequest[]> {
    return (
      (await requestJSON<EditorRequest[] | null>("/api/v1/governance/editor-requests/me", {
        method: "GET",
      })) ?? []
    )
  }

  async listEditorRequests(status = ""): Promise<EditorRequest[]> {
    const path = status
      ? `/api/v1/governance/editor-requests?status=${encodeURIComponent(status)}`
      : "/api/v1/governance/editor-requests"
    return (await requestJSON<EditorRequest[] | null>(path, { method: "GET" })) ?? []
  }

  async resolveEditorRequest(id: string, req: ResolveEditorRequestDTO): Promise<EditorRequest> {
    return requestJSON<EditorRequest>(
      `/api/v1/governance/editor-requests/${encodeURIComponent(id)}/resolve`,
      {
        method: "PUT",
        body: JSON.stringify(req),
      },
    )
  }

  async createInvitationTicket(req: CreateTicketRequest): Promise<InvitationTicket> {
    return requestJSON<InvitationTicket>("/api/v1/governance/tickets", {
      method: "POST",
      body: JSON.stringify(req),
    })
  }

  async listInvitationTickets(activeOnly = false): Promise<InvitationTicket[]> {
    const path = activeOnly
      ? "/api/v1/governance/tickets?active_only=true"
      : "/api/v1/governance/tickets"
    return (await requestJSON<InvitationTicket[] | null>(path, { method: "GET" })) ?? []
  }

  async revokeInvitationTicket(id: string): Promise<void> {
    await requestJSON<void>(`/api/v1/governance/tickets/${encodeURIComponent(id)}`, {
      method: "DELETE",
    })
  }

  async listUsers(q = "", role = "", limit = 20, offset = 0): Promise<UserProfile[]> {
    const params = new URLSearchParams()
    if (q) {
      params.set("q", q)
    }
    if (role) {
      params.set("role", role)
    }
    if (limit > 0) {
      params.set("limit", String(limit))
    }
    if (offset > 0) {
      params.set("offset", String(offset))
    }
    const qs = params.toString()
    const path = qs ? `/api/v1/governance/users?${qs}` : "/api/v1/governance/users"
    return (await requestJSON<UserProfile[] | null>(path, { method: "GET" })) ?? []
  }

  async updateUserRoleOrStatus(
    id: string,
    req: UpdateUserRoleOrStatusRequest,
  ): Promise<UserProfile> {
    return requestJSON<UserProfile>(
      `/api/v1/governance/users/${encodeURIComponent(id)}/access`,
      {
        method: "PUT",
        body: JSON.stringify(req),
      },
    )
  }
}
