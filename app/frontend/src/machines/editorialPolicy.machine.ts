import { AccountRole } from "@bindings/palabrario/pkg/models/index.js"

export type EditorialProposalState = "DRAFT" | "PROPOSED" | "APPROVED" | "HIDDEN"

export interface EditorialPolicyInput {
  state: EditorialProposalState | (string & {})
  authorId: string | number
  viewerId: string | number | null | undefined
  viewerRole: AccountRole | string | null | undefined
}

export interface EditorialCapabilities {
  canView: boolean
  canEditInReviewModal: boolean
  canEditOnWordPage: boolean
  canSubmitForReview: boolean
  canPublishDirectly: boolean
  canWithdrawToDraft: boolean
  canVote: boolean
  canAdminOverride: boolean
  showQuorumBar: boolean
  showPublishedLink: boolean
  showSelfVoteNotice: boolean
}

/**
 * Pure capability machine matching backend RN06/RN07/RN08 and strict DRAFT privacy.
 */
export function deriveEditorialCapabilities(
  input: EditorialPolicyInput,
): EditorialCapabilities {
  const { state, authorId, viewerId, viewerRole } = input
  const isOwner = viewerId !== null && viewerId !== undefined && viewerId === authorId
  const isEditor = viewerRole === AccountRole.RoleEditor
  const isAdmin = viewerRole === AccountRole.RoleAdmin

  const isDraft = state === "DRAFT"
  const isProposed = state === "PROPOSED"
  const isApproved = state === "APPROVED"

  return {
    canView: !(isDraft && !isOwner),
    canEditInReviewModal: (isDraft && isOwner) || (isProposed && isAdmin),
    canEditOnWordPage: isAdmin && isApproved,
    canSubmitForReview: isDraft && isOwner,
    canPublishDirectly: isDraft && isOwner && isAdmin,
    canWithdrawToDraft: isProposed && (isOwner || isAdmin),
    canVote: isProposed && !isOwner && (isEditor || isAdmin),
    canAdminOverride: isAdmin && (!isDraft || isOwner),
    showQuorumBar: isProposed,
    showPublishedLink: isApproved,
    showSelfVoteNotice: isProposed && isOwner,
  }
}
