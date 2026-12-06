// @ts-expect-error bun:test is provided by the Bun test runner at runtime
import { beforeEach, describe, expect, it } from "bun:test"
import { AccountRole, RequestStatus } from "@bindings/palabrario/pkg/models/index.js"
import { MOCK_ADMIN_EMAIL, mockAdminProfile } from "../fixtures/governance.fixture"
import {
  MOCK_DEMO_PASSWORD,
  MOCK_LEARNER_EMAIL,
  mockLearnerProfile,
} from "../fixtures/user.fixture"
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

describe("MockAuth, Studio, Arena & Governance (CU01-CU04, CU10-CU14)", () => {
  let api: MockAdapter

  beforeEach(() => {
    installFreshStorage()
    api = new MockAdapter()
  })

  it("Auth (CU01): signIn rejects invalid credentials and succeeds with valid credentials", async () => {
    await expect(
      api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: "wrong-password" }),
    ).rejects.toThrow()

    const signedIn = await api.auth.signIn({
      email: MOCK_LEARNER_EMAIL,
      password: MOCK_DEMO_PASSWORD,
    })
    expect(signedIn.email).toBe(MOCK_LEARNER_EMAIL)
    expect((await api.auth.getMe())?.id_user).toBe(mockLearnerProfile.id_user)
  })

  it("Auth (CU01): updateProfile, changePassword, signOut, signUp, and getPublicProfileByUsername", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    const updated = await api.auth.updateProfile({
      name: "Camila Rojas Updated",
      anchor_dialect: "MX",
    })
    expect(updated.name).toBe("Camila Rojas Updated")
    expect(updated.anchor_dialect).toBe("MX")

    await api.auth.changePassword({
      current_password: MOCK_DEMO_PASSWORD,
      new_password: "newpassword123",
    })
    await api.auth.signOut()
    expect(await api.auth.getMe()).toBeNull()

    const reSigned = await api.auth.signIn({
      email: MOCK_LEARNER_EMAIL,
      password: "newpassword123",
    })
    expect(reSigned.id_user).toBe(mockLearnerProfile.id_user)

    const createdUser = await api.auth.signUp({
      email: "nuevo@palabrario.org",
      name: "Nuevo Usuario",
      user_name: "nuevo_usuario",
      password: "password123",
      anchor_dialect: "CO",
    })
    expect(createdUser.role).toBe(AccountRole.RoleLearner)

    const publicProfile = await api.auth.getPublicProfileByUsername("nuevo_usuario")
    expect(publicProfile?.user_name).toBe("nuevo_usuario")
  })

  it("Studio (CU10): createDeck, updateDeck, addDeckItem, removeDeckItem, and deleteDeck", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    const word = await api.dictionary.getWordById(101)
    const senseId = word!.senses[0].id_sense

    const deck = await api.studio.createDeck({
      title: "Modismos de Prueba",
      description: "Baraja temporal",
      is_public: true,
      is_official: false,
    })
    expect(deck.title).toBe("Modismos de Prueba")

    const updatedDeck = await api.studio.updateDeck(deck.id_deck, {
      title: "Modismos Editados",
      description: "Descripción editada",
      is_public: true,
      is_official: false,
    })
    expect(updatedDeck.title).toBe("Modismos Editados")

    const addedItem = await api.studio.addDeckItem(deck.id_deck, {
      id_sense: senseId,
    })
    expect(addedItem.id_sense).toBe(senseId)

    await api.studio.removeDeckItem(deck.id_deck, senseId)
    const afterRemove = await api.studio.getDeck(deck.id_deck)
    expect(afterRemove?.items?.some((i) => i.id_sense === senseId)).toBe(false)

    await api.studio.deleteDeck(deck.id_deck)
    expect(await api.studio.getDeck(deck.id_deck)).toBeNull()
  })

  it("Studio (CU11): createCollection, updateCollection (add/remove decks), and deleteCollection", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })
    const deck = await api.studio.createDeck({
      title: "Baraja de Ruta",
      description: null,
      is_public: true,
      is_official: false,
    })

    const col = await api.studio.createCollection({
      title: "Ruta de Prueba",
      description: "Colección temporal",
      is_public: true,
      is_featured: false,
      is_official: false,
      deck_ids: [deck.id_deck],
    })
    expect(col.decks?.some((d) => d.id_deck === deck.id_deck)).toBe(true)

    const updatedCol = await api.studio.updateCollection(col.id_collection, {
      title: "Ruta Editada",
      description: "Sin barajas",
      is_public: true,
      is_featured: false,
      is_official: false,
      deck_ids: [],
    })
    expect(updatedCol.title).toBe("Ruta Editada")
    expect(updatedCol.decks).toHaveLength(0)

    await api.studio.deleteCollection(col.id_collection)
    expect(await api.studio.getCollection(col.id_collection)).toBeNull()
  })

  it("Studio (CU10): save/unsave public deck updates listStudioDecks", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    const publicDecks = await api.studio.listDecks()
    const otherDeck = publicDecks.find((d) => d.id_user !== mockLearnerProfile.id_user)!
    expect(otherDeck).toBeDefined()

    await api.studio.saveDeck(otherDeck.id_deck)
    expect((await api.studio.listStudioDecks()).some((d) => d.id_deck === otherDeck.id_deck)).toBe(
      true,
    )
    await api.studio.unsaveDeck(otherDeck.id_deck)
    expect((await api.studio.listStudioDecks()).some((d) => d.id_deck === otherDeck.id_deck)).toBe(
      false,
    )
  })

  it("Studio (CU11): save/unsave public collection updates listStudioCollections", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    const publicCols = await api.studio.listCollections()
    const otherCol = publicCols.find((c) => c.id_user !== mockLearnerProfile.id_user)!
    expect(otherCol).toBeDefined()

    await api.studio.saveCollection(otherCol.id_collection)
    expect(
      (await api.studio.listStudioCollections()).some(
        (c) => c.id_collection === otherCol.id_collection,
      ),
    ).toBe(true)
    await api.studio.unsaveCollection(otherCol.id_collection)
    expect(
      (await api.studio.listStudioCollections()).some(
        (c) => c.id_collection === otherCol.id_collection,
      ),
    ).toBe(false)
  })

  it("Arena (CU12-CU13): listPublicWaitingMatches, prepareMatch, and findMatchRoom", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    const waiting = await api.arena.listPublicWaitingMatches()
    expect(waiting.length).toBeGreaterThan(0)

    const decks = await api.studio.listDecks()
    const arenaDeck = decks.find((d) => d.item_count >= 8) ?? decks[0]
    const prepared = await api.arena.prepareMatch({
      id_deck: arenaDeck.id_deck,
      total_rounds: 8,
      round_time_sec: 15,
      is_public: true,
    })
    expect(prepared.room_code).toHaveLength(6)

    const foundRoom = await api.arena.findMatchRoom(prepared.room_code)
    expect(foundRoom?.room_code).toBe(prepared.room_code)
  })

  it("Arena (CU14): listMatchHistory and getMatchReplay return historical match details", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })

    const history = await api.arena.listMatchHistory()
    expect(history.length).toBeGreaterThan(0)

    const replay = await api.arena.getMatchReplay(history[0].id_match)
    expect(replay).not.toBeNull()
    expect(replay?.id_match).toBe(history[0].id_match)
  })

  it("Governance (CU02): submit editor request -> REJECTED allows re-application -> APPROVED promotes to EDITOR", async () => {
    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })
    const req1 = await api.governance.createEditorRequest({
      institution_name: "Universidad de Chile",
      justification: "Investigación léxica del español andino y chileno.",
    })
    expect(req1.status).toBe(RequestStatus.RequestPending)
    expect(
      (await api.governance.listMyEditorRequests()).some((r) => r.id_request === req1.id_request),
    ).toBe(true)

    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
    expect(
      (await api.governance.listEditorRequests(RequestStatus.RequestPending)).some(
        (r) => r.id_request === req1.id_request,
      ),
    ).toBe(true)

    const rejected = await api.governance.resolveEditorRequest(req1.id_request, {
      status: RequestStatus.RequestRejected,
      review_notes: "Need more details",
    })
    expect(rejected.status).toBe(RequestStatus.RequestRejected)

    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })
    const req2 = await api.governance.createEditorRequest({
      institution_name: "Universidad de Chile — Depto. Lingüística",
      justification: "Publicaciones académicas en lexicografía hispanoamericana.",
    })

    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
    const approved = await api.governance.resolveEditorRequest(req2.id_request, {
      status: RequestStatus.RequestApproved,
      review_notes: "Welcome",
    })
    expect(approved.status).toBe(RequestStatus.RequestApproved)

    await api.auth.signIn({ email: MOCK_LEARNER_EMAIL, password: MOCK_DEMO_PASSWORD })
    expect((await api.auth.getMe())?.role).toBe(AccountRole.RoleEditor)
  })

  it("Governance (CU03): listUsers and updateUserRoleOrStatus enforce LAST_ADMIN_PROTECTED guard", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })

    const users = await api.governance.listUsers()
    expect(users.some((u) => u.id_user === mockAdminProfile.id_user)).toBe(true)

    await expect(
      api.governance.updateUserRoleOrStatus(mockAdminProfile.id_user, {
        role: AccountRole.RoleLearner,
      }),
    ).rejects.toThrow(/LAST_ADMIN_PROTECTED/i)

    const updatedLearner = await api.governance.updateUserRoleOrStatus(mockLearnerProfile.id_user, {
      role: AccountRole.RoleEditor,
    })
    expect(updatedLearner.role).toBe(AccountRole.RoleEditor)
  })

  it("Governance (CU04): createInvitationTicket, listInvitationTickets, redeemInvitationTicket, and revokeInvitationTicket", async () => {
    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })

    const ticket = await api.governance.createInvitationTicket({
      code: "PAL-TEST-2026-0001",
      granted_role: AccountRole.RoleEditor,
      max_uses: 2,
    })
    expect(ticket.code).toBe("PAL-TEST-2026-0001")

    const active = await api.governance.listInvitationTickets(true)
    expect(active.some((t) => t.id_ticket === ticket.id_ticket)).toBe(true)

    await api.auth.signUp({
      email: "invitee@palabrario.org",
      name: "Invitee",
      user_name: "invitee_user",
      password: MOCK_DEMO_PASSWORD,
      anchor_dialect: "MX",
    })
    const promoted = await api.governance.redeemInvitationTicket({
      code: "PAL-TEST-2026-0001",
    })
    expect(promoted.role).toBe(AccountRole.RoleEditor)

    await api.auth.signIn({ email: MOCK_ADMIN_EMAIL, password: MOCK_DEMO_PASSWORD })
    await api.governance.revokeInvitationTicket(ticket.id_ticket)
    const afterRevoke = await api.governance.listInvitationTickets(true)
    expect(afterRevoke.some((t) => t.id_ticket === ticket.id_ticket)).toBe(false)
  })
})
