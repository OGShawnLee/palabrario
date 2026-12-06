// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { describe, expect, it } from "bun:test"
import { AccountRole } from "@bindings/palabrario/pkg/models/index.js"
import {
  deriveEditorialCapabilities,
  type EditorialCapabilities,
  type EditorialProposalState,
} from "../editorialPolicy.machine"

const STATES: EditorialProposalState[] = ["DRAFT", "PROPOSED", "APPROVED", "HIDDEN"]
const ROLES: AccountRole[] = [
  AccountRole.RoleLearner,
  AccountRole.RoleEditor,
  AccountRole.RoleAdmin,
]
const OWNERSHIPS = [true, false] as const

describe("editorialPolicy.machine", () => {
  it("exhaustively satisfies all 24 (state x role x ownership) capability combinations", () => {
    let cases = 0

    for (const state of STATES) {
      for (const viewerRole of ROLES) {
        for (const isOwner of OWNERSHIPS) {
          cases++
          const authorId = 100
          const viewerId = isOwner ? 100 : 200
          const isEditor = viewerRole === AccountRole.RoleEditor
          const isAdmin = viewerRole === AccountRole.RoleAdmin

          const caps = deriveEditorialCapabilities({
            state,
            authorId,
            viewerId,
            viewerRole,
          })

          const expected: EditorialCapabilities = {
            canView: !(state === "DRAFT" && !isOwner),
            canEditInReviewModal:
              (state === "DRAFT" && isOwner) || (state === "PROPOSED" && isAdmin),
            canEditOnWordPage: isAdmin && state === "APPROVED",
            canSubmitForReview: state === "DRAFT" && isOwner,
            canPublishDirectly: state === "DRAFT" && isOwner && isAdmin,
            canWithdrawToDraft: state === "PROPOSED" && (isOwner || isAdmin),
            canVote: state === "PROPOSED" && !isOwner && (isEditor || isAdmin),
            canAdminOverride: isAdmin && (state !== "DRAFT" || isOwner),
            showQuorumBar: state === "PROPOSED",
            showPublishedLink: state === "APPROVED",
            showSelfVoteNotice: state === "PROPOSED" && isOwner,
          }

          expect(caps).toEqual(expected)
        }
      }
    }

    expect(cases).toBe(24)
  })

  it("denies private DRAFT visibility and editing to non-owners including admins", () => {
    const adminOther = deriveEditorialCapabilities({
      state: "DRAFT",
      authorId: 1,
      viewerId: 2,
      viewerRole: AccountRole.RoleAdmin,
    })
    expect(adminOther.canView).toBe(false)
    expect(adminOther.canEditInReviewModal).toBe(false)
    expect(adminOther.canSubmitForReview).toBe(false)
    expect(adminOther.canPublishDirectly).toBe(false)
    expect(adminOther.canAdminOverride).toBe(false)
  })

  it("denies review modal editing on APPROVED senses while allowing word page editing for admins", () => {
    const adminApproved = deriveEditorialCapabilities({
      state: "APPROVED",
      authorId: 1,
      viewerId: 2,
      viewerRole: AccountRole.RoleAdmin,
    })
    expect(adminApproved.canEditInReviewModal).toBe(false)
    expect(adminApproved.canEditOnWordPage).toBe(true)
    expect(adminApproved.showPublishedLink).toBe(true)
    expect(adminApproved.canAdminOverride).toBe(true)
  })

  it("handles anonymous / null viewer safely", () => {
    const anon = deriveEditorialCapabilities({
      state: "PROPOSED",
      authorId: 1,
      viewerId: null,
      viewerRole: null,
    })
    expect(anon.canView).toBe(true)
    expect(anon.canVote).toBe(false)
    expect(anon.showSelfVoteNotice).toBe(false)
    expect(anon.showQuorumBar).toBe(true)
  })
})
