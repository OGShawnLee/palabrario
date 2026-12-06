// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { beforeEach, describe, expect, it } from "bun:test"
import { AccountRole, ReviewDecision, WordGender } from "@bindings/palabrario/pkg/models/index.js"
import { MOCK_ADMIN_EMAIL } from "../fixtures/governance.fixture"
import { MOCK_DEMO_PASSWORD, MOCK_EDITOR_EMAIL, MOCK_LEARNER_EMAIL } from "../fixtures/user.fixture"
import { MockAdapter } from "../mock.adapter"

function installFreshStorage() {
  const store = new Map<string, string>()
  globalThis.localStorage = {
    get length() {
      return store.size
    },
    clear() {
      store.clear()
    },
    getItem(key: string) {
      return store.get(key) ?? null
    },
    key(index: number) {
      return Array.from(store.keys())[index] ?? null
    },
    removeItem(key: string) {
      store.delete(key)
    },
    setItem(key: string, value: string) {
      store.set(key, String(value))
    },
  }
}

async function signIn(api: MockAdapter, email: string) {
  return api.auth.signIn({ email, password: MOCK_DEMO_PASSWORD })
}

async function createExtraEditor(api: MockAdapter, email: string, userName: string) {
  await signIn(api, MOCK_ADMIN_EMAIL)
  const created = await api.auth.signUp({
    email,
    name: userName,
    user_name: userName,
    password: MOCK_DEMO_PASSWORD,
    anchor_dialect: "MX",
  })
  await signIn(api, MOCK_ADMIN_EMAIL)
  await api.governance.updateUserRoleOrStatus(created.id_user, {
    role: AccountRole.RoleEditor,
  })
  return created
}

async function createSampleWord(api: MockAdapter, lemma: string, submitForReview: boolean) {
  return api.dictionary.createWord({
    lemma,
    part_of_speech: "sustantivo",
    gender: WordGender.GenderNeutral,
    initial_sense: {
      region_code: "CO",
      short_definition: `Definición corta de ${lemma}`,
      definition: `Definición completa y detallada para ${lemma}.`,
      cefr_level: "B2",
      usage_frequency: "COMMON",
      is_primary: true,
      is_taboo_or_vulgar: false,
      submit_for_review: submitForReview,
    },
  })
}

describe("MockCurationAPI (CU06-CU09)", () => {
  let api: MockAdapter

  beforeEach(() => {
    installFreshStorage()
    api = new MockAdapter()
  })

  it("shows DRAFT in author's listMyProposals('DRAFT') and getProposalDetail, but hides it from listPendingQueue", async () => {
    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "Tiquismiquis", false)
    const senseId = word.senses[0].id_sense

    const myDrafts = await api.curation.listMyProposals("DRAFT")
    expect(myDrafts.some((p) => p.id_sense === senseId)).toBe(true)

    const queue = await api.curation.listPendingQueue()
    expect(queue.some((p) => p.id_sense === senseId)).toBe(false)

    const detail = await api.curation.getProposalDetail(senseId)
    expect(detail?.proposal.state).toBe("DRAFT")
  })

  it("throws 403 Forbidden when another EDITOR or ADMIN calls getProposalDetail on someone else's DRAFT", async () => {
    await createExtraEditor(api, "peer_editor@palabrario.org", "peer_editor")
    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "BorradorPrivado", false)
    const senseId = word.senses[0].id_sense

    await signIn(api, "peer_editor@palabrario.org")
    await expect(api.curation.getProposalDetail(senseId)).rejects.toThrow(/Forbidden/i)

    await signIn(api, MOCK_ADMIN_EMAIL)
    await expect(api.curation.getProposalDetail(senseId)).rejects.toThrow(/Forbidden/i)
  })

  it("transitions DRAFT -> PROPOSED on submitProposal and rejects non-author submission", async () => {
    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "Bobo", false)
    const senseId = word.senses[0].id_sense

    await signIn(api, MOCK_ADMIN_EMAIL)
    await expect(api.curation.submitProposal(senseId)).rejects.toThrow(/Forbidden/i)

    await signIn(api, MOCK_EDITOR_EMAIL)
    const submitted = await api.curation.submitProposal(senseId)
    expect(submitted.proposal.state).toBe("PROPOSED")

    const queue = await api.curation.listPendingQueue()
    expect(queue.some((p) => p.id_sense === senseId)).toBe(true)
  })

  it("rejects submitVote on DRAFT senses (PROPOSED-only)", async () => {
    await createExtraEditor(api, "editor2@palabrario.org", "editor_two")
    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "Guayabo", false)
    const senseId = word.senses[0].id_sense

    await signIn(api, "editor2@palabrario.org")
    await expect(
      api.curation.submitVote(senseId, {
        decision: ReviewDecision.DecisionApprove,
        feedback_notes: null,
      }),
    ).rejects.toThrow(/PROPOSED/i)
  })

  it("rejects author self-voting (RN07) and requires feedback_notes on REQUEST_CHANGES", async () => {
    await createExtraEditor(api, "editor2@palabrario.org", "editor_two")
    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "Parce", true)
    const senseId = word.senses[0].id_sense

    await expect(
      api.curation.submitVote(senseId, {
        decision: ReviewDecision.DecisionApprove,
        feedback_notes: null,
      }),
    ).rejects.toThrow(/RN07/i)

    await signIn(api, "editor2@palabrario.org")
    await expect(
      api.curation.submitVote(senseId, {
        decision: ReviewDecision.DecisionRequestChanges,
        feedback_notes: "",
      }),
    ).rejects.toThrow(/Feedback notes/i)

    const after = await api.curation.submitVote(senseId, {
      decision: ReviewDecision.DecisionRequestChanges,
      feedback_notes: "Add regional nuance.",
    })
    expect(after.proposal.approvals_count).toBe(0)
    expect(after.votes[0]?.feedback_notes).toBe("Add regional nuance.")
  })

  it("promotes PROPOSED -> APPROVED automatically upon 3 distinct peer APPROVE votes (RN06)", async () => {
    await createExtraEditor(api, "editor2@palabrario.org", "editor_two")
    await createExtraEditor(api, "editor3@palabrario.org", "editor_three")

    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "Bacano", true)
    const senseId = word.senses[0].id_sense

    await signIn(api, "editor2@palabrario.org")
    const v1 = await api.curation.submitVote(senseId, {
      decision: ReviewDecision.DecisionApprove,
      feedback_notes: "LGTM",
    })
    expect(v1.proposal.approvals_count).toBe(1)
    expect(v1.proposal.state).toBe("PROPOSED")

    await signIn(api, "editor3@palabrario.org")
    const v2 = await api.curation.submitVote(senseId, {
      decision: ReviewDecision.DecisionApprove,
      feedback_notes: null,
    })
    expect(v2.proposal.approvals_count).toBe(2)
    expect(v2.proposal.state).toBe("PROPOSED")

    await signIn(api, MOCK_ADMIN_EMAIL)
    const v3 = await api.curation.submitVote(senseId, {
      decision: ReviewDecision.DecisionApprove,
      feedback_notes: null,
    })
    expect(v3.proposal.approvals_count).toBe(3)
    expect(v3.proposal.state).toBe("APPROVED")
  })

  it("withdrawProposal transitions PROPOSED -> DRAFT, clears APPROVE votes, preserves REQUEST_CHANGES notes, and allows re-submission", async () => {
    await createExtraEditor(api, "editor_w@palabrario.org", "editor_withdraw")
    await signIn(api, MOCK_EDITOR_EMAIL)
    const word = await createSampleWord(api, "Achantarse", true)
    const senseId = word.senses[0].id_sense

    await signIn(api, MOCK_ADMIN_EMAIL)
    await api.curation.submitVote(senseId, {
      decision: ReviewDecision.DecisionApprove,
      feedback_notes: null,
    })
    await signIn(api, "editor_w@palabrario.org")
    await api.curation.submitVote(senseId, {
      decision: ReviewDecision.DecisionRequestChanges,
      feedback_notes: "Clarify register",
    })

    await signIn(api, MOCK_EDITOR_EMAIL)
    const withdrawn = await api.curation.withdrawProposal(senseId)
    expect(withdrawn.proposal.state).toBe("DRAFT")
    expect(withdrawn.proposal.approvals_count).toBe(0)
    expect(withdrawn.votes).toHaveLength(1)
    expect(withdrawn.votes[0]?.decision).toBe(ReviewDecision.DecisionRequestChanges)
    expect(withdrawn.votes[0]?.feedback_notes).toBe("Clarify register")

    await api.dictionary.updateSense(senseId, {
      region_code: "CO",
      short_definition: "Acobardarse o intimidarse",
      definition: "Sentir miedo o vergüenza ante una situación.",
      cultural_note: "Registro coloquial.",
      image_url: null,
      cefr_level: "C1",
      usage_frequency: "COMMON",
      is_primary: true,
      is_taboo_or_vulgar: false,
    })
    const resubmitted = await api.curation.submitProposal(senseId)
    expect(resubmitted.proposal.state).toBe("PROPOSED")
  })

  it("adminOverrideState transitions PROPOSED/APPROVED/HIDDEN cleanly and guards non-owned DRAFTs", async () => {
    await signIn(api, MOCK_EDITOR_EMAIL)
    const draftWord = await createSampleWord(api, "Privado", false)
    const draftSenseId = draftWord.senses[0].id_sense

    await signIn(api, MOCK_ADMIN_EMAIL)
    await expect(
      api.curation.adminOverrideState(draftSenseId, { state: "APPROVED", reason: null }),
    ).rejects.toThrow(/Forbidden/i)

    const approved = await api.curation.adminOverrideState(901, {
      state: "APPROVED",
      reason: "Editorial fast-track",
    })
    expect(approved.state).toBe("APPROVED")

    const hidden = await api.curation.adminOverrideState(901, {
      state: "HIDDEN",
      reason: "Superseded",
    })
    expect(hidden.state).toBe("HIDDEN")
  })

  it("creates WORD/SENSE/EXAMPLE content reports and lists/resolves them with RESOLVED_AMENDED, RESOLVED_HIDDEN, and DISMISSED", async () => {
    await signIn(api, MOCK_LEARNER_EMAIL)
    const wordReport = await api.curation.createReport({
      target_type: "WORD",
      id_word: 101,
      reason: "INACCURATE",
      details: "Check etymology spelling for this entry.",
    })
    const senseReport = await api.curation.createReport({
      target_type: "SENSE",
      id_sense: 1001,
      reason: "SPAM",
      details: "Duplicate regional sense needs hiding.",
    })
    const exampleReport = await api.curation.createReport({
      target_type: "EXAMPLE",
      id_example: 1,
      reason: "OFFENSIVE",
      details: "Example sentence contains inappropriate phrasing.",
    })

    await signIn(api, MOCK_ADMIN_EMAIL)
    const pending = await api.curation.listReports("PENDING")
    expect(pending.some((r) => r.id_report === wordReport.id_report)).toBe(true)
    expect(pending.some((r) => r.id_report === senseReport.id_report)).toBe(true)
    expect(pending.some((r) => r.id_report === exampleReport.id_report)).toBe(true)

    expect(
      (
        await api.curation.resolveReport(wordReport.id_report, {
          status: "RESOLVED_AMENDED",
          resolution_notes: "Fixed etymology",
        })
      ).status,
    ).toBe("RESOLVED_AMENDED")

    expect(
      (
        await api.curation.resolveReport(senseReport.id_report, {
          status: "RESOLVED_HIDDEN",
          resolution_notes: "Hidden duplicate",
        })
      ).status,
    ).toBe("RESOLVED_HIDDEN")

    expect(
      (
        await api.curation.resolveReport(exampleReport.id_report, {
          status: "DISMISSED",
          resolution_notes: "False positive",
        })
      ).status,
    ).toBe("DISMISSED")

    const dismissed = await api.curation.listReports("DISMISSED")
    expect(dismissed.some((r) => r.id_report === exampleReport.id_report)).toBe(true)
  })
})
