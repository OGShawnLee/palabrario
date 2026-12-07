import type {
  IArenaAPI,
  IAuthAPI,
  ICurationAPI,
  IDictionaryAPI,
  IGovernanceAPI,
  IMasteryAPI,
  IMediaAPI,
  IPalabrarioAPI,
  IStudioAPI,
  MediaCategory,
} from "@/api/contract"
import type { ArenaRoomEvent } from "@/api/contract/arena.contract"
import {
  AccountRole,
  AchievementMilestone,
  AchievementStatus,
  type AddDeckItemRequest,
  type AdminOverrideStateRequest,
  CardReviewResult,
  type ChangePasswordRequest,
  Collection,
  CollectionSearchResult,
  ContentReport,
  type CreateCollectionRequest,
  type CreateConceptRequest,
  type CreateDeckRequest,
  type CreateEditorRequestDTO,
  type CreateExampleInput,
  type CreateMatchRequest,
  type CreateReportRequest,
  type CreateSenseRequest,
  type CreateTicketRequest,
  type CreateWordProposalRequest,
  Deck,
  DeckItem,
  DeckSearchResult,
  EditorRequest,
  Example,
  ImageUploadResponse,
  InvitationTicket,
  MasteryDashboard,
  MasteryStage,
  MatchPackage,
  MatchReplayDetail,
  MatchSummary,
  PublicMatchItem,
  PublicUserProfile,
  type RedeemTicketRequest,
  type Region,
  RequestStatus,
  type ResolveEditorRequestDTO,
  type ResolveReportRequest,
  ReviewDecision,
  RoundAnswerResult,
  RoundSummaryPayload,
  RoundWordDelta,
  RoundXPBreakdownItem,
  SemanticConcept,
  SenseApprovalVote,
  SenseDetail,
  SenseQuorumDetail,
  SenseQuorumItem,
  type SignInRequest,
  type SignUpRequest,
  type StartStudyRoundRequest,
  StudioDeckSummary,
  StudyCardItem,
  StudyRoundPayload,
  StudyRoundQuestion,
  StudySessionPayload,
  type SubmitReviewRequest,
  type SubmitRoundAnswerRequest,
  type SubmitVoteRequest,
  type UpdateCollectionRequest,
  type UpdateDeckRequest,
  type UpdateProfileRequest,
  type UpdateSenseRequest,
  type UpdateUserRoleOrStatusRequest,
  type UpdateWordRequest,
  UserMastery,
  UserProfile,
  WordDetail,
  WordGender,
  WordSearchResult,
  XPTransactionItem,
} from "@bindings/palabrario/pkg/models/index.js"
import {
  mockCollectionDetails,
  mockDeckDetails,
  mockInitialSavedCollectionIdsByUser,
  mockInitialSavedDeckIdsByUser,
} from "./fixtures/decks.fixture"
import {
  buildStudyCardItem,
  mockMasteryByUser,
  mockXPLedgerByUser,
} from "./fixtures/mastery.fixture"
import {
  mockMatchReplayDetails,
  mockPublicWaitingMatches,
} from "./fixtures/arena.fixture"
import { buildMockMatchQuestions, MockArenaSocket } from "./mock.arena-socket"
import { mockRegions, mockWords } from "./fixtures/words.fixture"
import {
  MOCK_DEMO_PASSWORD,
  type MockAccountRecord,
  mockAccountRecords,
  mockAchievements,
  mockArenaStatsByUser,
  mockInitialAchievementProgressByUser,
  mockUnlockedCodesByUser,
} from "./fixtures/user.fixture"
import {
  mockAdminAccountRecord,
  mockContentReports,
  mockEditorRequests,
  mockInvitationTickets,
  mockSemanticConcepts,
  mockSenseQuorumDetails,
} from "./fixtures/governance.fixture"

const SESSION_KEY = "palabrario_mock_session"
const MOCK_USERS_KEY = "palabrario_mock_users"
const MOCK_DECKS_KEY = "palabrario_mock_decks"
const MOCK_COLLECTIONS_KEY = "palabrario_mock_collections"
const MOCK_SAVED_DECKS_KEY = "palabrario_mock_saved_decks"
const MOCK_SAVED_COLLECTIONS_KEY = "palabrario_mock_saved_collections"
const MOCK_MASTERY_KEY = "palabrario_mock_mastery"
const MOCK_XP_LEDGER_KEY = "palabrario_mock_xp_ledger"
const MOCK_UNLOCKED_ACHIEVEMENTS_KEY = "palabrario_mock_unlocked_achievements"
const MOCK_STUDY_ROUNDS_KEY = "palabrario_mock_study_rounds"
const MOCK_MATCH_REPLAYS_KEY = "palabrario_mock_match_replays"
const MOCK_WORDS_KEY = "palabrario_mock_words"
const MOCK_CONCEPTS_KEY = "palabrario_mock_concepts"
const MOCK_SENSE_CONCEPTS_KEY = "palabrario_mock_sense_concepts"
const MOCK_PROPOSALS_KEY = "palabrario_mock_proposals"
const MOCK_REPORTS_KEY = "palabrario_mock_reports"
const MOCK_EDITOR_REQUESTS_KEY = "palabrario_mock_editor_requests"
const MOCK_TICKETS_KEY = "palabrario_mock_tickets"
const MOCK_TICKET_REDEMPTIONS_KEY = "palabrario_mock_ticket_redemptions"

const allFixtureAccounts: MockAccountRecord[] = [...mockAccountRecords, mockAdminAccountRecord]

const VALID_DIALECTS = new Set(["MX", "ES", "AR", "CO", "CL", "CU", "CAM", "PAN"])
const USERNAME_REGEX = /^[a-z0-9][a-z0-9_-]{2,49}$/
const EMAIL_REGEX = /^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/
const utf8Encoder = new TextEncoder()

function cryptoRandomFraction(): number {
  return crypto.getRandomValues(new Uint32Array(1))[0] / 0x100000000
}

const SYSTEM_OWNER_USERNAMES: Record<string, string> = {
  "00000000-0000-4000-8000-000000000099": "palabrario",
  "00000000-0000-4000-8000-000000000004": "editora_andina",
  "00000000-0000-4000-8000-000000000005": "caribe_viva",
  "00000000-0000-4000-8000-000000000006": "paisa_parlante",
}

function delay(): Promise<void> {
  const ms = 50 + Math.floor(cryptoRandomFraction() * 71) // 50-120ms
  return new Promise((resolve) => setTimeout(resolve, ms))
}

/** Lowercase and strip diacritics so "bacan" matches "Bacán". */
function normalize(text: string): string {
  return text
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .trim()
}

function clone<T>(value: T): T {
  return structuredClone(value)
}

function isValidEmail(email: string): boolean {
  if (!email || email.length > 255 || /\s/.test(email) || !EMAIL_REGEX.test(email)) {
    return false
  }
  const atIndex = email.indexOf("@")
  if (atIndex <= 0) return false
  const domain = email.slice(atIndex + 1)
  return domain.includes(".") && !domain.startsWith(".") && !domain.endsWith(".")
}

function readStorage(): UserProfile | null {
  try {
    const raw = localStorage.getItem(SESSION_KEY)
    return raw ? UserProfile.createFrom(raw) : null
  } catch {
    return null
  }
}

function writeStorage(profile: UserProfile | null): void {
  try {
    if (profile) localStorage.setItem(SESSION_KEY, JSON.stringify(profile))
    else localStorage.removeItem(SESSION_KEY)
  } catch {
    // Storage unavailable: in-memory state is still authoritative.
  }
}

function cloneAccountRecords(records: MockAccountRecord[]): MockAccountRecord[] {
  return records.map((record) => ({
    user: clone(record.user),
    password: record.password,
    is_active: record.is_active,
  }))
}

function hydrateAccountRecord(item: unknown): MockAccountRecord | null {
  if (!item || typeof item !== "object") return null
  if ("user" in item) {
    const record = item as { user: unknown; password?: unknown; is_active?: unknown }
    return {
      user: UserProfile.createFrom(record.user),
      password: typeof record.password === "string" ? record.password : MOCK_DEMO_PASSWORD,
      is_active: typeof record.is_active === "boolean" ? record.is_active : true,
    }
  }
  return {
    user: UserProfile.createFrom(item),
    password: MOCK_DEMO_PASSWORD,
    is_active: true,
  }
}

function appendMissingFixtures(hydrated: MockAccountRecord[]): void {
  for (const fixture of allFixtureAccounts) {
    const exists = hydrated.some(
      (candidate) => candidate.user.email.toLowerCase() === fixture.user.email.toLowerCase(),
    )
    if (!exists) {
      hydrated.push({
        user: clone(fixture.user),
        password: fixture.password,
        is_active: fixture.is_active,
      })
    }
  }
}

function readAccountsStorage(): MockAccountRecord[] {
  try {
    const raw = localStorage.getItem(MOCK_USERS_KEY)
    if (!raw) return cloneAccountRecords(allFixtureAccounts)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return cloneAccountRecords(allFixtureAccounts)

    const hydrated: MockAccountRecord[] = []
    for (const item of parsed) {
      const record = hydrateAccountRecord(item)
      if (record) hydrated.push(record)
    }

    // Ensure built-in fixture accounts (including admin and suspended fixtures) remain available.
    appendMissingFixtures(hydrated)
    return hydrated
  } catch {
    return cloneAccountRecords(allFixtureAccounts)
  }
}

function writeAccountsStorage(accounts: MockAccountRecord[]): void {
  try {
    localStorage.setItem(MOCK_USERS_KEY, JSON.stringify(accounts))
  } catch {
    // Storage unavailable: in-memory state is still authoritative.
  }
}

function requireActiveSession(): UserProfile {
  const session = readStorage()
  if (!session) {
    throw new Error("Authentication required.")
  }
  const accounts = readAccountsStorage()
  const account = accounts.find((candidate) => candidate.user.id_user === session.id_user)
  if (account && !account.is_active) {
    writeStorage(null)
    throw new Error("This account has been suspended by an administrator.")
  }
  return account ? clone(account.user) : session
}

function requireRole(user: UserProfile, ...allowed: AccountRole[]): void {
  if (!allowed.includes(user.role)) {
    throw new Error("Forbidden: insufficient role permissions for this operation.")
  }
}

function readWordsStorage(): WordDetail[] {
  try {
    const raw = localStorage.getItem(MOCK_WORDS_KEY)
    if (!raw) return clone(mockWords)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockWords)
    return parsed.map((item) => WordDetail.createFrom(item))
  } catch {
    return clone(mockWords)
  }
}

function writeWordsStorage(words: WordDetail[]): void {
  try {
    localStorage.setItem(MOCK_WORDS_KEY, JSON.stringify(words))
  } catch {
    // Storage unavailable
  }
}

function readConceptsStorage(): SemanticConcept[] {
  try {
    const raw = localStorage.getItem(MOCK_CONCEPTS_KEY)
    if (!raw) return clone(mockSemanticConcepts)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockSemanticConcepts)
    return parsed.map((item) => SemanticConcept.createFrom(item))
  } catch {
    return clone(mockSemanticConcepts)
  }
}

function writeConceptsStorage(concepts: SemanticConcept[]): void {
  try {
    localStorage.setItem(MOCK_CONCEPTS_KEY, JSON.stringify(concepts))
  } catch {
    // Storage unavailable
  }
}

function readSenseConceptsStorage(): Record<string, number[]> {
  try {
    const raw = localStorage.getItem(MOCK_SENSE_CONCEPTS_KEY)
    if (!raw) return {}
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return {}
    return parsed as Record<string, number[]>
  } catch {
    return {}
  }
}

function writeSenseConceptsStorage(map: Record<string, number[]>): void {
  try {
    localStorage.setItem(MOCK_SENSE_CONCEPTS_KEY, JSON.stringify(map))
  } catch {
    // Storage unavailable
  }
}

function readProposalsStorage(): SenseQuorumDetail[] {
  try {
    const raw = localStorage.getItem(MOCK_PROPOSALS_KEY)
    if (!raw) return clone(mockSenseQuorumDetails)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockSenseQuorumDetails)
    return parsed.map((item) => SenseQuorumDetail.createFrom(item))
  } catch {
    return clone(mockSenseQuorumDetails)
  }
}

function writeProposalsStorage(proposals: SenseQuorumDetail[]): void {
  try {
    localStorage.setItem(MOCK_PROPOSALS_KEY, JSON.stringify(proposals))
  } catch {
    // Storage unavailable
  }
}

function readReportsStorage(): ContentReport[] {
  try {
    const raw = localStorage.getItem(MOCK_REPORTS_KEY)
    if (!raw) return clone(mockContentReports)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockContentReports)
    return parsed.map((item) => ContentReport.createFrom(item))
  } catch {
    return clone(mockContentReports)
  }
}

function writeReportsStorage(reports: ContentReport[]): void {
  try {
    localStorage.setItem(MOCK_REPORTS_KEY, JSON.stringify(reports))
  } catch {
    // Storage unavailable
  }
}

function readEditorRequestsStorage(): EditorRequest[] {
  try {
    const raw = localStorage.getItem(MOCK_EDITOR_REQUESTS_KEY)
    if (!raw) return clone(mockEditorRequests)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockEditorRequests)
    return parsed.map((item) => EditorRequest.createFrom(item))
  } catch {
    return clone(mockEditorRequests)
  }
}

function writeEditorRequestsStorage(requests: EditorRequest[]): void {
  try {
    localStorage.setItem(MOCK_EDITOR_REQUESTS_KEY, JSON.stringify(requests))
  } catch {
    // Storage unavailable
  }
}

function readTicketsStorage(): InvitationTicket[] {
  try {
    const raw = localStorage.getItem(MOCK_TICKETS_KEY)
    if (!raw) return clone(mockInvitationTickets)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockInvitationTickets)
    return parsed.map((item) => InvitationTicket.createFrom(item))
  } catch {
    return clone(mockInvitationTickets)
  }
}

function writeTicketsStorage(tickets: InvitationTicket[]): void {
  try {
    localStorage.setItem(MOCK_TICKETS_KEY, JSON.stringify(tickets))
  } catch {
    // Storage unavailable
  }
}

function readTicketRedemptionsStorage(): Record<string, string[]> {
  try {
    const raw = localStorage.getItem(MOCK_TICKET_REDEMPTIONS_KEY)
    if (!raw) return {}
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return {}
    return parsed as Record<string, string[]>
  } catch {
    return {}
  }
}

function writeTicketRedemptionsStorage(map: Record<string, string[]>): void {
  try {
    localStorage.setItem(MOCK_TICKET_REDEMPTIONS_KEY, JSON.stringify(map))
  } catch {
    // Storage unavailable
  }
}

function syncUserGamification(updatedUser: UserProfile): void {
  writeStorage(clone(updatedUser))
  const accounts = readAccountsStorage()
  const idx = accounts.findIndex((candidate) => candidate.user.id_user === updatedUser.id_user)
  if (idx !== -1) {
    accounts[idx] = {
      ...accounts[idx],
      user: clone(updatedUser),
    }
    writeAccountsStorage(accounts)
  }
}

function readDecksStorage(): Deck[] {
  try {
    const raw = localStorage.getItem(MOCK_DECKS_KEY)
    if (!raw) return clone(mockDeckDetails)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockDeckDetails)
    return parsed.map((item) => Deck.createFrom(item))
  } catch {
    return clone(mockDeckDetails)
  }
}

function writeDecksStorage(decks: Deck[]): void {
  try {
    localStorage.setItem(MOCK_DECKS_KEY, JSON.stringify(decks))
  } catch {
    // Storage unavailable
  }
}

function readCollectionsStorage(): Collection[] {
  try {
    const raw = localStorage.getItem(MOCK_COLLECTIONS_KEY)
    if (!raw) return clone(mockCollectionDetails)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockCollectionDetails)
    return parsed.map((item) => Collection.createFrom(item))
  } catch {
    return clone(mockCollectionDetails)
  }
}

function writeCollectionsStorage(collections: Collection[]): void {
  try {
    localStorage.setItem(MOCK_COLLECTIONS_KEY, JSON.stringify(collections))
  } catch {
    // Storage unavailable
  }
}

function readSavedIdMap(
  storageKey: string,
  defaults: Record<string, number[]>,
): Record<string, number[]> {
  try {
    const raw = localStorage.getItem(storageKey)
    if (!raw) return clone(defaults)
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return clone(defaults)
    }
    const result: Record<string, number[]> = {}
    for (const [key, value] of Object.entries(parsed as Record<string, unknown>)) {
      if (Array.isArray(value)) {
        result[key] = value.filter((id): id is number => typeof id === "number")
      }
    }
    return result
  } catch {
    return clone(defaults)
  }
}

function writeSavedIdMap(storageKey: string, map: Record<string, number[]>): void {
  try {
    localStorage.setItem(storageKey, JSON.stringify(map))
  } catch {
    // Storage unavailable
  }
}

function readMasteryStorage(): Record<string, UserMastery[]> {
  try {
    const raw = localStorage.getItem(MOCK_MASTERY_KEY)
    if (!raw) return clone(mockMasteryByUser)
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return clone(mockMasteryByUser)
    }
    const result: Record<string, UserMastery[]> = {}
    for (const [userId, items] of Object.entries(parsed as Record<string, unknown>)) {
      if (Array.isArray(items)) {
        result[userId] = items.map((item) => UserMastery.createFrom(item))
      }
    }
    return result
  } catch {
    return clone(mockMasteryByUser)
  }
}

function writeMasteryStorage(data: Record<string, UserMastery[]>): void {
  try {
    localStorage.setItem(MOCK_MASTERY_KEY, JSON.stringify(data))
  } catch {
    // Storage unavailable
  }
}

function readXPLedgerStorage(): Record<string, XPTransactionItem[]> {
  try {
    const raw = localStorage.getItem(MOCK_XP_LEDGER_KEY)
    if (!raw) return clone(mockXPLedgerByUser)
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return clone(mockXPLedgerByUser)
    }
    const result: Record<string, XPTransactionItem[]> = {}
    for (const [userId, items] of Object.entries(parsed as Record<string, unknown>)) {
      if (Array.isArray(items)) {
        result[userId] = items.map((item) => XPTransactionItem.createFrom(item))
      }
    }
    return result
  } catch {
    return clone(mockXPLedgerByUser)
  }
}

function writeXPLedgerStorage(data: Record<string, XPTransactionItem[]>): void {
  try {
    localStorage.setItem(MOCK_XP_LEDGER_KEY, JSON.stringify(data))
  } catch {
    // Storage unavailable
  }
}

interface UnlockedAchievementRecord {
  code: string
  unlocked_at: string
  first_earned_at: string
  last_earned_at: string
  times_earned: number
  progress_current: number
  current_tier: string
}

function defaultUnlockedAchievementsMap(): Record<string, UnlockedAchievementRecord[]> {
  const accounts = readAccountsStorage()
  const result: Record<string, UnlockedAchievementRecord[]> = {}
  for (const acc of accounts) {
    const seeded = mockInitialAchievementProgressByUser[acc.user.user_name]
    if (seeded && seeded.length > 0) {
      result[acc.user.id_user] = seeded.map((entry) => ({ ...entry }))
      continue
    }
    const codes = mockUnlockedCodesByUser[acc.user.user_name] ?? []
    result[acc.user.id_user] = codes.map((code) => {
      const badge = mockAchievements.find((a) => a.code === code)
      const unlockedAt = badge?.unlocked_at ?? "2026-02-01T12:00:00.000Z"
      return {
        code,
        unlocked_at: unlockedAt,
        first_earned_at: unlockedAt,
        last_earned_at: unlockedAt,
        times_earned: 1,
        progress_current: badge?.milestones?.[0]?.target ?? 1,
        current_tier: badge?.tier ?? "BRONZE",
      }
    })
  }
  return result
}

function normalizeAchievementRecord(raw: Partial<UnlockedAchievementRecord> & { code: string }): UnlockedAchievementRecord {
  const unlockedAt = raw.unlocked_at ?? "2026-02-01T12:00:00.000Z"
  const badge = mockAchievements.find((a) => a.code === raw.code)
  return {
    code: raw.code,
    unlocked_at: unlockedAt,
    first_earned_at: raw.first_earned_at ?? unlockedAt,
    last_earned_at: raw.last_earned_at ?? unlockedAt,
    times_earned: raw.times_earned ?? 1,
    progress_current: raw.progress_current ?? (badge?.milestones?.[0]?.target ?? 1),
    current_tier: raw.current_tier ?? (badge?.tier ?? "BRONZE"),
  }
}

function readUnlockedAchievementsStorage(): Record<string, UnlockedAchievementRecord[]> {
  try {
    const raw = localStorage.getItem(MOCK_UNLOCKED_ACHIEVEMENTS_KEY)
    if (!raw) return defaultUnlockedAchievementsMap()
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return defaultUnlockedAchievementsMap()
    }
    const out: Record<string, UnlockedAchievementRecord[]> = {}
    for (const [uid, list] of Object.entries(parsed as Record<string, unknown>)) {
      if (Array.isArray(list)) {
        out[uid] = list
          .filter((item): item is Partial<UnlockedAchievementRecord> & { code: string } =>
            Boolean(item && typeof item === "object" && "code" in item && typeof (item as { code: unknown }).code === "string"),
          )
          .map(normalizeAchievementRecord)
      }
    }
    return out
  } catch {
    return defaultUnlockedAchievementsMap()
  }
}

function writeUnlockedAchievementsStorage(
  data: Record<string, UnlockedAchievementRecord[]>,
): void {
  try {
    localStorage.setItem(MOCK_UNLOCKED_ACHIEVEMENTS_KEY, JSON.stringify(data))
  } catch {
    // Storage unavailable
  }
}

function findSenseById(senseId: number): SenseDetail | null {
  for (const word of readWordsStorage()) {
    const sense = word.senses.find((candidate) => candidate.id_sense === senseId)
    if (sense) return clone(sense)
  }
  return null
}

function topRegionsFromCounts(counts: Map<string, number>): string[] {
  return Array.from(counts.entries())
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .slice(0, 3)
    .map(([name]) => name)
}

function computeDeckRegionNames(items: DeckItem[]): string[] {
  const counts = new Map<string, number>()
  for (const item of items) {
    const region = item.sense?.region_name?.trim()
    if (region) {
      counts.set(region, (counts.get(region) ?? 0) + 1)
    }
  }
  return topRegionsFromCounts(counts)
}

function accumulateDeckRegions(deck: Deck, counts: Map<string, number>): void {
  const rawRegions =
    deck.items && deck.items.length > 0
      ? deck.items.map((item) => item.sense?.region_name)
      : deck.region_names

  for (const raw of rawRegions) {
    const region = raw?.trim()
    if (region) {
      counts.set(region, (counts.get(region) ?? 0) + 1)
    }
  }
}

function computeCollectionRegionNames(decks: Deck[]): string[] {
  const counts = new Map<string, number>()
  for (const deck of decks) {
    accumulateDeckRegions(deck, counts)
  }
  return topRegionsFromCounts(counts)
}

function resolveOwnerUserName(idUser: string): string {
  const accounts = readAccountsStorage()
  const match = accounts.find((candidate) => candidate.user.id_user === idUser)
  if (match) return match.user.user_name
  return SYSTEM_OWNER_USERNAMES[idUser] ?? "palabrario"
}

const SM2_QUALITY_MAP: Record<number, number> = {
  1: 1,
  2: 3,
  3: 4,
  4: 5,
}

function resolvePassingStage(
  consecutiveCorrect: number,
  currentIntervalDays: number,
): { progressStage: MasteryStage; masteryPercentage: number } {
  if (consecutiveCorrect >= 5 && currentIntervalDays >= 21) {
    return { progressStage: MasteryStage.StageMastered, masteryPercentage: 100.0 }
  }
  if (consecutiveCorrect >= 3 && currentIntervalDays >= 6) {
    return { progressStage: MasteryStage.StageReviewing, masteryPercentage: 75.0 }
  }
  return { progressStage: MasteryStage.StageLearning, masteryPercentage: 40.0 }
}

function calculatePassingSM2(
  prevConsecutive: number,
  prevInterval: number,
  prevEf: number,
  q: number,
  qualityRating: number,
): {
  ef: number
  consecutiveCorrect: number
  currentIntervalDays: number
  progressStage: MasteryStage
  masteryPercentage: number
  xpAwarded: number
} {
  const consecutiveCorrect = prevConsecutive + 1
  let currentIntervalDays = Math.ceil(prevInterval * prevEf)
  if (consecutiveCorrect === 1) {
    currentIntervalDays = 1
  } else if (consecutiveCorrect === 2) {
    currentIntervalDays = 6
  }

  const diff = 5 - q
  const efAdjustment = 0.1 - diff * (0.08 + diff * 0.02)
  const ef = Math.max(1.3, prevEf + efAdjustment)
  const { progressStage, masteryPercentage } = resolvePassingStage(
    consecutiveCorrect,
    currentIntervalDays,
  )
  const xpAwarded = qualityRating === 4 ? 20 : 15
  return {
    ef,
    consecutiveCorrect,
    currentIntervalDays,
    progressStage,
    masteryPercentage,
    xpAwarded,
  }
}

function calculateSM2(
  prev: UserMastery | null,
  qualityRating: number,
  now: Date,
  userId: string,
  senseId: number,
): { mastery: UserMastery; xpAwarded: number } {
  const q = SM2_QUALITY_MAP[qualityRating] ?? 1
  const baseEf = prev ? prev.easiness_factor : 2.5
  const baseConsecutive = prev ? prev.consecutive_correct : 0
  const timesReviewed = (prev ? prev.times_reviewed : 0) + 1
  const prevInterval = prev ? prev.current_interval_days : 1

  const outcome =
    qualityRating === 1
      ? {
          ef: Math.max(1.3, baseEf - 0.2),
          consecutiveCorrect: 0,
          currentIntervalDays: 1,
          progressStage: MasteryStage.StageLearning,
          masteryPercentage: 20.0,
          xpAwarded: 5,
        }
      : calculatePassingSM2(baseConsecutive, prevInterval, baseEf, q, qualityRating)

  const { ef, consecutiveCorrect, currentIntervalDays, progressStage, masteryPercentage, xpAwarded } =
    outcome

  const nextReviewAt = new Date(now.getTime() + currentIntervalDays * 86_400_000).toISOString()
  const lastReviewedAt = now.toISOString()

  return {
    mastery: new UserMastery({
      id_user: userId,
      id_sense: senseId,
      progress_stage: progressStage,
      mastery_percentage: masteryPercentage,
      consecutive_correct: consecutiveCorrect,
      times_reviewed: timesReviewed,
      easiness_factor: Number(ef.toFixed(4)),
      current_interval_days: currentIntervalDays,
      next_review_at: nextReviewAt,
      last_reviewed_at: lastReviewedAt,
    }),
    xpAwarded,
  }
}

function hydrateAchievementsForUser(
  unlockedRecords: UnlockedAchievementRecord[],
  currentStreak: number,
  userMastery: UserMastery[] = [],
): AchievementStatus[] {
  const byCode = new Map(unlockedRecords.map((r) => [r.code, r]))
  const masteredCount = userMastery.filter(
    (m) => m.progress_stage === MasteryStage.StageMastered,
  ).length

  return mockAchievements.map((badge) => {
    const rec = byCode.get(badge.code)
    let progressCurrent = rec?.progress_current ?? 0
    if (badge.code === "daily_streak" && currentStreak > progressCurrent) {
      progressCurrent = currentStreak
    } else if (badge.code === "sense_mastered" && masteredCount > progressCurrent) {
      progressCurrent = masteredCount
    }

    const milestones = (badge.milestones ?? []).map(
      (m) =>
        new AchievementMilestone({
          target: m.target,
          tier: m.tier,
          xp_bonus: m.xp_bonus,
          is_reached: progressCurrent >= m.target,
        }),
    )

    let currentTier = rec?.current_tier || badge.tier
    for (const m of milestones) {
      if (m.is_reached) {
        currentTier = m.tier
      }
    }

    return new AchievementStatus({
      ...badge,
      tier: currentTier,
      is_unlocked: rec !== undefined,
      unlocked_at: rec?.unlocked_at ?? null,
      times_earned: rec?.times_earned ?? 0,
      progress_current: progressCurrent,
      first_earned_at: rec?.first_earned_at ?? null,
      last_earned_at: rec?.last_earned_at ?? null,
      milestones,
    })
  })
}

function evaluateMilestoneProgress(
  milestones: AchievementMilestone[],
  prevProgress: number,
  newProgress: number,
  isRepeatable: boolean,
): { crossed: AchievementMilestone[]; currentTier: string; totalBonusXP: number } {
  if (milestones.length === 0) {
    return { crossed: [], currentTier: "", totalBonusXP: 0 }
  }
  const sorted = [...milestones].sort((a, b) => a.target - b.target)
  let currentTier = sorted[0].tier
  const crossed: AchievementMilestone[] = []
  let totalBonusXP = 0

  for (const m of sorted) {
    if (newProgress >= m.target) {
      currentTier = m.tier
    }
    if (prevProgress < m.target && newProgress >= m.target) {
      crossed.push(
        new AchievementMilestone({
          target: m.target,
          tier: m.tier,
          xp_bonus: m.xp_bonus,
          is_reached: true,
        }),
      )
      totalBonusXP += m.xp_bonus
      if (!isRepeatable) {
        break
      }
    }
  }
  return { crossed, currentTier, totalBonusXP }
}

function findClosestMilestone(achievements: AchievementStatus[]): AchievementStatus | null {
  let best: AchievementStatus | null = null
  let bestHasProgress = false
  let bestRatio = -1

  for (const ach of achievements) {
    const milestones = ach.milestones ?? []
    if (milestones.length === 0) continue
    const sorted = [...milestones].sort((a, b) => a.target - b.target)
    let nextTarget = 0
    for (const m of sorted) {
      if (!m.is_reached && ach.progress_current < m.target) {
        nextTarget = m.target
        break
      }
    }
    if (nextTarget <= 0) continue

    const hasProgress = ach.progress_current > 0
    const ratio = ach.progress_current / nextTarget
    if (
      best === null ||
      (hasProgress && !bestHasProgress) ||
      (hasProgress === bestHasProgress && ratio > bestRatio)
    ) {
      best = clone(ach)
      bestHasProgress = hasProgress
      bestRatio = ratio
    }
  }
  return best
}

function resolveEffectiveProgress(
  existing: UnlockedAchievementRecord | null,
  newProgress: number,
  incrementTimesEarnedBy: number,
): number {
  const prevProgress = existing ? existing.progress_current : 0
  if (incrementTimesEarnedBy > 0) {
    return prevProgress + incrementTimesEarnedBy
  }
  if (existing && newProgress < prevProgress) {
    return prevProgress
  }
  return newProgress
}

function resolveBadgeMilestones(badgeDef: AchievementStatus): AchievementMilestone[] {
  if (badgeDef.milestones && badgeDef.milestones.length > 0) {
    return badgeDef.milestones
  }
  return [
    new AchievementMilestone({
      target: 1,
      tier: badgeDef.tier,
      xp_bonus: badgeDef.xp_reward,
      is_reached: false,
    }),
  ]
}

function recordMockAchievementProgress(
  userId: string,
  slug: string,
  newProgress: number,
  incrementTimesEarnedBy: number,
  nowIso: string,
): { badge: AchievementStatus | null; bonusXP: number } {
  const badgeDef = mockAchievements.find((a) => a.code === slug)
  if (!badgeDef) return { badge: null, bonusXP: 0 }

  const unlockedAll = readUnlockedAchievementsStorage()
  const userRecords = unlockedAll[userId] ?? []
  const existingIdx = userRecords.findIndex((r) => r.code === slug)
  const existing = existingIdx !== -1 ? userRecords[existingIdx] : null

  const prevProgress = existing ? existing.progress_current : 0
  const effectiveProgress = resolveEffectiveProgress(existing, newProgress, incrementTimesEarnedBy)
  const milestones = resolveBadgeMilestones(badgeDef)

  const { crossed, currentTier, totalBonusXP } = evaluateMilestoneProgress(
    milestones,
    prevProgress,
    effectiveProgress,
    badgeDef.is_repeatable,
  )

  const firstTarget = [...milestones].sort((a, b) => a.target - b.target)[0]?.target ?? 1
  if (existing === null && (effectiveProgress < firstTarget || crossed.length === 0)) {
    return { badge: null, bonusXP: 0 }
  }

  const timesDelta =
    incrementTimesEarnedBy > 0 ? incrementTimesEarnedBy : Math.max(0, crossed.length)
  let nextTimesEarned = Math.max(1, timesDelta)
  if (existing) {
    nextTimesEarned = badgeDef.is_repeatable
      ? existing.times_earned + timesDelta
      : Math.max(1, existing.times_earned)
  }

  const updatedRecord: UnlockedAchievementRecord = {
    code: slug,
    unlocked_at: existing?.unlocked_at ?? nowIso,
    first_earned_at: existing?.first_earned_at ?? nowIso,
    last_earned_at: crossed.length > 0 || timesDelta > 0 ? nowIso : (existing?.last_earned_at ?? nowIso),
    times_earned: nextTimesEarned,
    progress_current: effectiveProgress,
    current_tier: currentTier || existing?.current_tier || badgeDef.tier,
  }

  if (existingIdx !== -1) {
    userRecords[existingIdx] = updatedRecord
  } else {
    userRecords.push(updatedRecord)
  }
  unlockedAll[userId] = userRecords
  writeUnlockedAchievementsStorage(unlockedAll)

  if (crossed.length === 0) {
    return { badge: null, bonusXP: 0 }
  }

  const hydratedMilestones = milestones.map(
    (m) =>
      new AchievementMilestone({
        target: m.target,
        tier: m.tier,
        xp_bonus: m.xp_bonus,
        is_reached: effectiveProgress >= m.target,
      }),
  )

  return {
    badge: new AchievementStatus({
      ...badgeDef,
      tier: updatedRecord.current_tier,
      is_unlocked: true,
      unlocked_at: updatedRecord.unlocked_at,
      times_earned: updatedRecord.times_earned,
      progress_current: updatedRecord.progress_current,
      first_earned_at: updatedRecord.first_earned_at,
      last_earned_at: updatedRecord.last_earned_at,
      milestones: hydratedMilestones,
    }),
    bonusXP: totalBonusXP,
  }
}

const SPANISH_ACCENT_MAP: Record<string, string> = {
  á: "a",
  à: "a",
  ä: "a",
  â: "a",
  é: "e",
  è: "e",
  ë: "e",
  ê: "e",
  í: "i",
  ì: "i",
  ï: "i",
  î: "i",
  ó: "o",
  ò: "o",
  ö: "o",
  ô: "o",
  ú: "u",
  ù: "u",
  ü: "u",
  û: "u",
}

function normalizeSpanishAnswer(raw: string): string {
  const trimmed = raw.trim().toLowerCase()
  if (!trimmed) return ""
  const collapsed = trimmed.replaceAll(/\s+/g, " ")
  let out = ""
  for (const ch of collapsed) {
    out += SPANISH_ACCENT_MAP[ch] ?? ch
  }
  return out
}

function shuffleArray<T>(items: T[]): T[] {
  const arr = [...items]
  for (let i = arr.length - 1; i > 0; i--) {
    const j = Math.floor(cryptoRandomFraction() * (i + 1))
    ;[arr[i], arr[j]] = [arr[j], arr[i]]
  }
  return arr
}

function collectUniqueOptions(
  sources: string[],
  target: string[],
  seen: Set<string>,
  keyFn: (s: string) => string,
): void {
  for (const item of sources) {
    if (target.length >= 3) break
    const trimmed = item.trim()
    if (!trimmed) continue
    const k = keyFn(trimmed)
    if (seen.has(k)) continue
    seen.add(k)
    target.push(trimmed)
  }
}

function buildUniqueStringOptions(
  correct: string,
  priority: string[],
  candidates: string[],
  normalizeKey: boolean,
): string[] {
  const keyFn = (s: string) =>
    normalizeKey ? normalizeSpanishAnswer(s) : s.trim().toLowerCase()

  const seen = new Set<string>([keyFn(correct)])
  const distractors: string[] = []

  collectUniqueOptions(priority, distractors, seen, keyFn)
  if (distractors.length < 3) {
    collectUniqueOptions(candidates, distractors, seen, keyFn)
  }

  return shuffleArray([correct, ...distractors])
}

function maskWordInSentence(sentence: string, normLemma: string): string | null {
  if (!sentence.trim() || !normLemma) return null
  const tokenRegex = /[\p{L}\p{N}]+/gu
  let match: RegExpExecArray | null
  while ((match = tokenRegex.exec(sentence)) !== null) {
    if (normalizeSpanishAnswer(match[0]) === normLemma) {
      return `${sentence.slice(0, match.index)}_____${sentence.slice(match.index + match[0].length)}`
    }
  }
  return null
}

function findMaskedExampleSentence(examples: Example[], lemma: string): string | null {
  const normLemma = normalizeSpanishAnswer(lemma)
  if (!normLemma) return null
  for (const ex of examples) {
    const masked = maskWordInSentence(ex.sentence, normLemma)
    if (masked) return masked
  }
  return null
}

function buildLemmaHint(lemma: string, regionName: string): string {
  const trimmed = lemma.trim()
  const chars = Array.from(trimmed)
  const firstChar = chars[0] ? chars[0].toUpperCase() : "?"
  return `Starts with «${firstChar}» · ${chars.length} chars · ${regionName}`
}

interface MockBuiltQuestion {
  id_sense: number
  modality: string
  prompt: string
  options: string[]
  correct_answer: string
  accepts_typed_input: boolean
  hint_text: string
  explanation: string
}

interface MockDistractorCandidate {
  id_sense: number
  id_word: number
  lemma: string
  region_code: string
  region_name: string
  short_definition: string
  image_url: string
}

function buildNewStageQuestion(
  card: StudyCardItem,
  sameLemmaTraps: MockDistractorCandidate[],
  visualPool: string[],
  poolDefs: string[],
  explanation: string,
): MockBuiltQuestion {
  const imgUrl = card.image_url?.trim() ?? ""
  if (imgUrl && visualPool.length >= 4) {
    return {
      id_sense: card.id_sense,
      modality: "WORD_TO_IMAGE",
      prompt: `Which image represents «${card.lemma}» (${card.region_name})?`,
      options: buildUniqueStringOptions(imgUrl, [], visualPool, false),
      correct_answer: imgUrl,
      accepts_typed_input: false,
      hint_text: `${card.region_name} · ${card.part_of_speech} · usage: ${(card.usage_frequency || "common").toLowerCase()}`,
      explanation,
    }
  }
  const priority: string[] = []
  for (const trap of sameLemmaTraps) {
    const def = trap.short_definition.trim()
    if (def && def.toLowerCase() !== card.short_definition.toLowerCase()) {
      priority.push(def)
      break
    }
  }
  return {
    id_sense: card.id_sense,
    modality: "WORD_TO_DEFINITION",
    prompt: `What does «${card.lemma}» mean in ${card.region_name}?`,
    options: buildUniqueStringOptions(card.short_definition, priority, poolDefs, false),
    correct_answer: card.short_definition,
    accepts_typed_input: false,
    hint_text: `${card.region_name} · ${card.part_of_speech} · usage: ${(card.usage_frequency || "common").toLowerCase()}`,
    explanation,
  }
}

function buildMockStudyQuestion(
  card: StudyCardItem,
  deckPool: MockDistractorCandidate[],
  globalPool: MockDistractorCandidate[],
  sameLemmaTraps: MockDistractorCandidate[],
  visualPool: string[],
): MockBuiltQuestion {
  const stage = card.current_mastery?.progress_stage || MasteryStage.StageNew
  const explanation = `«${card.lemma}» (${card.region_name}, ${card.part_of_speech}) means "${card.short_definition}".`
  const poolLemmas = [...deckPool, ...globalPool].map((c) => c.lemma).filter(Boolean)
  const poolDefs = [...deckPool, ...globalPool].map((c) => c.short_definition).filter(Boolean)

  const buildDefToWord = (acceptsTyped: boolean): MockBuiltQuestion => ({
    id_sense: card.id_sense,
    modality: "DEFINITION_TO_WORD",
    prompt: `Which ${card.region_name} word (${card.part_of_speech}) means "${card.short_definition}"?`,
    options: buildUniqueStringOptions(card.lemma, [], poolLemmas, true),
    correct_answer: card.lemma,
    accepts_typed_input: acceptsTyped,
    hint_text: buildLemmaHint(card.lemma, card.region_name),
    explanation,
  })

  switch (stage) {
    case MasteryStage.StageNew:
      return buildNewStageQuestion(card, sameLemmaTraps, visualPool, poolDefs, explanation)

    case MasteryStage.StageLearning: {
      const masked = findMaskedExampleSentence(card.examples, card.lemma)
      if (masked) {
        return {
          id_sense: card.id_sense,
          modality: "SENTENCE_COMPLETION",
          prompt: `Complete the ${card.region_name} sentence: "${masked}"`,
          options: buildUniqueStringOptions(card.lemma, [], poolLemmas, true),
          correct_answer: card.lemma,
          accepts_typed_input: false,
          hint_text: buildLemmaHint(card.lemma, card.region_name),
          explanation,
        }
      }
      return buildDefToWord(false)
    }

    case MasteryStage.StageReviewing: {
      const eq = card.regional_equivalents?.[0]
      if (eq) {
        return {
          id_sense: card.id_sense,
          modality: "REGIONAL_EQUIVALENT",
          prompt: `In ${card.region_name}, «${card.lemma}» means "${card.short_definition}". How is it called in ${eq.region_name}?`,
          options: buildUniqueStringOptions(eq.lemma, [], poolLemmas, true),
          correct_answer: eq.lemma,
          accepts_typed_input: false,
          hint_text: buildLemmaHint(eq.lemma, eq.region_name),
          explanation: `In ${card.region_name}, «${card.lemma}» corresponds to «${eq.lemma}» in ${eq.region_name} (${card.part_of_speech}: ${card.short_definition}).`,
        }
      }
      const masked = findMaskedExampleSentence(card.examples, card.lemma)
      if (masked) {
        return {
          id_sense: card.id_sense,
          modality: "SENTENCE_COMPLETION",
          prompt: `Complete the ${card.region_name} sentence: "${masked}"`,
          options: buildUniqueStringOptions(card.lemma, [], poolLemmas, true),
          correct_answer: card.lemma,
          accepts_typed_input: false,
          hint_text: buildLemmaHint(card.lemma, card.region_name),
          explanation,
        }
      }
      return buildDefToWord(false)
    }

    case MasteryStage.StageMastered:
      return buildDefToWord(true)

    default:
      return buildDefToWord(false)
  }
}

function deriveSM2Quality(isCorrect: boolean, usedHint: boolean, timeSpentMs: number): number {
  if (!isCorrect) return 1
  if (usedHint) return 2
  if (timeSpentMs > 0 && timeSpentMs <= 6000) return 4
  return 3
}

function applyPracticeSafeSM2(
  prev: UserMastery | null,
  qualityRating: number,
  wasDue: boolean,
  now: Date,
  userId: string,
  senseId: number,
): { mastery: UserMastery; xpAwarded: number } {
  if (wasDue || qualityRating === 1) {
    const res = calculateSM2(prev, qualityRating, now, userId, senseId)
    if (!wasDue && qualityRating >= 2) {
      res.xpAwarded = 10
    }
    return res
  }

  const nowIso = now.toISOString()
  if (!prev) {
    return {
      mastery: new UserMastery({
        id_user: userId,
        id_sense: senseId,
        progress_stage: MasteryStage.StageNew,
        mastery_percentage: 0,
        consecutive_correct: 0,
        times_reviewed: 1,
        easiness_factor: 2.5,
        current_interval_days: 1,
        next_review_at: nowIso,
        last_reviewed_at: nowIso,
      }),
      xpAwarded: 10,
    }
  }

  return {
    mastery: new UserMastery({
      ...prev,
      times_reviewed: prev.times_reviewed + 1,
      last_reviewed_at: nowIso,
    }),
    xpAwarded: 10,
  }
}

interface MockStudyRoundItemRecord {
  item_order: number
  id_sense: number
  modality: string
  prompt: string
  options: string[]
  correct_answer: string
  accepts_typed_input: boolean
  hint_text: string
  explanation: string
  was_due: boolean
  prev_stage: MasteryStage
  prev_mastery_percentage: number
  is_answered: boolean
  answered_correctly: boolean
  used_hint: boolean
  was_redeemed: boolean
  time_spent_ms: number
  xp_awarded: number
}

interface MockStudyRoundRecord {
  id_round: string
  id_user: string
  id_deck: number | null
  deck_title: string | null
  mode: string
  total_questions: number
  correct_first_try: number
  current_chain: number
  best_chain: number
  redeemed_count: number
  status: "IN_PROGRESS" | "COMPLETED"
  started_at: string
  completed_at: string | null
  items: MockStudyRoundItemRecord[]
  cached_summary: RoundSummaryPayload | null
}

function readStudyRoundsStorage(): MockStudyRoundRecord[] {
  try {
    const raw = localStorage.getItem(MOCK_STUDY_ROUNDS_KEY)
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    return Array.isArray(parsed) ? (parsed as MockStudyRoundRecord[]) : []
  } catch {
    return []
  }
}

function writeStudyRoundsStorage(rounds: MockStudyRoundRecord[]): void {
  try {
    localStorage.setItem(MOCK_STUDY_ROUNDS_KEY, JSON.stringify(rounds))
  } catch {
    // Storage unavailable
  }
}

class MockAuthAPI implements IAuthAPI {
  private readonly sessionExpiredListeners = new Set<(reason: string) => void>()

  private persist(profile: UserProfile | null): void {
    writeStorage(profile)
  }

  onSessionExpired(callback: (reason: string) => void): () => void {
    this.sessionExpiredListeners.add(callback)
    return () => {
      this.sessionExpiredListeners.delete(callback)
    }
  }

  triggerSessionExpired(reason = "Your session has expired. Please sign in again."): void {
    this.persist(null)
    for (const listener of this.sessionExpiredListeners) {
      listener(reason)
    }
  }

  async signIn(req: SignInRequest): Promise<UserProfile> {
    await delay()
    const email = req.email.trim().toLowerCase()
    const password = req.password

    if (!email || !password) {
      throw new Error("Email and password are required.")
    }

    const accounts = readAccountsStorage()
    const account = accounts.find((candidate) => candidate.user.email.toLowerCase() === email)
    if (account?.password !== password) {
      throw new Error("Invalid email or password.")
    }
    if (!account.is_active) {
      throw new Error("This account has been suspended by an administrator.")
    }

    this.persist(clone(account.user))
    return clone(account.user)
  }

  async signUp(req: SignUpRequest): Promise<UserProfile> {
    await delay()
    const email = req.email.trim().toLowerCase()
    const userName = req.user_name.trim().toLowerCase().replace(/^@/, "")
    const name = req.name.trim() || userName
    const anchorDialect = req.anchor_dialect.trim().toUpperCase() || "MX"

    if (!isValidEmail(email)) {
      throw new Error("Please enter a valid email address.")
    }
    if (!USERNAME_REGEX.test(userName)) {
      throw new Error(
        "Username must be 3 to 50 characters, start with a letter or number, and contain only lowercase letters, numbers, underscores, or hyphens.",
      )
    }

    const nameLen = Array.from(name).length
    if (nameLen < 2 || nameLen > 100) {
      throw new Error("Name must be between 2 and 100 characters.")
    }

    if (!VALID_DIALECTS.has(anchorDialect)) {
      throw new Error("Invalid anchor dialect. Allowed values: MX, ES, AR, CO, CL, CU, CAM, PAN.")
    }

    const passwordBytes = utf8Encoder.encode(req.password).length
    if (passwordBytes < 8) {
      throw new Error("Password must be at least 8 characters long.")
    }
    if (passwordBytes > 72) {
      throw new Error("Password must not exceed 72 bytes.")
    }

    const accounts = readAccountsStorage()
    const emailTaken = accounts.some((candidate) => candidate.user.email.toLowerCase() === email)
    if (emailTaken) {
      throw new Error("An account with that email already exists.")
    }

    const usernameTaken = accounts.some(
      (candidate) => candidate.user.user_name.toLowerCase() === userName,
    )
    if (usernameTaken) {
      throw new Error("That username is already taken.")
    }

    const now = new Date().toISOString()
    const user = new UserProfile({
      id_user: crypto.randomUUID(),
      email,
      name,
      user_name: userName,
      avatar_url: null,
      anchor_dialect: anchorDialect,
      total_xp: 0,
      current_level: 1,
      current_streak: 0,
      longest_streak: 0,
      role: AccountRole.RoleLearner,
      created_at: now,
      updated_at: now,
    })

    accounts.push({ user: clone(user), password: req.password, is_active: true })
    writeAccountsStorage(accounts)
    this.persist(clone(user))
    return clone(user)
  }

  async signOut(): Promise<void> {
    await delay()
    this.persist(null)
  }

  async getMe(): Promise<UserProfile | null> {
    await delay()
    const session = readStorage()
    if (!session) return null
    const accounts = readAccountsStorage()
    const account = accounts.find((candidate) => candidate.user.id_user === session.id_user)
    if (account && !account.is_active) {
      this.persist(null)
      return null
    }
    return clone(account ? account.user : session)
  }

  async getPublicProfileByUsername(username: string): Promise<PublicUserProfile | null> {
    await delay()
    const normalized = username.trim().replace(/^@/, "").toLowerCase()
    if (!normalized) return null
    const accounts = readAccountsStorage()
    const account = accounts.find(
      (candidate) => candidate.user.user_name.toLowerCase() === normalized,
    )
    if (!account?.is_active) return null

    const session = readStorage()
    const user = account.user
    const isOwner = session?.id_user === user.id_user

    const unlockedMap = readUnlockedAchievementsStorage()
    const unlockedRecords = unlockedMap[user.id_user] ?? []
    const masteryList = readMasteryStorage()[user.id_user] ?? []

    const decks = readDecksStorage()
    const collections = readCollectionsStorage()
    const stats = mockArenaStatsByUser[user.user_name] ?? { matches_won: 0, podium_count: 0 }

    const privateDecksCount = decks.filter(
      (deck) => !deck.is_public && deck.id_user === user.id_user,
    ).length
    const masteryMap = new Map(masteryList.map((m) => [m.id_sense, m]))
    const nowMs = Date.now()
    const dueReviewsToday = Array.from(masteryMap.values()).filter(
      (m) => Date.parse(m.next_review_at) <= nowMs,
    ).length

    const unlockedBadges = hydrateAchievementsForUser(
      unlockedRecords,
      user.current_streak,
      masteryList,
    )

    return new PublicUserProfile({
      id_user: user.id_user,
      name: user.name,
      user_name: user.user_name,
      avatar_url: user.avatar_url,
      anchor_dialect: user.anchor_dialect,
      role: user.role,
      total_xp: user.total_xp,
      current_level: user.current_level,
      current_streak: user.current_streak,
      longest_streak: user.longest_streak,
      unlocked_badges: clone(unlockedBadges),
      public_decks: clone(
        decks.filter((deck) => deck.is_public && deck.id_user === user.id_user),
      ),
      public_collections: clone(
        collections.filter(
          (collection) => collection.is_public && collection.id_user === user.id_user,
        ),
      ),
      matches_won: stats.matches_won,
      podium_count: stats.podium_count,
      is_owner: isOwner,
      email: isOwner ? user.email : null,
      private_decks_count: isOwner ? privateDecksCount : null,
      due_reviews_today: isOwner ? dueReviewsToday : null,
      created_at: user.created_at,
    })
  }

  async updateProfile(req: UpdateProfileRequest): Promise<UserProfile> {
    await delay()
    const session = requireActiveSession()
    const name = req.name.trim()
    const nameLen = Array.from(name).length
    if (nameLen < 2 || nameLen > 100) {
      throw new Error("Name must be between 2 and 100 characters.")
    }
    const anchorDialect = req.anchor_dialect.trim().toUpperCase()
    if (!VALID_DIALECTS.has(anchorDialect)) {
      throw new Error("Invalid anchor dialect. Allowed values: MX, ES, AR, CO, CL, CU, CAM, PAN.")
    }

    const updated = new UserProfile({
      ...session,
      name,
      anchor_dialect: anchorDialect,
      avatar_url: req.avatar_url !== undefined ? req.avatar_url : session.avatar_url,
      updated_at: new Date().toISOString(),
    })
    syncUserGamification(updated)
    return clone(updated)
  }

  async changePassword(req: ChangePasswordRequest): Promise<void> {
    await delay()
    const session = requireActiveSession()
    const accounts = readAccountsStorage()
    const idx = accounts.findIndex((candidate) => candidate.user.id_user === session.id_user)
    if (idx === -1) {
      throw new Error("Account not found.")
    }
    if (accounts[idx].password !== req.current_password) {
      throw new Error("Current password is incorrect.")
    }
    const newBytes = utf8Encoder.encode(req.new_password).length
    if (newBytes < 8) {
      throw new Error("New password must be at least 8 characters long.")
    }
    if (newBytes > 72) {
      throw new Error("New password must not exceed 72 bytes.")
    }
    accounts[idx] = {
      ...accounts[idx],
      password: req.new_password,
      user: new UserProfile({
        ...accounts[idx].user,
        updated_at: new Date().toISOString(),
      }),
    }
    writeAccountsStorage(accounts)
  }
}

function matchesDialect(word: WordDetail, dialect: string): boolean {
  const target = normalize(dialect)
  if (!target) return true
  return word.senses.some(
    (sense) =>
      normalize(sense.region_code) === target ||
      normalize(sense.region_name) === target,
  )
}

function primarySense(word: WordDetail) {
  return word.senses.find((sense) => sense.is_primary) ?? word.senses[0]
}

function resolveRegionByCode(code: string): Region {
  const normalized = code.trim().toUpperCase()
  const match = mockRegions.find((r) => r.code.toUpperCase() === normalized)
  if (!match) {
    throw new Error(`Invalid region code: ${code}`)
  }
  return clone(match)
}

function nextWordId(words: WordDetail[]): number {
  return words.reduce((max, w) => Math.max(max, w.id_word), 100) + 1
}

function nextSenseId(words: WordDetail[], proposals: SenseQuorumDetail[]): number {
  let maxId = 200
  for (const w of words) {
    for (const s of w.senses) {
      maxId = Math.max(maxId, s.id_sense)
    }
  }
  for (const p of proposals) {
    maxId = Math.max(maxId, p.proposal.id_sense)
  }
  return maxId + 1
}

function nextExampleId(words: WordDetail[], proposals: SenseQuorumDetail[]): number {
  let maxId = 300
  for (const w of words) {
    for (const s of w.senses) {
      for (const e of s.examples) {
        maxId = Math.max(maxId, e.id_example)
      }
    }
  }
  for (const p of proposals) {
    for (const e of p.examples) {
      maxId = Math.max(maxId, e.id_example)
    }
  }
  return maxId + 1
}

class MockDictionaryAPI implements IDictionaryAPI {
  async getWordOfTheDay(dialect = ""): Promise<WordDetail | null> {
    await delay()
    const words = readWordsStorage()
    const pool = words.filter((word) => matchesDialect(word, dialect))
    const candidates = pool.length > 0 ? pool : words
    if (candidates.length === 0) return null
    const dayIndex = Math.floor(Date.now() / 86_400_000) % candidates.length
    return clone(candidates[dayIndex])
  }

  async searchWords(query: string, dialect = "", limit = 20): Promise<WordSearchResult[]> {
    await delay()
    const needle = normalize(query)
    if (!needle) return []

    const results: WordSearchResult[] = []
    for (const word of readWordsStorage()) {
      if (!matchesDialect(word, dialect)) continue
      const lemma = normalize(word.lemma)
      const definitionHit = word.senses.some((sense) =>
        normalize(sense.short_definition).includes(needle),
      )
      if (!lemma.includes(needle) && !definitionHit) continue

      const sense = primarySense(word)
      let similarity = 0.4
      if (lemma === needle) similarity = 1
      else if (lemma.startsWith(needle)) similarity = 0.8
      else if (lemma.includes(needle)) similarity = 0.6

      results.push(
        new WordSearchResult({
          id_word: word.id_word,
          lemma: word.lemma,
          part_of_speech: word.part_of_speech,
          region_name: sense?.region_name ?? "",
          short_definition: sense?.short_definition ?? "",
          flag_emoji: "",
          country_code: sense?.country_code ?? "",
          similarity,
        }),
      )
    }

    results.sort((a, b) => b.similarity - a.similarity || a.lemma.localeCompare(b.lemma))
    return results.slice(0, limit)
  }

  async getWordById(id: number): Promise<WordDetail | null> {
    await delay()
    const word = readWordsStorage().find((candidate) => candidate.id_word === id)
    if (!word) return null
    const senseConcepts = readSenseConceptsStorage()
    const hydrated = clone(word)
    hydrated.senses = (hydrated.senses ?? []).map((s) => ({
      ...s,
      concept_ids: senseConcepts[String(s.id_sense)] ?? s.concept_ids ?? [],
    }))
    return hydrated
  }

  async listRegions(): Promise<Region[]> {
    await delay()
    return clone(mockRegions)
  }

  async createWord(req: CreateWordProposalRequest): Promise<WordDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const lemma = req.lemma.trim()
    const pos = req.part_of_speech.trim()
    if (!lemma || !pos) {
      throw new Error("Lemma and part of speech are required.")
    }

    const words = readWordsStorage()
    const proposals = readProposalsStorage()
    const norm = normalize(lemma)
    let word = words.find(
      (candidate) =>
        normalize(candidate.lemma) === norm &&
        candidate.part_of_speech.toLowerCase() === pos.toLowerCase(),
    )

    const now = new Date().toISOString()
    if (!word) {
      const originRegion = req.origin_region_code
        ? resolveRegionByCode(req.origin_region_code)
        : null
      word = new WordDetail({
        id_word: nextWordId(words),
        lemma,
        normalized_lemma: norm,
        part_of_speech: pos,
        gender: req.gender || WordGender.GenderNeutral,
        etymology: req.etymology ?? null,
        friendly_blurb: req.friendly_blurb ?? null,
        image_url: req.image_url ?? null,
        origin_region: originRegion,
        senses: [],
        heteronyms: [],
        created_at: now,
        updated_at: now,
      })
      words.push(word)
      writeWordsStorage(words)
    }

    await this.createSenseInternal(user, word.id_word, req.initial_sense, words, proposals)
    const updated = words.find((w) => w.id_word === word!.id_word)!
    return clone(updated)
  }

  async updateWord(id: number, req: UpdateWordRequest): Promise<WordDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const words = readWordsStorage()
    const idx = words.findIndex((candidate) => candidate.id_word === id)
    if (idx === -1) {
      throw new Error("Word not found.")
    }

    const existing = words[idx]
    const lemma = req.lemma.trim() || existing.lemma
    let originRegion = existing.origin_region
    if (req.origin_region_code) {
      originRegion = resolveRegionByCode(req.origin_region_code)
    } else if (req.origin_region_code === null) {
      originRegion = null
    }

    const updated = new WordDetail({
      ...existing,
      lemma,
      normalized_lemma: normalize(lemma),
      part_of_speech: req.part_of_speech.trim() || existing.part_of_speech,
      gender: req.gender || existing.gender,
      etymology: req.etymology !== undefined ? req.etymology : existing.etymology,
      friendly_blurb:
        req.friendly_blurb !== undefined ? req.friendly_blurb : existing.friendly_blurb,
      image_url: req.image_url !== undefined ? req.image_url : existing.image_url,
      origin_region: originRegion,
      updated_at: new Date().toISOString(),
    })
    words[idx] = updated
    writeWordsStorage(words)
    return clone(updated)
  }

  private createSenseInternal(
    user: UserProfile,
    wordId: number,
    req: CreateSenseRequest,
    words: WordDetail[],
    proposals: SenseQuorumDetail[],
  ): Promise<SenseDetail> {
    const word = words.find((w) => w.id_word === wordId)
    if (!word) {
      return Promise.reject(new Error("Word not found."))
    }
    const region = resolveRegionByCode(req.region_code)
    const senseId = nextSenseId(words, proposals)
    let exId = nextExampleId(words, proposals)
    const examples = (req.examples ?? []).map(
      (ex) =>
        new Example({
          id_example: exId++,
          id_sense: senseId,
          sentence: ex.sentence.trim(),
          source: ex.source ?? null,
        }),
    )

    let state = "DRAFT"
    if (req.submit_for_review) {
      state = user.role === AccountRole.RoleAdmin ? "APPROVED" : "PROPOSED"
    }
    const sense = new SenseDetail({
      id_sense: senseId,
      id_word: wordId,
      region_code: region.code,
      region_name: region.name,
      country_code: region.country_code ?? "",
      flag_emoji: "",
      short_definition: req.short_definition.trim(),
      definition: req.definition.trim(),
      is_primary: req.is_primary,
      is_taboo_or_vulgar: req.is_taboo_or_vulgar,
      cultural_note: req.cultural_note ?? null,
      image_url: req.image_url ?? null,
      cefr_level: req.cefr_level || "B1",
      usage_frequency: req.usage_frequency || "COMMON",
      state,
      examples,
    })

    word.senses.push(sense)
    word.updated_at = new Date().toISOString()
    writeWordsStorage(words)

    if (req.concept_ids && req.concept_ids.length > 0) {
      const senseConcepts = readSenseConceptsStorage()
      senseConcepts[String(senseId)] = Array.from(new Set(req.concept_ids))
      writeSenseConceptsStorage(senseConcepts)
    }

    proposals.unshift(
      new SenseQuorumDetail({
        proposal: new SenseQuorumItem({
          id_sense: senseId,
          id_word: wordId,
          lemma: word.lemma,
          part_of_speech: word.part_of_speech,
          region_code: region.code,
          region_name: region.name,
          flag_emoji: "",
          short_definition: sense.short_definition,
          definition: sense.definition,
          cultural_note: sense.cultural_note,
          image_url: sense.image_url,
          cefr_level: sense.cefr_level,
          usage_frequency: sense.usage_frequency,
          is_taboo_or_vulgar: sense.is_taboo_or_vulgar,
          state,
          author_id: user.id_user,
          author_user_name: user.user_name,
          author_full_name: user.name,
          approvals_count: 0,
          required_quorum: 3,
          created_at: new Date().toISOString(),
        }),
        examples: clone(examples),
        votes: [],
      }),
    )
    writeProposalsStorage(proposals)

    if (req.concept_ids && req.concept_ids.length > 0) {
      const uniqueConceptIds = Array.from(new Set(req.concept_ids))
      const map = readSenseConceptsStorage()
      map[String(senseId)] = uniqueConceptIds
      writeSenseConceptsStorage(map)

      const concepts = readConceptsStorage()
      let conceptsChanged = false
      for (const cid of uniqueConceptIds) {
        const concept = concepts.find((c) => c.id_concept === cid)
        if (concept) {
          concept.linked_senses_count += 1
          conceptsChanged = true
        }
      }
      if (conceptsChanged) {
        writeConceptsStorage(concepts)
      }
      sense.concept_ids = uniqueConceptIds
    }

    return Promise.resolve(clone(sense))
  }

  async createSense(wordId: number, req: CreateSenseRequest): Promise<SenseDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)
    return this.createSenseInternal(
      user,
      wordId,
      req,
      readWordsStorage(),
      readProposalsStorage(),
    )
  }

  async updateSense(senseId: number, req: UpdateSenseRequest): Promise<SenseDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const words = readWordsStorage()
    const proposals = readProposalsStorage()
    const propIdx = proposals.findIndex((p) => p.proposal.id_sense === senseId)

    if (propIdx !== -1) {
      const prop = proposals[propIdx].proposal
      if (prop.state === "DRAFT") {
        if (prop.author_id !== user.id_user) {
          throw new Error("Forbidden: drafts are strictly private to their author.")
        }
      } else if (user.role !== AccountRole.RoleAdmin) {
        throw new Error(
          "Forbidden: only administrators can update non-draft sense proposals.",
        )
      }
    }

    const region = resolveRegionByCode(req.region_code)
    let updatedSense: SenseDetail | null = null

    for (const word of words) {
      const sIdx = word.senses.findIndex((s) => s.id_sense === senseId)
      if (sIdx !== -1) {
        const existing = word.senses[sIdx]
        updatedSense = new SenseDetail({
          ...existing,
          region_code: region.code,
          region_name: region.name,
          country_code: region.country_code ?? "",
          flag_emoji: "",
          short_definition: req.short_definition.trim(),
          definition: req.definition.trim(),
          is_primary: req.is_primary,
          is_taboo_or_vulgar: req.is_taboo_or_vulgar,
          cultural_note: req.cultural_note ?? null,
          image_url: req.image_url ?? null,
          cefr_level: req.cefr_level || existing.cefr_level,
          usage_frequency: req.usage_frequency || existing.usage_frequency,
        })
        word.senses[sIdx] = updatedSense
        word.updated_at = new Date().toISOString()
        writeWordsStorage(words)
        break
      }
    }

    if (propIdx !== -1) {
      const existingProp = proposals[propIdx]
      existingProp.proposal = new SenseQuorumItem({
        ...existingProp.proposal,
        region_code: region.code,
        region_name: region.name,
        short_definition: req.short_definition.trim(),
        definition: req.definition.trim(),
        is_taboo_or_vulgar: req.is_taboo_or_vulgar,
        cultural_note: req.cultural_note ?? null,
        image_url: req.image_url ?? null,
        cefr_level: req.cefr_level || existingProp.proposal.cefr_level,
        usage_frequency: req.usage_frequency || existingProp.proposal.usage_frequency,
      })
      writeProposalsStorage(proposals)
      updatedSense ??= new SenseDetail({
        id_sense: existingProp.proposal.id_sense,
        id_word: existingProp.proposal.id_word,
        region_code: region.code,
        region_name: region.name,
        country_code: region.country_code ?? "",
        flag_emoji: "",
        short_definition: existingProp.proposal.short_definition,
        definition: existingProp.proposal.definition,
        is_primary: req.is_primary,
        is_taboo_or_vulgar: existingProp.proposal.is_taboo_or_vulgar,
        cultural_note: existingProp.proposal.cultural_note,
        image_url: existingProp.proposal.image_url,
        cefr_level: existingProp.proposal.cefr_level,
        usage_frequency: existingProp.proposal.usage_frequency,
        state: existingProp.proposal.state,
        examples: clone(existingProp.examples),
      })
    }

    if (!updatedSense) {
      throw new Error("Sense not found.")
    }
    return clone(updatedSense)
  }

  async deleteSense(senseId: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const proposals = readProposalsStorage()
    const propIdx = proposals.findIndex((p) => p.proposal.id_sense === senseId)
    if (user.role !== AccountRole.RoleAdmin && propIdx !== -1) {
      const prop = proposals[propIdx].proposal
      if (prop.author_id !== user.id_user || prop.state !== "DRAFT") {
        throw new Error(
          "Forbidden: editors can only delete their own DRAFT sense proposals.",
        )
      }
    }

    let found = false
    const words = readWordsStorage()
    for (const word of words) {
      const idx = word.senses.findIndex((s) => s.id_sense === senseId)
      if (idx !== -1) {
        word.senses.splice(idx, 1)
        found = true
        break
      }
    }
    if (found) writeWordsStorage(words)

    if (propIdx !== -1) {
      proposals.splice(propIdx, 1)
      writeProposalsStorage(proposals)
      found = true
    }

    if (!found) {
      throw new Error("Sense not found.")
    }
  }

  async createExample(senseId: number, req: CreateExampleInput): Promise<Example> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)
    if (req.sentence.trim().length < 5) {
      throw new Error("Example sentence must be at least 5 characters.")
    }

    const words = readWordsStorage()
    const proposals = readProposalsStorage()
    const ex = new Example({
      id_example: nextExampleId(words, proposals),
      id_sense: senseId,
      sentence: req.sentence.trim(),
      source: req.source ?? null,
    })

    let attached = false
    for (const word of words) {
      const sense = word.senses.find((s) => s.id_sense === senseId)
      if (sense) {
        sense.examples.push(ex)
        writeWordsStorage(words)
        attached = true
        break
      }
    }
    const proposal = proposals.find((p) => p.proposal.id_sense === senseId)
    if (proposal) {
      proposal.examples.push(ex)
      writeProposalsStorage(proposals)
      attached = true
    }
    if (!attached) {
      throw new Error("Sense not found.")
    }
    return clone(ex)
  }

  async updateExample(exampleId: number, req: CreateExampleInput): Promise<Example> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)
    if (req.sentence.trim().length < 5) {
      throw new Error("Example sentence must be at least 5 characters.")
    }

    let updated: Example | null = null
    const words = readWordsStorage()
    for (const word of words) {
      for (const sense of word.senses) {
        const ex = sense.examples.find((e) => e.id_example === exampleId)
        if (ex) {
          ex.sentence = req.sentence.trim()
          ex.source = req.source ?? null
          updated = ex
          writeWordsStorage(words)
          break
        }
      }
    }
    const proposals = readProposalsStorage()
    for (const p of proposals) {
      const ex = p.examples.find((e) => e.id_example === exampleId)
      if (ex) {
        ex.sentence = req.sentence.trim()
        ex.source = req.source ?? null
        updated = ex
        writeProposalsStorage(proposals)
        break
      }
    }
    if (!updated) {
      throw new Error("Example not found.")
    }
    return clone(updated)
  }

  async deleteExample(exampleId: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    let removed = false
    const words = readWordsStorage()
    for (const word of words) {
      for (const sense of word.senses) {
        const idx = sense.examples.findIndex((e) => e.id_example === exampleId)
        if (idx !== -1) {
          sense.examples.splice(idx, 1)
          writeWordsStorage(words)
          removed = true
          break
        }
      }
    }
    const proposals = readProposalsStorage()
    for (const p of proposals) {
      const idx = p.examples.findIndex((e) => e.id_example === exampleId)
      if (idx !== -1) {
        p.examples.splice(idx, 1)
        writeProposalsStorage(proposals)
        removed = true
        break
      }
    }
    if (!removed) {
      throw new Error("Example not found.")
    }
  }

  async listConcepts(q = ""): Promise<SemanticConcept[]> {
    await delay()
    const needle = normalize(q)
    const concepts = readConceptsStorage()
    if (!needle) return clone(concepts)
    return clone(
      concepts.filter(
        (c) =>
          normalize(c.concept_key).includes(needle) ||
          normalize(c.universal_description).includes(needle),
      ),
    )
  }

  async createConcept(req: CreateConceptRequest): Promise<SemanticConcept> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const key = req.concept_key.trim().toLowerCase()
    const desc = req.universal_description.trim()
    if (!key || !desc) {
      throw new Error("Concept key and universal description are required.")
    }

    const concepts = readConceptsStorage()
    if (concepts.some((c) => c.concept_key.toLowerCase() === key)) {
      throw new Error("A semantic concept with this key already exists.")
    }

    const nextId = concepts.reduce((max, c) => Math.max(max, c.id_concept), 0) + 1
    const created = new SemanticConcept({
      id_concept: nextId,
      concept_key: key,
      universal_description: desc,
      linked_senses_count: 0,
    })
    concepts.push(created)
    writeConceptsStorage(concepts)
    return clone(created)
  }

  async linkSenseToConcept(senseId: number, conceptId: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const concepts = readConceptsStorage()
    const concept = concepts.find((c) => c.id_concept === conceptId)
    if (!concept) {
      throw new Error("Semantic concept not found.")
    }

    const map = readSenseConceptsStorage()
    const key = String(senseId)
    const existing = map[key] ?? []
    if (!existing.includes(conceptId)) {
      map[key] = [...existing, conceptId]
      writeSenseConceptsStorage(map)
      concept.linked_senses_count += 1
      writeConceptsStorage(concepts)
    }
  }

  async unlinkSenseFromConcept(senseId: number, conceptId: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const map = readSenseConceptsStorage()
    const key = String(senseId)
    const existing = map[key] ?? []
    if (existing.includes(conceptId)) {
      map[key] = existing.filter((id) => id !== conceptId)
      writeSenseConceptsStorage(map)

      const concepts = readConceptsStorage()
      const concept = concepts.find((c) => c.id_concept === conceptId)
      if (concept && concept.linked_senses_count > 0) {
        concept.linked_senses_count -= 1
        writeConceptsStorage(concepts)
      }
    }
  }
}

class MockStudioAPI implements IStudioAPI {
  private canAccessPrivate(ownerId: string, viewer: UserProfile | null): boolean {
    if (!viewer) return false
    return viewer.id_user === ownerId || viewer.role === AccountRole.RoleAdmin
  }

  private assertCanModify(ownerId: string, user: UserProfile, resourceLabel: string): void {
    if (ownerId !== user.id_user && user.role !== AccountRole.RoleAdmin) {
      throw new Error(
        `Forbidden (RN03): only the owner or an administrator can modify this ${resourceLabel}.`,
      )
    }
  }

  async listCollections(featured = false): Promise<Collection[]> {
    await delay()
    const collections = readCollectionsStorage()
    return clone(
      collections.filter(
        (collection) => collection.is_public && (!featured || collection.is_featured),
      ),
    )
  }

  async listStudioCollections(): Promise<Collection[]> {
    await delay()
    const user = requireActiveSession()
    const collections = readCollectionsStorage()
    const savedMap = readSavedIdMap(
      MOCK_SAVED_COLLECTIONS_KEY,
      mockInitialSavedCollectionIdsByUser,
    )
    const savedSet = new Set(savedMap[user.id_user] ?? [])

    return clone(
      collections.filter(
        (collection) =>
          collection.id_user === user.id_user || savedSet.has(collection.id_collection),
      ),
    )
  }

  async getCollection(id: number): Promise<Collection | null> {
    await delay()
    const collections = readCollectionsStorage()
    const collection = collections.find((candidate) => candidate.id_collection === id)
    if (!collection) return null

    const viewer = readStorage()
    if (!collection.is_public && !this.canAccessPrivate(collection.id_user, viewer)) {
      throw new Error("Forbidden (RN04): you do not have access to this private collection.")
    }
    return clone(collection)
  }

  async createCollection(req: CreateCollectionRequest): Promise<Collection> {
    await delay()
    const user = requireActiveSession()
    const title = req.title.trim()
    if (title.length < 3 || title.length > 150) {
      throw new Error("Collection title must be between 3 and 150 characters.")
    }

    const canCurate =
      user.role === AccountRole.RoleEditor || user.role === AccountRole.RoleAdmin
    const isOfficial = canCurate ? Boolean(req.is_official) : false
    const isFeatured = canCurate ? Boolean(req.is_featured) : false

    const allDecks = readDecksStorage()
    const selectedDecks: Deck[] = []
    for (const deckId of req.deck_ids ?? []) {
      const match = allDecks.find((candidate) => candidate.id_deck === deckId)
      if (match) selectedDecks.push(clone(match))
    }

    const collections = readCollectionsStorage()
    const nextId =
      collections.reduce((max, item) => Math.max(max, item.id_collection), 0) + 1
    const now = new Date().toISOString()

    const created = new Collection({
      id_collection: nextId,
      id_user: user.id_user,
      title,
      description: req.description ?? null,
      is_public: Boolean(req.is_public),
      is_featured: isFeatured,
      is_official: isOfficial,
      region_names: computeCollectionRegionNames(selectedDecks),
      decks: selectedDecks,
      created_at: now,
      updated_at: now,
    })

    collections.push(created)
    writeCollectionsStorage(collections)
    return clone(created)
  }

  async updateCollection(id: number, req: UpdateCollectionRequest): Promise<Collection> {
    await delay()
    const user = requireActiveSession()
    const collections = readCollectionsStorage()
    const idx = collections.findIndex((candidate) => candidate.id_collection === id)
    if (idx === -1) {
      throw new Error("Collection not found.")
    }

    const existing = collections[idx]
    this.assertCanModify(existing.id_user, user, "collection")

    const title = req.title.trim()
    if (title.length < 3 || title.length > 150) {
      throw new Error("Collection title must be between 3 and 150 characters.")
    }

    const canCurate =
      user.role === AccountRole.RoleEditor || user.role === AccountRole.RoleAdmin
    const isOfficial = canCurate ? Boolean(req.is_official) : false
    const isFeatured = canCurate ? Boolean(req.is_featured) : false

    let nextDecks = existing.decks ?? []
    if (req.deck_ids !== undefined) {
      const allDecks = readDecksStorage()
      nextDecks = []
      for (const deckId of req.deck_ids) {
        const match = allDecks.find((candidate) => candidate.id_deck === deckId)
        if (match) nextDecks.push(clone(match))
      }
    }

    const updated = new Collection({
      ...existing,
      title,
      description: req.description ?? null,
      is_public: Boolean(req.is_public),
      is_featured: isFeatured,
      is_official: isOfficial,
      decks: nextDecks,
      region_names: computeCollectionRegionNames(nextDecks),
      updated_at: new Date().toISOString(),
    })

    collections[idx] = updated
    writeCollectionsStorage(collections)
    return clone(updated)
  }

  async deleteCollection(id: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const collections = readCollectionsStorage()
    const idx = collections.findIndex((candidate) => candidate.id_collection === id)
    if (idx === -1) {
      throw new Error("Collection not found.")
    }
    this.assertCanModify(collections[idx].id_user, user, "collection")

    collections.splice(idx, 1)
    writeCollectionsStorage(collections)

    const savedMap = readSavedIdMap(
      MOCK_SAVED_COLLECTIONS_KEY,
      mockInitialSavedCollectionIdsByUser,
    )
    for (const [ownerKey, ids] of Object.entries(savedMap)) {
      savedMap[ownerKey] = ids.filter((savedId) => savedId !== id)
    }
    writeSavedIdMap(MOCK_SAVED_COLLECTIONS_KEY, savedMap)
  }

  async saveCollection(id: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const collections = readCollectionsStorage()
    const collection = collections.find((candidate) => candidate.id_collection === id)
    if (!collection) {
      throw new Error("Collection not found.")
    }
    if (!collection.is_public && !this.canAccessPrivate(collection.id_user, user)) {
      throw new Error("Forbidden (RN04): you cannot save someone else's private collection.")
    }

    const savedMap = readSavedIdMap(
      MOCK_SAVED_COLLECTIONS_KEY,
      mockInitialSavedCollectionIdsByUser,
    )
    const current = new Set(savedMap[user.id_user] ?? [])
    current.add(id)
    savedMap[user.id_user] = Array.from(current)
    writeSavedIdMap(MOCK_SAVED_COLLECTIONS_KEY, savedMap)
  }

  async unsaveCollection(id: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const savedMap = readSavedIdMap(
      MOCK_SAVED_COLLECTIONS_KEY,
      mockInitialSavedCollectionIdsByUser,
    )
    savedMap[user.id_user] = (savedMap[user.id_user] ?? []).filter((savedId) => savedId !== id)
    writeSavedIdMap(MOCK_SAVED_COLLECTIONS_KEY, savedMap)
  }

  async listDecks(q?: string, officialOnly?: boolean): Promise<Deck[]> {
    await delay()
    const needle = normalize(q ?? "")
    const decks = readDecksStorage()
    return clone(
      decks.filter(
        (deck) =>
          deck.is_public &&
          (!officialOnly || deck.is_official) &&
          (!needle || normalize(`${deck.title} ${deck.description ?? ""}`).includes(needle)),
      ),
    )
  }

  async listStudioDecks(): Promise<StudioDeckSummary[]> {
    await delay()
    const user = requireActiveSession()
    const decks = readDecksStorage()
    const savedMap = readSavedIdMap(MOCK_SAVED_DECKS_KEY, mockInitialSavedDeckIdsByUser)
    const savedSet = new Set(savedMap[user.id_user] ?? [])

    const userMasteryList = readMasteryStorage()[user.id_user] ?? []
    const masteryBySense = new Map(userMasteryList.map((m) => [m.id_sense, m]))
    const nowMs = Date.now()

    return decks
      .filter((deck) => deck.id_user === user.id_user || savedSet.has(deck.id_deck))
      .map((deck) => {
        const items = deck.items ?? []
        let dueCardsToday = 0
        let retentionSum = 0
        let reviewedCount = 0

        for (const item of items) {
          const m = masteryBySense.get(item.id_sense)
          if (!m) {
            dueCardsToday += 1
          } else {
            if (Date.parse(m.next_review_at) <= nowMs) {
              dueCardsToday += 1
            }
            retentionSum += m.mastery_percentage
            reviewedCount += 1
          }
        }

        const retentionPercent =
          reviewedCount > 0 ? Math.round((retentionSum / reviewedCount) * 10) / 10 : 0

        return new StudioDeckSummary({
          ...clone(deck),
          owner_user_name: resolveOwnerUserName(deck.id_user),
          is_saved_from_community: deck.id_user !== user.id_user,
          due_cards_today: dueCardsToday,
          retention_percent: retentionPercent,
        })
      })
  }

  async getDeck(id: number): Promise<Deck | null> {
    await delay()
    const decks = readDecksStorage()
    const deck = decks.find((candidate) => candidate.id_deck === id)
    if (!deck) return null

    const viewer = readStorage()
    if (!deck.is_public && !this.canAccessPrivate(deck.id_user, viewer)) {
      throw new Error("Forbidden (RN04): you do not have access to this private deck.")
    }
    return clone(deck)
  }

  async createDeck(req: CreateDeckRequest): Promise<Deck> {
    await delay()
    const user = requireActiveSession()
    const title = req.title.trim()
    if (title.length < 3 || title.length > 150) {
      throw new Error("Deck title must be between 3 and 150 characters.")
    }

    const canCurate =
      user.role === AccountRole.RoleEditor || user.role === AccountRole.RoleAdmin
    const isOfficial = canCurate ? Boolean(req.is_official) : false

    const decks = readDecksStorage()
    const nextId = decks.reduce((max, item) => Math.max(max, item.id_deck), 0) + 1
    const now = new Date().toISOString()

    const seenSenseIds = new Set<number>()
    const items: DeckItem[] = []
    for (const senseId of req.sense_ids ?? []) {
      if (senseId <= 0 || seenSenseIds.has(senseId)) continue
      seenSenseIds.add(senseId)
      items.push(
        new DeckItem({
          id_deck: nextId,
          id_sense: senseId,
          sort_order: items.length + 1,
          sense: findSenseById(senseId),
        }),
      )
    }

    const created = new Deck({
      id_deck: nextId,
      id_user: user.id_user,
      title,
      description: req.description ?? null,
      is_public: Boolean(req.is_public),
      is_official: isOfficial,
      item_count: items.length,
      region_names: computeDeckRegionNames(items),
      items,
      created_at: now,
      updated_at: now,
    })

    decks.push(created)
    writeDecksStorage(decks)
    return clone(created)
  }

  async updateDeck(id: number, req: UpdateDeckRequest): Promise<Deck> {
    await delay()
    const user = requireActiveSession()
    const decks = readDecksStorage()
    const idx = decks.findIndex((candidate) => candidate.id_deck === id)
    if (idx === -1) {
      throw new Error("Deck not found.")
    }

    const existing = decks[idx]
    this.assertCanModify(existing.id_user, user, "deck")

    const title = req.title.trim()
    if (title.length < 3 || title.length > 150) {
      throw new Error("Deck title must be between 3 and 150 characters.")
    }

    const canCurate =
      user.role === AccountRole.RoleEditor || user.role === AccountRole.RoleAdmin
    const isOfficial = canCurate ? Boolean(req.is_official) : false

    const regionNames =
      existing.items && existing.items.length > 0
        ? computeDeckRegionNames(existing.items)
        : clone(existing.region_names)

    const updated = new Deck({
      ...existing,
      title,
      description: req.description ?? null,
      is_public: Boolean(req.is_public),
      is_official: isOfficial,
      region_names: regionNames,
      updated_at: new Date().toISOString(),
    })

    decks[idx] = updated
    writeDecksStorage(decks)
    this.syncDeckInsideCollections(updated)
    return clone(updated)
  }

  async deleteDeck(id: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const decks = readDecksStorage()
    const idx = decks.findIndex((candidate) => candidate.id_deck === id)
    if (idx === -1) {
      throw new Error("Deck not found.")
    }
    this.assertCanModify(decks[idx].id_user, user, "deck")

    decks.splice(idx, 1)
    writeDecksStorage(decks)

    const savedMap = readSavedIdMap(MOCK_SAVED_DECKS_KEY, mockInitialSavedDeckIdsByUser)
    for (const [ownerKey, ids] of Object.entries(savedMap)) {
      savedMap[ownerKey] = ids.filter((savedId) => savedId !== id)
    }
    writeSavedIdMap(MOCK_SAVED_DECKS_KEY, savedMap)

    const collections = readCollectionsStorage()
    let collectionsChanged = false
    for (const col of collections) {
      if (col.decks?.some((d) => d.id_deck === id)) {
        col.decks = col.decks.filter((d) => d.id_deck !== id)
        col.region_names = computeCollectionRegionNames(col.decks)
        collectionsChanged = true
      }
    }
    if (collectionsChanged) {
      writeCollectionsStorage(collections)
    }
  }

  async addDeckItem(deckId: number, req: AddDeckItemRequest): Promise<DeckItem> {
    await delay()
    const user = requireActiveSession()
    if (deckId <= 0 || req.id_sense <= 0) {
      throw new Error("Deck ID and sense ID are required.")
    }

    const decks = readDecksStorage()
    const idx = decks.findIndex((candidate) => candidate.id_deck === deckId)
    if (idx === -1) {
      throw new Error("Deck not found.")
    }

    const deck = decks[idx]
    this.assertCanModify(deck.id_user, user, "deck")

    const items = clone(deck.items ?? [])
    const existingItemIdx = items.findIndex((item) => item.id_sense === req.id_sense)
    const sortOrder = req.sort_order ?? items.length + 1

    let savedItem: DeckItem
    if (existingItemIdx !== -1) {
      items[existingItemIdx] = new DeckItem({
        ...items[existingItemIdx],
        sort_order: sortOrder,
      })
      savedItem = items[existingItemIdx]
    } else {
      savedItem = new DeckItem({
        id_deck: deckId,
        id_sense: req.id_sense,
        sort_order: sortOrder,
        sense: findSenseById(req.id_sense),
      })
      items.push(savedItem)
      deck.item_count += 1
    }

    items.sort((a, b) => a.sort_order - b.sort_order)
    deck.items = items
    deck.region_names = computeDeckRegionNames(items)
    deck.updated_at = new Date().toISOString()

    decks[idx] = deck
    writeDecksStorage(decks)
    this.syncDeckInsideCollections(deck)
    return clone(savedItem)
  }

  async removeDeckItem(deckId: number, senseId: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    if (deckId <= 0 || senseId <= 0) {
      throw new Error("Deck ID and sense ID are required.")
    }

    const decks = readDecksStorage()
    const idx = decks.findIndex((candidate) => candidate.id_deck === deckId)
    if (idx === -1) {
      throw new Error("Deck not found.")
    }

    const deck = decks[idx]
    this.assertCanModify(deck.id_user, user, "deck")

    const items = deck.items ?? []
    const nextItems = items.filter((item) => item.id_sense !== senseId)
    if (nextItems.length !== items.length) {
      deck.items = nextItems
      deck.item_count = Math.max(nextItems.length, deck.item_count - 1)
      deck.region_names = computeDeckRegionNames(nextItems)
      deck.updated_at = new Date().toISOString()

      decks[idx] = deck
      writeDecksStorage(decks)
      this.syncDeckInsideCollections(deck)
    }
  }

  async saveDeck(id: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const decks = readDecksStorage()
    const deck = decks.find((candidate) => candidate.id_deck === id)
    if (!deck) {
      throw new Error("Deck not found.")
    }
    if (!deck.is_public && !this.canAccessPrivate(deck.id_user, user)) {
      throw new Error("Forbidden (RN04): you cannot save someone else's private deck.")
    }

    const savedMap = readSavedIdMap(MOCK_SAVED_DECKS_KEY, mockInitialSavedDeckIdsByUser)
    const current = new Set(savedMap[user.id_user] ?? [])
    current.add(id)
    savedMap[user.id_user] = Array.from(current)
    writeSavedIdMap(MOCK_SAVED_DECKS_KEY, savedMap)
  }

  async unsaveDeck(id: number): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const savedMap = readSavedIdMap(MOCK_SAVED_DECKS_KEY, mockInitialSavedDeckIdsByUser)
    savedMap[user.id_user] = (savedMap[user.id_user] ?? []).filter((savedId) => savedId !== id)
    writeSavedIdMap(MOCK_SAVED_DECKS_KEY, savedMap)
  }

  async searchDecks(query: string, limit = 20): Promise<DeckSearchResult[]> {
    await delay()
    const needle = normalize(query)
    if (!needle) return []

    const decks = readDecksStorage()
    return decks
      .filter(
        (deck) =>
          deck.is_public &&
          normalize(`${deck.title} ${deck.description ?? ""} ${deck.region_names.join(" ")}`).includes(
            needle,
          ),
      )
      .slice(0, limit)
      .map(
        (deck) =>
          new DeckSearchResult({
            id_deck: deck.id_deck,
            title: deck.title,
            description: deck.description ?? null,
            region_name: deck.region_names[0] ?? "",
            owner_user_name: resolveOwnerUserName(deck.id_user),
            item_count: deck.item_count,
            is_official: deck.is_official,
          }),
      )
  }

  async searchCollections(query: string, limit = 20): Promise<CollectionSearchResult[]> {
    await delay()
    const needle = normalize(query)
    if (!needle) return []

    const collections = readCollectionsStorage()
    return collections
      .filter(
        (collection) =>
          collection.is_public &&
          normalize(`${collection.title} ${collection.description ?? ""}`).includes(needle),
      )
      .slice(0, limit)
      .map((collection) => {
        const colDecks = collection.decks ?? []
        const itemCount = colDecks.reduce((sum, d) => sum + d.item_count, 0)
        return new CollectionSearchResult({
          id_collection: collection.id_collection,
          title: collection.title,
          description: collection.description ?? null,
          owner_user_name: resolveOwnerUserName(collection.id_user),
          deck_count: colDecks.length,
          item_count: itemCount,
          is_official: collection.is_official,
          is_featured: collection.is_featured,
        })
      })
  }

  private syncDeckInsideCollections(updatedDeck: Deck): void {
    const collections = readCollectionsStorage()
    let changed = false
    for (const col of collections) {
      if (!col.decks?.some((d) => d.id_deck === updatedDeck.id_deck)) continue
      col.decks = col.decks.map((d) =>
        d.id_deck === updatedDeck.id_deck ? clone(updatedDeck) : d,
      )
      col.region_names = computeCollectionRegionNames(col.decks)
      changed = true
    }
    if (changed) {
      writeCollectionsStorage(collections)
    }
  }
}

function resolveDeckCandidateSenseIds(
  deckId: number,
  user: UserProfile,
): { deckTitle: string; senseIds: number[] } {
  const decks = readDecksStorage()
  const deck = decks.find((candidate) => candidate.id_deck === deckId)
  if (!deck) {
    throw new Error("Deck not found.")
  }
  if (
    !deck.is_public &&
    deck.id_user !== user.id_user &&
    user.role !== AccountRole.RoleAdmin
  ) {
    throw new Error("Forbidden (RN04): you do not have access to this private deck.")
  }
  return {
    deckTitle: deck.title,
    senseIds: (deck.items ?? []).map((item) => item.id_sense),
  }
}

function buildGlobalDistractorPools(words: WordDetail[]): {
  globalPool: MockDistractorCandidate[]
  visualPool: string[]
} {
  const globalPool: MockDistractorCandidate[] = []
  const visualPoolSet = new Set<string>()
  for (const w of words) {
    for (const s of w.senses) {
      if (s.state !== "APPROVED") continue
      const img = (s.image_url ?? w.image_url ?? "").trim()
      if (img) visualPoolSet.add(img)
      globalPool.push({
        id_sense: s.id_sense,
        id_word: w.id_word,
        lemma: w.lemma,
        region_code: s.region_code,
        region_name: s.region_name,
        short_definition: s.short_definition,
        image_url: img,
      })
    }
  }
  return { globalPool, visualPool: Array.from(visualPoolSet) }
}

function awardBadgeAndLedgerEntry(
  userId: string,
  slug: string,
  newProg: number,
  inc: number,
  nowIso: string,
  userLedger: XPTransactionItem[],
  newlyUnlocked: AchievementStatus[],
): number {
  const { badge, bonusXP } = recordMockAchievementProgress(userId, slug, newProg, inc, nowIso)
  if (!badge) return 0
  userLedger.unshift(
    new XPTransactionItem({
      id_transaction: crypto.randomUUID(),
      amount_xp: bonusXP,
      reason: "ACHIEVEMENT_UNLOCKED",
      metadata_id: badge.code,
      created_at: nowIso,
    }),
  )
  newlyUnlocked.push(badge)
  return bonusXP
}

function applyRoundItemResult(
  round: MockStudyRoundRecord,
  item: MockStudyRoundItemRecord,
  isCorrect: boolean,
  req: SubmitRoundAnswerRequest,
  xpAwarded: number,
): void {
  if (!req.is_redemption) {
    item.is_answered = true
    item.answered_correctly = isCorrect
    item.used_hint = req.used_hint
    item.time_spent_ms = Math.max(0, req.time_spent_ms)
    item.xp_awarded += xpAwarded
    if (isCorrect) {
      round.correct_first_try += 1
      round.current_chain += 1
      round.best_chain = Math.max(round.best_chain, round.current_chain)
    } else {
      round.current_chain = 0
    }
    return
  }
  item.xp_awarded += xpAwarded
  if (isCorrect) {
    item.was_redeemed = true
    round.redeemed_count += 1
  }
}

function collectMasteryRegionStats(
  userMastery: UserMastery[],
  words: WordDetail[],
): { masteredCount: number; distinctRegions: Set<string>; topRegionCount: number } {
  const distinctRegions = new Set<string>()
  const regionMasteredCounts = new Map<string, number>()
  let masteredCount = 0

  for (const m of userMastery) {
    const isMastered = m.progress_stage === MasteryStage.StageMastered
    if (isMastered) {
      masteredCount += 1
    }
    const sense = words.flatMap((w) => w.senses).find((cand) => cand.id_sense === m.id_sense)
    if (sense) {
      distinctRegions.add(sense.region_code)
      if (isMastered) {
        regionMasteredCounts.set(
          sense.region_code,
          (regionMasteredCounts.get(sense.region_code) ?? 0) + 1,
        )
      }
    }
  }

  const topRegionCount = Math.max(0, ...Array.from(regionMasteredCounts.values()))
  return { masteredCount, distinctRegions, topRegionCount }
}

interface EvaluateAnswerBadgesInput {
  userId: string
  round: MockStudyRoundRecord
  item: MockStudyRoundItemRecord
  req: SubmitRoundAnswerRequest
  isCorrect: boolean
  updatedMastery: UserMastery
  userMastery: UserMastery[]
  nowIso: string
  userLedger: XPTransactionItem[]
}

function evaluateAnswerBadges(
  input: EvaluateAnswerBadgesInput,
): { bonusXP: number; newlyUnlockedBadges: AchievementStatus[] } {
  const { userId, round, item, req, isCorrect, updatedMastery, userMastery, nowIso, userLedger } =
    input
  const newlyUnlockedBadges: AchievementStatus[] = []
  const award = (slug: string, newProg: number, inc: number): number =>
    awardBadgeAndLedgerEntry(userId, slug, newProg, inc, nowIso, userLedger, newlyUnlockedBadges)

  let bonusXP = award("primeros_pasos", 1, 0)
  if (!req.is_redemption && isCorrect) {
    if (round.current_chain >= 5) bonusXP += award("answer_chain_5", 0, 1)
    if (round.current_chain >= 10) bonusXP += award("answer_chain_10", 0, 1)
  }
  if (req.is_redemption && isCorrect) {
    bonusXP += award("redemption_arc", 0, 1)
  }
  if (item.modality === "REGIONAL_EQUIVALENT" && isCorrect) {
    bonusXP += award("dialect_bridge", 0, 1)
  }
  if (updatedMastery.progress_stage === MasteryStage.StageMastered) {
    const masteredItems = userMastery.filter(
      (m) => m.progress_stage === MasteryStage.StageMastered,
    )
    bonusXP += award("sense_mastered", masteredItems.length, 0)
    const { topRegionCount } = collectMasteryRegionStats(masteredItems, readWordsStorage())
    if (topRegionCount > 0) {
      bonusXP += award("chilango_master", topRegionCount, 0)
    }
  }
  return { bonusXP, newlyUnlockedBadges }
}

function computeRoundCompletionStats(round: MockStudyRoundRecord) {
  const totalQuestions = round.total_questions
  const correctFirstTry = round.correct_first_try
  const accuracyPercent =
    totalQuestions > 0 ? Math.round((correctFirstTry / totalQuestions) * 1000) / 10 : 0

  let itemXPSum = 0
  let timeSum = 0
  let answeredCount = 0
  for (const it of round.items) {
    itemXPSum += it.xp_awarded
    if (it.is_answered) {
      timeSum += it.time_spent_ms
      answeredCount += 1
    }
  }
  const avgTimeMs = answeredCount > 0 ? Math.round(timeSum / answeredCount) : 0
  const chainBonus = round.best_chain >= 5 ? round.best_chain * 5 : 0
  const completionBonus = 25

  return {
    totalQuestions,
    correctFirstTry,
    accuracyPercent,
    itemXPSum,
    avgTimeMs,
    chainBonus,
    completionBonus,
  }
}

function buildRoundXPBreakdown(
  itemXPSum: number,
  chainBonus: number,
  completionBonus: number,
  achievementBonusXP: number,
): RoundXPBreakdownItem[] {
  const xpBreakdown: RoundXPBreakdownItem[] = []
  if (itemXPSum > 0) {
    xpBreakdown.push(
      new RoundXPBreakdownItem({
        reason: "QUIZ_CORRECT",
        label: "Answers & Redemptions",
        amount_xp: itemXPSum,
      }),
    )
  }
  if (chainBonus > 0) {
    xpBreakdown.push(
      new RoundXPBreakdownItem({
        reason: "QUIZ_CORRECT",
        label: "Answer Chain Bonus",
        amount_xp: chainBonus,
      }),
    )
  }
  xpBreakdown.push(
    new RoundXPBreakdownItem({
      reason: "DECK_COMPLETED",
      label: "Round Completion Bonus",
      amount_xp: completionBonus,
    }),
  )
  if (achievementBonusXP > 0) {
    xpBreakdown.push(
      new RoundXPBreakdownItem({
        reason: "ACHIEVEMENT_UNLOCKED",
        label: "Achievement Milestones",
        amount_xp: achievementBonusXP,
      }),
    )
  }
  return xpBreakdown
}

function findWordAndSenseForItem(
  words: WordDetail[],
  senseId: number,
): { word: WordDetail; sense: SenseDetail } | null {
  for (const w of words) {
    const s = w.senses.find((cand) => cand.id_sense === senseId)
    if (s) {
      return { word: w, sense: s }
    }
  }
  return null
}

function buildRoundWordDeltas(
  roundItems: MockStudyRoundItemRecord[],
  words: WordDetail[],
  userMastery: UserMastery[],
): RoundWordDelta[] {
  const masteryBySense = new Map(userMastery.map((m) => [m.id_sense, m]))
  const wordDeltas: RoundWordDelta[] = []
  for (const it of roundItems) {
    const matched = findWordAndSenseForItem(words, it.id_sense)
    if (!matched) continue
    const um = masteryBySense.get(it.id_sense)
    wordDeltas.push(
      new RoundWordDelta({
        id_sense: it.id_sense,
        id_word: matched.word.id_word,
        lemma: matched.word.lemma,
        region_name: matched.sense.region_name,
        short_definition: matched.sense.short_definition,
        previous_stage: it.prev_stage,
        previous_mastery_percent: it.prev_mastery_percentage,
        updated_stage: um?.progress_stage ?? it.prev_stage,
        updated_mastery_percent: um?.mastery_percentage ?? it.prev_mastery_percentage,
        next_interval_days: um?.current_interval_days ?? 1,
        first_try_correct: it.answered_correctly,
        was_redeemed: it.was_redeemed,
        xp_awarded: it.xp_awarded,
      }),
    )
  }
  return wordDeltas
}

function awardRoundCompletionBadges(params: {
  userId: string
  currentStreak: number
  nowIso: string
  userLedger: XPTransactionItem[]
  completedRoundsCount: number
  totalQuestions: number
  correctFirstTry: number
  distinctRegionsCount: number
  masteredCount: number
  topRegionCount: number
}): { achievementBonusXP: number; roundAchievements: AchievementStatus[] } {
  let achievementBonusXP = 0
  const roundAchievements: AchievementStatus[] = []
  const evalCompleteBadge = (slug: string, newProg: number, inc: number) => {
    achievementBonusXP += awardBadgeAndLedgerEntry(
      params.userId,
      slug,
      newProg,
      inc,
      params.nowIso,
      params.userLedger,
      roundAchievements,
    )
  }

  evalCompleteBadge("primeros_pasos", 1, 0)
  evalCompleteBadge("deck_finisher", params.completedRoundsCount, 0)
  if (params.totalQuestions >= 5 && params.correctFirstTry === params.totalQuestions) {
    evalCompleteBadge("clean_sweep", 0, 1)
  }
  evalCompleteBadge("daily_streak", params.currentStreak, 0)
  if (params.distinctRegionsCount > 0) {
    evalCompleteBadge("polyglot_explorer", params.distinctRegionsCount, 0)
  }
  if (params.masteredCount > 0) {
    evalCompleteBadge("sense_mastered", params.masteredCount, 0)
  }
  if (params.topRegionCount > 0) {
    evalCompleteBadge("chilango_master", params.topRegionCount, 0)
  }
  return { achievementBonusXP, roundAchievements }
}

class MockMasteryAPI implements IMasteryAPI {
  private getUserStudioSenseIds(userId: string): number[] {
    const decks = readDecksStorage()
    const savedMap = readSavedIdMap(MOCK_SAVED_DECKS_KEY, mockInitialSavedDeckIdsByUser)
    const savedSet = new Set(savedMap[userId] ?? [])

    const seen = new Set<number>()
    const senseIds: number[] = []
    for (const deck of decks) {
      if (deck.id_user !== userId && !savedSet.has(deck.id_deck)) continue
      for (const item of deck.items ?? []) {
        if (!seen.has(item.id_sense)) {
          seen.add(item.id_sense)
          senseIds.push(item.id_sense)
        }
      }
    }
    return senseIds
  }

  async getStudySession(deckId?: number, limit = 15): Promise<StudySessionPayload> {
    await delay()
    const user = requireActiveSession()
    const clampedLimit = limit <= 0 ? 15 : Math.min(limit, 50)

    const requestedDeckId = deckId && deckId > 0 ? deckId : null
    const candidateSenseIds =
      requestedDeckId !== null
        ? resolveDeckCandidateSenseIds(requestedDeckId, user).senseIds
        : this.getUserStudioSenseIds(user.id_user)

    const masteryList = readMasteryStorage()[user.id_user] ?? []
    const masteryBySense = new Map(masteryList.map((m) => [m.id_sense, m]))
    const nowMs = Date.now()

    const dueCards: StudyCardItem[] = []
    for (const senseId of candidateSenseIds) {
      const currentMastery = masteryBySense.get(senseId) ?? null
      if (currentMastery && Date.parse(currentMastery.next_review_at) > nowMs) {
        continue
      }
      const card = buildStudyCardItem(senseId, currentMastery ? clone(currentMastery) : null)
      if (card) {
        dueCards.push(card)
      }
    }

    return new StudySessionPayload({
      deck_id: requestedDeckId,
      total_due: dueCards.length,
      session_cards: dueCards.slice(0, clampedLimit),
    })
  }

  async submitReview(req: SubmitReviewRequest): Promise<CardReviewResult> {
    await delay()
    const user = requireActiveSession()
    if (req.id_sense <= 0) {
      throw new Error("Sense ID must be positive.")
    }
    if (req.quality_rating < 1 || req.quality_rating > 4) {
      throw new Error("Quality rating must be between 1 and 4.")
    }

    const masteryAll = readMasteryStorage()
    const userMastery = masteryAll[user.id_user] ?? []
    const existingIdx = userMastery.findIndex((m) => m.id_sense === req.id_sense)
    const prev = existingIdx !== -1 ? userMastery[existingIdx] : null

    const now = new Date()
    const nowIso = now.toISOString()
    const todayKey = nowIso.slice(0, 10)
    const alreadyReviewedToday = userMastery.some(
      (m) => m.last_reviewed_at.slice(0, 10) === todayKey,
    )

    const { mastery: updatedMastery, xpAwarded } = calculateSM2(
      prev,
      req.quality_rating,
      now,
      user.id_user,
      req.id_sense,
    )

    if (existingIdx !== -1) {
      userMastery[existingIdx] = updatedMastery
    } else {
      userMastery.push(updatedMastery)
    }
    masteryAll[user.id_user] = userMastery
    writeMasteryStorage(masteryAll)

    const ledgerAll = readXPLedgerStorage()
    const userLedger = ledgerAll[user.id_user] ?? []
    userLedger.unshift(
      new XPTransactionItem({
        id_transaction: crypto.randomUUID(),
        amount_xp: xpAwarded,
        reason: "QUIZ_CORRECT",
        metadata_id: `sense:${req.id_sense}`,
        created_at: nowIso,
      }),
    )

    const nextStreak =
      !alreadyReviewedToday || user.current_streak === 0
        ? user.current_streak + 1
        : user.current_streak
    const nextLongestStreak = Math.max(user.longest_streak, nextStreak)

    let totalXP = user.total_xp + xpAwarded
    const newlyUnlockedBadges: AchievementStatus[] = []

    totalXP += awardBadgeAndLedgerEntry(
      user.id_user,
      "primeros_pasos",
      1,
      0,
      nowIso,
      userLedger,
      newlyUnlockedBadges,
    )
    totalXP += awardBadgeAndLedgerEntry(
      user.id_user,
      "daily_streak",
      nextStreak,
      0,
      nowIso,
      userLedger,
      newlyUnlockedBadges,
    )

    ledgerAll[user.id_user] = userLedger
    writeXPLedgerStorage(ledgerAll)

    const newLevel = Math.floor(totalXP / 1000) + 1
    const updatedUser = new UserProfile({
      ...user,
      total_xp: totalXP,
      current_level: newLevel,
      current_streak: nextStreak,
      longest_streak: nextLongestStreak,
      updated_at: nowIso,
    })
    syncUserGamification(updatedUser)

    return new CardReviewResult({
      updated_mastery: clone(updatedMastery),
      xp_awarded: xpAwarded,
      new_total_xp: totalXP,
      new_level: newLevel,
      current_streak: nextStreak,
      newly_unlocked_badges: newlyUnlockedBadges,
    })
  }

  async getMasteryDashboard(): Promise<MasteryDashboard> {
    await delay()
    const user = requireActiveSession()

    const userMastery = readMasteryStorage()[user.id_user] ?? []
    const masterySenseSet = new Set(userMastery.map((m) => m.id_sense))
    const studioSenseIds = this.getUserStudioSenseIds(user.id_user)
    const countNew = studioSenseIds.filter((id) => !masterySenseSet.has(id)).length

    let countLearning = 0
    let countReviewing = 0
    let countMastered = 0
    let dueTodayCount = countNew
    let retentionSum = 0
    const nowMs = Date.now()

    for (const item of userMastery) {
      if (item.progress_stage === MasteryStage.StageMastered) countMastered += 1
      else if (item.progress_stage === MasteryStage.StageReviewing) countReviewing += 1
      else countLearning += 1

      if (Date.parse(item.next_review_at) <= nowMs) {
        dueTodayCount += 1
      }
      retentionSum += item.mastery_percentage
    }

    const globalRetention =
      userMastery.length > 0
        ? Math.round((retentionSum / userMastery.length) * 10) / 10
        : 0

    const userLedger = readXPLedgerStorage()[user.id_user] ?? []
    const unlockedRecords = readUnlockedAchievementsStorage()[user.id_user] ?? []
    const achievements = hydrateAchievementsForUser(
      unlockedRecords,
      user.current_streak,
      userMastery,
    )

    return new MasteryDashboard({
      total_words_studied: userMastery.length,
      due_today_count: dueTodayCount,
      count_new: countNew,
      count_learning: countLearning,
      count_reviewing: countReviewing,
      count_mastered: countMastered,
      global_retention: globalRetention,
      total_xp: user.total_xp,
      current_level: user.current_level,
      current_streak: user.current_streak,
      longest_streak: user.longest_streak,
      recent_xp_transactions: clone(userLedger.slice(0, 10)),
      achievements: clone(achievements),
    })
  }

  async listMasteryItems(stage?: MasteryStage): Promise<StudyCardItem[]> {
    await delay()
    const user = requireActiveSession()
    const userMastery = readMasteryStorage()[user.id_user] ?? []
    const stageFilter = stage ? stage.trim().toUpperCase() : ""

    const items: StudyCardItem[] = []
    for (const mastery of userMastery) {
      if (stageFilter && mastery.progress_stage.toUpperCase() !== stageFilter) {
        continue
      }
      const card = buildStudyCardItem(mastery.id_sense, clone(mastery))
      if (card) items.push(card)
    }
    return items
  }

  async listXPLedger(limit = 50): Promise<XPTransactionItem[]> {
    await delay()
    const user = requireActiveSession()
    const clampedLimit = limit <= 0 ? 50 : Math.min(limit, 100)
    const userLedger = readXPLedgerStorage()[user.id_user] ?? []
    return clone(userLedger.slice(0, clampedLimit))
  }

  async startStudyRound(req: StartStudyRoundRequest): Promise<StudyRoundPayload> {
    await delay()
    const user = requireActiveSession()
    const clampedLimit = req.limit <= 0 ? 15 : Math.min(req.limit, 50)
    const requestedMode = (req.mode || "AUTO").trim().toUpperCase()
    const requestedDeckId = req.id_deck && req.id_deck > 0 ? req.id_deck : null

    let deckTitle: string | null = null
    let candidateSenseIds: number[] = []

    if (requestedDeckId !== null) {
      const resolvedDeck = resolveDeckCandidateSenseIds(requestedDeckId, user)
      deckTitle = resolvedDeck.deckTitle
      candidateSenseIds = resolvedDeck.senseIds
    } else {
      candidateSenseIds = this.getUserStudioSenseIds(user.id_user)
    }

    const words = readWordsStorage()
    const senseConceptsMap = readSenseConceptsStorage()
    const masteryList = readMasteryStorage()[user.id_user] ?? []
    const masteryBySense = new Map(masteryList.map((m) => [m.id_sense, m]))
    const nowMs = Date.now()

    const dueEntries: { card: StudyCardItem; wasDue: boolean }[] = []
    const allEntries: { card: StudyCardItem; wasDue: boolean }[] = []

    for (const senseId of candidateSenseIds) {
      const currentMastery = masteryBySense.get(senseId) ?? null
      const isDue = !currentMastery || Date.parse(currentMastery.next_review_at) <= nowMs
      const card = buildStudyCardItem(
        senseId,
        currentMastery ? clone(currentMastery) : null,
        words,
        senseConceptsMap,
      )
      if (!card) continue
      allEntries.push({ card, wasDue: isDue })
      if (isDue) {
        dueEntries.push({ card, wasDue: true })
      }
    }

    const totalDue = dueEntries.length
    let resolvedMode = "DUE"
    let selectedEntries = dueEntries
    if (requestedMode === "PRACTICE" || (requestedMode === "AUTO" && dueEntries.length === 0)) {
      resolvedMode = "PRACTICE"
      selectedEntries = allEntries
    }

    selectedEntries = selectedEntries.slice(0, clampedLimit)

    const deckPool: MockDistractorCandidate[] = allEntries.map(({ card }) => ({
      id_sense: card.id_sense,
      id_word: card.id_word,
      lemma: card.lemma,
      region_code: card.region_code,
      region_name: card.region_name,
      short_definition: card.short_definition,
      image_url: card.image_url ?? "",
    }))

    const { globalPool, visualPool } = buildGlobalDistractorPools(words)

    const roundId = crypto.randomUUID()
    const nowIso = new Date().toISOString()

    const questions: StudyRoundQuestion[] = []
    const itemRecords: MockStudyRoundItemRecord[] = []

    selectedEntries.forEach(({ card, wasDue }, idx) => {
      const sameLemmaTraps = globalPool.filter(
        (c) =>
          c.id_sense !== card.id_sense &&
          normalizeSpanishAnswer(c.lemma) === normalizeSpanishAnswer(card.lemma),
      )
      const built = buildMockStudyQuestion(card, deckPool, globalPool, sameLemmaTraps, visualPool)
      const itemOrder = idx + 1

      questions.push(
        new StudyRoundQuestion({
          item_order: itemOrder,
          id_sense: card.id_sense,
          modality: built.modality,
          prompt: built.prompt,
          options: built.options,
          accepts_typed_input: built.accepts_typed_input,
          hint_text: built.hint_text,
          was_due: wasDue,
          card: clone(card),
        }),
      )

      itemRecords.push({
        item_order: itemOrder,
        id_sense: card.id_sense,
        modality: built.modality,
        prompt: built.prompt,
        options: built.options,
        correct_answer: built.correct_answer,
        accepts_typed_input: built.accepts_typed_input,
        hint_text: built.hint_text,
        explanation: built.explanation,
        was_due: wasDue,
        prev_stage: card.current_mastery?.progress_stage || MasteryStage.StageNew,
        prev_mastery_percentage: card.current_mastery?.mastery_percentage ?? 0,
        is_answered: false,
        answered_correctly: false,
        used_hint: false,
        was_redeemed: false,
        time_spent_ms: 0,
        xp_awarded: 0,
      })
    })

    const rounds = readStudyRoundsStorage()
    rounds.push({
      id_round: roundId,
      id_user: user.id_user,
      id_deck: requestedDeckId,
      deck_title: deckTitle,
      mode: resolvedMode,
      total_questions: questions.length,
      correct_first_try: 0,
      current_chain: 0,
      best_chain: 0,
      redeemed_count: 0,
      status: "IN_PROGRESS",
      started_at: nowIso,
      completed_at: null,
      items: itemRecords,
      cached_summary: null,
    })
    writeStudyRoundsStorage(rounds)

    return new StudyRoundPayload({
      id_round: roundId,
      deck_id: requestedDeckId,
      deck_title: deckTitle,
      mode: resolvedMode,
      total_due: totalDue,
      questions,
    })
  }

  async submitRoundAnswer(
    roundId: string,
    req: SubmitRoundAnswerRequest,
  ): Promise<RoundAnswerResult> {
    await delay()
    const user = requireActiveSession()
    const rounds = readStudyRoundsStorage()
    const roundIdx = rounds.findIndex(
      (r) => r.id_round === roundId && r.id_user === user.id_user,
    )
    if (roundIdx === -1) {
      throw new Error("Study round not found.")
    }
    const round = rounds[roundIdx]
    if (round.status !== "IN_PROGRESS") {
      throw new Error("Study round is already completed.")
    }

    const itemIdx = round.items.findIndex((it) => it.id_sense === req.id_sense)
    if (itemIdx === -1) {
      throw new Error("Question not found in study round.")
    }
    const item = round.items[itemIdx]

    if (!req.is_redemption) {
      if (item.is_answered) {
        throw new Error("Question has already been answered.")
      }
    } else if (!item.is_answered || item.answered_correctly || item.was_redeemed) {
      throw new Error("Question is not eligible for redemption.")
    }

    const isCorrect =
      normalizeSpanishAnswer(req.selected_option) ===
      normalizeSpanishAnswer(item.correct_answer)

    const now = new Date()
    const nowIso = now.toISOString()
    const todayKey = nowIso.slice(0, 10)

    const masteryAll = readMasteryStorage()
    const userMastery = masteryAll[user.id_user] ?? []
    const existingMasteryIdx = userMastery.findIndex((m) => m.id_sense === req.id_sense)
    const prevMastery = existingMasteryIdx !== -1 ? clone(userMastery[existingMasteryIdx]) : null
    const alreadyReviewedToday = userMastery.some(
      (m) => m.last_reviewed_at.slice(0, 10) === todayKey,
    )

    const quality = deriveSM2Quality(isCorrect, req.used_hint, req.time_spent_ms)
    const effectiveWasDue = req.is_redemption ? false : item.was_due
    const { mastery: updatedMastery, xpAwarded } = applyPracticeSafeSM2(
      prevMastery,
      quality,
      effectiveWasDue,
      now,
      user.id_user,
      req.id_sense,
    )

    if (existingMasteryIdx !== -1) {
      userMastery[existingMasteryIdx] = updatedMastery
    } else {
      userMastery.push(updatedMastery)
    }
    masteryAll[user.id_user] = userMastery
    writeMasteryStorage(masteryAll)

    applyRoundItemResult(round, item, isCorrect, req, xpAwarded)

    const ledgerAll = readXPLedgerStorage()
    const userLedger = ledgerAll[user.id_user] ?? []
    if (xpAwarded > 0) {
      userLedger.unshift(
        new XPTransactionItem({
          id_transaction: crypto.randomUUID(),
          amount_xp: xpAwarded,
          reason: "QUIZ_CORRECT",
          metadata_id: `round:${roundId}:sense:${req.id_sense}`,
          created_at: nowIso,
        }),
      )
    }

    const nextStreak =
      !alreadyReviewedToday || user.current_streak === 0
        ? user.current_streak + 1
        : user.current_streak
    const nextLongestStreak = Math.max(user.longest_streak, nextStreak)

    const { bonusXP, newlyUnlockedBadges } = evaluateAnswerBadges({
      userId: user.id_user,
      round,
      item,
      req,
      isCorrect,
      updatedMastery,
      userMastery,
      nowIso,
      userLedger,
    })
    const totalXP = user.total_xp + xpAwarded + bonusXP

    ledgerAll[user.id_user] = userLedger
    writeXPLedgerStorage(ledgerAll)

    const newLevel = Math.floor(totalXP / 1000) + 1
    const updatedUser = new UserProfile({
      ...user,
      total_xp: totalXP,
      current_level: newLevel,
      current_streak: nextStreak,
      longest_streak: nextLongestStreak,
      updated_at: nowIso,
    })
    syncUserGamification(updatedUser)

    rounds[roundIdx] = round
    writeStudyRoundsStorage(rounds)

    const words = readWordsStorage()
    const senseConceptsMap = readSenseConceptsStorage()
    const hydratedCard =
      buildStudyCardItem(req.id_sense, clone(updatedMastery), words, senseConceptsMap) ??
      new StudyCardItem({
        id_sense: req.id_sense,
        current_mastery: clone(updatedMastery),
      })

    return new RoundAnswerResult({
      id_sense: req.id_sense,
      is_correct: isCorrect,
      correct_answer: item.correct_answer,
      explanation: item.explanation,
      was_redemption: req.is_redemption,
      previous_mastery: prevMastery,
      updated_mastery: clone(updatedMastery),
      xp_awarded: xpAwarded,
      current_chain: round.current_chain,
      best_chain: round.best_chain,
      new_total_xp: totalXP,
      new_level: newLevel,
      current_streak: nextStreak,
      card: hydratedCard,
      newly_unlocked_badges: newlyUnlockedBadges,
    })
  }

  async completeStudyRound(roundId: string): Promise<RoundSummaryPayload> {
    await delay()
    const user = requireActiveSession()
    const rounds = readStudyRoundsStorage()
    const roundIdx = rounds.findIndex(
      (r) => r.id_round === roundId && r.id_user === user.id_user,
    )
    if (roundIdx === -1) {
      throw new Error("Study round not found.")
    }
    const round = rounds[roundIdx]
    if (round.status === "COMPLETED" && round.cached_summary) {
      return clone(round.cached_summary)
    }

    const nowIso = new Date().toISOString()
    const {
      totalQuestions,
      correctFirstTry,
      accuracyPercent,
      itemXPSum,
      avgTimeMs,
      chainBonus,
      completionBonus,
    } = computeRoundCompletionStats(round)

    const ledgerAll = readXPLedgerStorage()
    const userLedger = ledgerAll[user.id_user] ?? []
    if (chainBonus > 0) {
      userLedger.unshift(
        new XPTransactionItem({
          id_transaction: crypto.randomUUID(),
          amount_xp: chainBonus,
          reason: "QUIZ_CORRECT",
          metadata_id: `round_chain:${roundId}`,
          created_at: nowIso,
        }),
      )
    }
    userLedger.unshift(
      new XPTransactionItem({
        id_transaction: crypto.randomUUID(),
        amount_xp: completionBonus,
        reason: "DECK_COMPLETED",
        metadata_id: `round:${roundId}`,
        created_at: nowIso,
      }),
    )

    round.status = "COMPLETED"
    round.completed_at = nowIso

    const completedRoundsCount = rounds.filter(
      (r) => r.id_user === user.id_user && r.status === "COMPLETED",
    ).length
    const userMastery = readMasteryStorage()[user.id_user] ?? []
    const words = readWordsStorage()
    const { masteredCount, distinctRegions, topRegionCount } = collectMasteryRegionStats(
      userMastery,
      words,
    )

    const { achievementBonusXP, roundAchievements } = awardRoundCompletionBadges({
      userId: user.id_user,
      currentStreak: user.current_streak,
      nowIso,
      userLedger,
      completedRoundsCount,
      totalQuestions,
      correctFirstTry,
      distinctRegionsCount: distinctRegions.size,
      masteredCount,
      topRegionCount,
    })
    const totalXP = user.total_xp + chainBonus + completionBonus + achievementBonusXP

    ledgerAll[user.id_user] = userLedger
    writeXPLedgerStorage(ledgerAll)

    const newLevel = Math.floor(totalXP / 1000) + 1
    const updatedUser = new UserProfile({
      ...user,
      total_xp: totalXP,
      current_level: newLevel,
      updated_at: nowIso,
    })
    syncUserGamification(updatedUser)

    const xpBreakdown = buildRoundXPBreakdown(
      itemXPSum,
      chainBonus,
      completionBonus,
      achievementBonusXP,
    )
    const wordDeltas = buildRoundWordDeltas(round.items, words, userMastery)

    const unlockedRecords = readUnlockedAchievementsStorage()[user.id_user] ?? []
    const hydratedAll = hydrateAchievementsForUser(
      unlockedRecords,
      user.current_streak,
      userMastery,
    )
    const closestMilestone = findClosestMilestone(hydratedAll)

    const summary = new RoundSummaryPayload({
      id_round: roundId,
      deck_id: round.id_deck,
      deck_title: round.deck_title,
      mode: round.mode,
      total_questions: totalQuestions,
      correct_first_try: correctFirstTry,
      redeemed_count: round.redeemed_count,
      accuracy_percent: accuracyPercent,
      best_chain: round.best_chain,
      avg_time_ms: avgTimeMs,
      current_streak: user.current_streak,
      longest_streak: user.longest_streak,
      total_xp_earned: itemXPSum + chainBonus + completionBonus + achievementBonusXP,
      new_total_xp: totalXP,
      new_level: newLevel,
      xp_breakdown: xpBreakdown,
      word_deltas: wordDeltas,
      round_achievements: roundAchievements,
      closest_milestone: closestMilestone,
    })

    round.cached_summary = summary
    rounds[roundIdx] = round
    writeStudyRoundsStorage(rounds)

    return clone(summary)
  }
}

const ROOM_CODE_CHARS = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
const MAX_PARTICIPANTS = 8

function generateRoomCode(): string {
  let code = ""
  for (let i = 0; i < 6; i++) {
    code += ROOM_CODE_CHARS[Math.floor(cryptoRandomFraction() * ROOM_CODE_CHARS.length)]
  }
  return code
}

function mockHostName(): string {
  return readStorage()?.user_name ?? "you"
}

function readMatchReplaysStorage(): MatchReplayDetail[] {
  try {
    const raw = localStorage.getItem(MOCK_MATCH_REPLAYS_KEY)
    if (!raw) return clone(mockMatchReplayDetails)
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return clone(mockMatchReplayDetails)
    return parsed.map((item) => MatchReplayDetail.createFrom(item))
  } catch {
    return clone(mockMatchReplayDetails)
  }
}

function writeMatchReplaysStorage(replays: MatchReplayDetail[]): void {
  try {
    localStorage.setItem(MOCK_MATCH_REPLAYS_KEY, JSON.stringify(replays))
  } catch {
    // Storage unavailable
  }
}

class MockArenaAPI implements IArenaAPI {
  private rooms: PublicMatchItem[] = clone(mockPublicWaitingMatches)
  private readonly privateRooms = new Map<string, MatchPackage>()
  private readonly preparedPackages = new Map<string, MatchPackage>()
  private readonly socket = new MockArenaSocket()

  private buildPackageForWaitingRoom(room: PublicMatchItem): MatchPackage {
    const decks = readDecksStorage()
    const deck = decks.find((candidate) => candidate.id_deck === room.id_deck) ?? decks[0]
    const totalRounds = Math.max(8, Math.min(20, room.total_rounds || 8))
    const roundTimeSec = Math.max(10, Math.min(30, room.round_time_sec || 15))
    const questions = buildMockMatchQuestions(deck, totalRounds, roundTimeSec)
    return new MatchPackage({
      id_match: room.id_match,
      room_code: room.room_code,
      host_user_id: room.host_user_id ?? "",
      id_deck: room.id_deck,
      deck_title: room.deck_title,
      is_public: true,
      total_rounds: totalRounds,
      round_time_sec: roundTimeSec,
      questions,
    })
  }

  private consolidateSimulatedMatch(
    user: UserProfile,
    replay: MatchReplayDetail,
    xpEarned: number,
    rank: number,
    idMatch: string,
  ): void {
    const replays = readMatchReplaysStorage()
    if (!replays.some((r) => r.id_match === replay.id_match)) {
      replays.unshift(replay)
      writeMatchReplaysStorage(replays)
    }

    this.rooms = this.rooms.filter((r) => r.room_code !== replay.room_code)
    this.privateRooms.delete(replay.room_code)
    this.preparedPackages.delete(replay.room_code)

    const nowIso = new Date().toISOString()
    const ledgerAll = readXPLedgerStorage()
    const userLedger = ledgerAll[user.id_user] ?? []
    userLedger.unshift(
      new XPTransactionItem({
        id_transaction: crypto.randomUUID(),
        amount_xp: xpEarned,
        reason: rank === 1 ? "MATCH_WIN" : "QUIZ_CORRECT",
        metadata_id: idMatch,
        created_at: nowIso,
      }),
    )
    ledgerAll[user.id_user] = userLedger
    writeXPLedgerStorage(ledgerAll)

    const latestUser = readStorage() ?? user
    const totalXP = latestUser.total_xp + xpEarned
    const updatedUser = new UserProfile({
      ...latestUser,
      total_xp: totalXP,
      current_level: Math.floor(totalXP / 1000) + 1,
      updated_at: nowIso,
    })
    syncUserGamification(updatedUser)
  }

  async listPublicWaitingMatches(limit = 20): Promise<PublicMatchItem[]> {
    await delay()
    return clone(this.rooms.filter((room) => room.participant_count < MAX_PARTICIPANTS).slice(0, limit))
  }

  async prepareMatch(req: CreateMatchRequest): Promise<MatchPackage> {
    await delay()
    const user = requireActiveSession()
    const decks = readDecksStorage()
    const deck = decks.find((candidate) => candidate.id_deck === req.id_deck)
    if (!deck) throw new Error("Deck not found")
    if (deck.item_count < 8 || deck.item_count < req.total_rounds) {
      throw new Error("The deck does not have enough approved terms")
    }

    const totalRounds = Math.max(8, Math.min(20, req.total_rounds || 8))
    const roundTimeSec = Math.max(10, Math.min(30, req.round_time_sec || 15))
    const isPublic = req.is_public ?? true
    const roomCode = generateRoomCode()
    const idMatch = crypto.randomUUID()
    const questions = buildMockMatchQuestions(deck, totalRounds, roundTimeSec)

    if (isPublic) {
      this.rooms.unshift(
        new PublicMatchItem({
          id_match: idMatch,
          room_code: roomCode,
          id_deck: deck.id_deck,
          deck_title: deck.title,
          is_deck_official: deck.is_official,
          host_user_id: user.id_user,
          host_user_name: user.user_name,
          total_rounds: totalRounds,
          round_time_sec: roundTimeSec,
          created_at: new Date().toISOString(),
          participant_count: 1,
        }),
      )
    }

    const pkg = new MatchPackage({
      id_match: idMatch,
      room_code: roomCode,
      host_user_id: user.id_user,
      id_deck: deck.id_deck,
      deck_title: deck.title,
      is_public: isPublic,
      total_rounds: totalRounds,
      round_time_sec: roundTimeSec,
      questions,
    })
    this.preparedPackages.set(roomCode, pkg)
    if (!isPublic) this.privateRooms.set(roomCode, pkg)
    return clone(pkg)
  }

  async findMatchRoom(roomCode: string): Promise<PublicMatchItem | null> {
    await delay()
    const code = roomCode.trim().replace(/^#/, "").toUpperCase()
    const room = this.rooms.find((candidate) => candidate.room_code === code)
    if (room) return clone(room)
    const privateRoom = this.privateRooms.get(code)
    if (!privateRoom) return null
    return new PublicMatchItem({
      id_match: privateRoom.id_match,
      room_code: privateRoom.room_code,
      id_deck: privateRoom.id_deck,
      deck_title: privateRoom.deck_title,
      host_user_id: privateRoom.host_user_id,
      host_user_name: mockHostName(),
      total_rounds: privateRoom.total_rounds,
      round_time_sec: privateRoom.round_time_sec,
      created_at: new Date().toISOString(),
      participant_count: 1,
    })
  }

  async joinMatch(roomCode: string): Promise<MatchPackage> {
    await delay()
    requireActiveSession()
    const code = roomCode.trim().replace(/^#/, "").toUpperCase()
    const prepared = this.preparedPackages.get(code)
    const room = this.rooms.find((candidate) => candidate.room_code === code)
    if (room) {
      if (room.participant_count >= MAX_PARTICIPANTS) throw new Error("The room is full")
      room.participant_count += 1
      if (prepared) return clone(prepared)
      const pkg = this.buildPackageForWaitingRoom(room)
      this.preparedPackages.set(code, pkg)
      return clone(pkg)
    }
    const privateRoom = this.privateRooms.get(code)
    if (privateRoom) return clone(privateRoom)
    throw new Error("Room not found")
  }

  async connectRoom(roomCode: string): Promise<void> {
    await delay()
    const user = requireActiveSession()
    const code = roomCode.trim().replace(/^#/, "").toUpperCase()
    if (!code) {
      throw new Error("Room code is required.")
    }

    const room = this.rooms.find((candidate) => candidate.room_code === code)
    let pkg = this.preparedPackages.get(code) ?? this.privateRooms.get(code)
    if (!pkg && room) {
      pkg = this.buildPackageForWaitingRoom(room)
      this.preparedPackages.set(code, pkg)
    }
    if (!pkg) {
      throw new Error("Room not found or no longer available.")
    }

    await this.socket.connect(code, user, {
      pkg: clone(pkg),
      hostUserName: room?.host_user_name ?? user.user_name,
      participantCount: room?.participant_count ?? 3,
      onConsolidated: (replay, xpEarned, rank, idMatch) => {
        this.consolidateSimulatedMatch(user, replay, xpEarned, rank, idMatch)
      },
    })
  }

  async startMatch(): Promise<void> {
    await this.socket.startMatch()
  }

  async submitAnswer(roundNumber: number, selectedOption: string): Promise<void> {
    await this.socket.submitAnswer(roundNumber, selectedOption)
  }

  async leaveRoom(): Promise<void> {
    await this.socket.leaveRoom()
  }

  onRoomEvent(callback: (event: ArenaRoomEvent) => void): () => void {
    return this.socket.onRoomEvent(callback)
  }

  onRoomClosed(callback: (reason: string) => void): () => void {
    return this.socket.onRoomClosed(callback)
  }

  async listMatchHistory(limit = 20): Promise<MatchSummary[]> {
    requireActiveSession()
    await delay()
    const bounded = Math.max(1, Math.min(50, limit || 20))
    const replays = readMatchReplaysStorage()
    return replays.slice(0, bounded).map(
      (detail) =>
        new MatchSummary({
          id_match: detail.id_match,
          room_code: detail.room_code,
          id_deck: detail.id_deck,
          deck_title: detail.deck_title,
          winner_user_id: detail.winner_user_id,
          status: detail.status,
          total_rounds: detail.total_rounds,
          round_time_sec: detail.round_time_sec,
          podium: clone(detail.podium),
          finished_at: detail.finished_at,
        }),
    )
  }

  async getMatchReplay(matchId: string): Promise<MatchReplayDetail | null> {
    requireActiveSession()
    await delay()
    const match = readMatchReplaysStorage().find((candidate) => candidate.id_match === matchId)
    return match ? clone(match) : null
  }
}

class MockCurationAPI implements ICurationAPI {
  private syncSenseStateInWords(
    senseId: number,
    state: string,
    detail?: SenseQuorumDetail,
  ): SenseDetail | null {
    const words = readWordsStorage()
    const now = new Date().toISOString()
    for (const word of words) {
      const sense = word.senses.find((s) => s.id_sense === senseId)
      if (sense) {
        sense.state = state
        word.updated_at = now
        writeWordsStorage(words)
        return clone(sense)
      }
    }

    if (detail && state === "APPROVED") {
      const prop = detail.proposal
      const region = resolveRegionByCode(prop.region_code)
      const norm = normalize(prop.lemma)
      let targetWord = words.find(
        (w) =>
          normalize(w.lemma) === norm &&
          w.part_of_speech.toLowerCase() === prop.part_of_speech.toLowerCase(),
      )
      if (!targetWord) {
        const newWordId = nextWordId(words)
        targetWord = new WordDetail({
          id_word: newWordId,
          lemma: prop.lemma,
          normalized_lemma: norm,
          part_of_speech: prop.part_of_speech,
          gender: WordGender.GenderNeutral,
          etymology: null,
          friendly_blurb: null,
          image_url: prop.image_url ?? null,
          origin_region: region,
          senses: [],
          heteronyms: [],
          created_at: prop.created_at || now,
          updated_at: now,
        })
        words.push(targetWord)
      }

      const sense = new SenseDetail({
        id_sense: prop.id_sense,
        id_word: targetWord.id_word,
        region_code: region.code,
        region_name: region.name,
        country_code: region.country_code ?? "",
        flag_emoji: "",
        short_definition: prop.short_definition,
        definition: prop.definition,
        is_primary: targetWord.senses.length === 0,
        is_taboo_or_vulgar: prop.is_taboo_or_vulgar,
        cultural_note: prop.cultural_note,
        image_url: prop.image_url,
        cefr_level: prop.cefr_level,
        usage_frequency: prop.usage_frequency,
        state: "APPROVED",
        examples: clone(detail.examples),
      })
      targetWord.senses.push(sense)
      targetWord.updated_at = now
      writeWordsStorage(words)
      return clone(sense)
    }

    return null
  }

  async listPendingQueue(region = ""): Promise<SenseQuorumItem[]> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const target = normalize(region)
    const proposals = readProposalsStorage()
    return clone(
      proposals
        .filter((d) => d.proposal.state === "PROPOSED")
        .filter(
          (d) =>
            !target ||
            normalize(d.proposal.region_code) === target ||
            normalize(d.proposal.region_name) === target,
        )
        .map((d) => d.proposal),
    )
  }

  async listMyProposals(state = ""): Promise<SenseQuorumItem[]> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const targetState = state.trim().toUpperCase()
    const proposals = readProposalsStorage()
    return clone(
      proposals
        .filter((d) => d.proposal.author_id === user.id_user)
        .filter((d) => !targetState || d.proposal.state.toUpperCase() === targetState)
        .map((d) => d.proposal),
    )
  }

  async getProposalDetail(senseId: number): Promise<SenseQuorumDetail | null> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const detail = readProposalsStorage().find((d) => d.proposal.id_sense === senseId)
    if (!detail) {
      return null
    }
    if (detail.proposal.state === "DRAFT" && detail.proposal.author_id !== user.id_user) {
      throw new Error("Forbidden: drafts are strictly private to their author.")
    }
    const senseConcepts = readSenseConceptsStorage()
    const hydrated = clone(detail)
    hydrated.proposal.concept_ids =
      senseConcepts[String(senseId)] ?? hydrated.proposal.concept_ids ?? []
    return hydrated
  }

  async submitProposal(senseId: number): Promise<SenseQuorumDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const proposals = readProposalsStorage()
    const idx = proposals.findIndex((d) => d.proposal.id_sense === senseId)
    if (idx === -1) {
      throw new Error("Proposal not found.")
    }
    const detail = proposals[idx]
    if (detail.proposal.author_id !== user.id_user) {
      throw new Error("Forbidden: only the author can submit a draft for review.")
    }
    if (detail.proposal.state !== "DRAFT") {
      throw new Error("Conflict: only DRAFT senses can be submitted for review.")
    }

    detail.proposal.state = "PROPOSED"
    proposals[idx] = detail
    writeProposalsStorage(proposals)
    this.syncSenseStateInWords(senseId, "PROPOSED", detail)
    return clone(detail)
  }

  async withdrawProposal(senseId: number): Promise<SenseQuorumDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const proposals = readProposalsStorage()
    const idx = proposals.findIndex((d) => d.proposal.id_sense === senseId)
    if (idx === -1) {
      throw new Error("Proposal not found.")
    }
    const detail = proposals[idx]
    if (detail.proposal.author_id !== user.id_user && user.role !== AccountRole.RoleAdmin) {
      throw new Error("Forbidden: only the author or an administrator can withdraw a proposal.")
    }
    if (detail.proposal.state !== "PROPOSED") {
      throw new Error("Conflict: only PROPOSED senses can be withdrawn to draft.")
    }

    detail.votes = detail.votes.filter(
      (v) => v.decision !== ReviewDecision.DecisionApprove,
    )
    detail.proposal.approvals_count = 0
    detail.proposal.state = "DRAFT"
    proposals[idx] = detail
    writeProposalsStorage(proposals)
    this.syncSenseStateInWords(senseId, "DRAFT", detail)
    return clone(detail)
  }

  async submitVote(senseId: number, req: SubmitVoteRequest): Promise<SenseQuorumDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleEditor, AccountRole.RoleAdmin)

    const proposals = readProposalsStorage()
    const idx = proposals.findIndex((d) => d.proposal.id_sense === senseId)
    if (idx === -1) {
      throw new Error("Proposal not found.")
    }

    const detail = proposals[idx]
    if (detail.proposal.state !== "PROPOSED") {
      throw new Error("Conflict: votes can only be cast on PROPOSED senses.")
    }
    if (detail.proposal.author_id === user.id_user) {
      throw new Error(
        "Violación de integridad (RN07): Un editor no puede votar ni aprobar su propia contribución",
      )
    }

    if (
      (req.decision === ReviewDecision.DecisionRequestChanges ||
        req.decision === ReviewDecision.DecisionReject) &&
      !req.feedback_notes?.trim()
    ) {
      throw new Error(
        "Feedback notes are required when requesting changes or rejecting a proposal.",
      )
    }

    const now = new Date().toISOString()
    const vote = new SenseApprovalVote({
      id_sense: senseId,
      id_editor: user.id_user,
      editor_user_name: user.user_name,
      editor_full_name: user.name,
      editor_dialect: user.anchor_dialect,
      decision: req.decision,
      feedback_notes: req.feedback_notes?.trim() || null,
      approved_at: now,
    })

    const existingVoteIdx = detail.votes.findIndex((v) => v.id_editor === user.id_user)
    if (existingVoteIdx !== -1) {
      detail.votes[existingVoteIdx] = vote
    } else {
      detail.votes.push(vote)
    }

    const approvalsCount = detail.votes.filter(
      (v) => v.decision === ReviewDecision.DecisionApprove,
    ).length
    detail.proposal.approvals_count = approvalsCount

    if (approvalsCount >= 3 && detail.proposal.state === "PROPOSED") {
      detail.proposal.state = "APPROVED"
      this.syncSenseStateInWords(senseId, "APPROVED", detail)
    }

    proposals[idx] = detail
    writeProposalsStorage(proposals)
    return clone(detail)
  }

  async adminOverrideState(
    senseId: number,
    req: AdminOverrideStateRequest,
  ): Promise<SenseDetail> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleAdmin)

    const targetState = req.state.trim().toUpperCase()
    if (targetState !== "APPROVED" && targetState !== "HIDDEN") {
      throw new Error("Invalid state override; expected 'APPROVED' or 'HIDDEN'.")
    }

    const proposals = readProposalsStorage()
    const prop = proposals.find((d) => d.proposal.id_sense === senseId)
    if (prop) {
      if (prop.proposal.state === "DRAFT" && prop.proposal.author_id !== user.id_user) {
        throw new Error("Forbidden: drafts are strictly private to their author.")
      }
      prop.proposal.state = targetState
      writeProposalsStorage(proposals)
    }

    const updatedSense = this.syncSenseStateInWords(senseId, targetState, prop)
    if (updatedSense) {
      return updatedSense
    }

    if (prop) {
      return new SenseDetail({
        id_sense: prop.proposal.id_sense,
        id_word: prop.proposal.id_word,
        region_code: prop.proposal.region_code,
        region_name: prop.proposal.region_name,
        country_code: prop.proposal.region_code.length === 2 ? prop.proposal.region_code : "",
        flag_emoji: "",
        short_definition: prop.proposal.short_definition,
        definition: prop.proposal.definition,
        is_primary: false,
        is_taboo_or_vulgar: prop.proposal.is_taboo_or_vulgar,
        cultural_note: prop.proposal.cultural_note,
        image_url: prop.proposal.image_url,
        cefr_level: prop.proposal.cefr_level,
        usage_frequency: prop.proposal.usage_frequency,
        state: targetState,
        examples: clone(prop.examples),
      })
    }

    throw new Error("Sense not found.")
  }

  async createReport(req: CreateReportRequest): Promise<ContentReport> {
    await delay()
    const user = requireActiveSession()
    const details = req.details.trim()
    if (details.length < 10) {
      throw new Error("Report details must be at least 10 characters.")
    }

    let preview = `${req.target_type}`
    if (req.id_sense) {
      const sense = findSenseById(req.id_sense)
      if (sense) {
        preview = `${sense.short_definition} (${sense.region_name})`
      }
    } else if (req.id_word) {
      const word = readWordsStorage().find((w) => w.id_word === req.id_word)
      if (word) preview = word.lemma
    }

    const report = new ContentReport({
      id_report: crypto.randomUUID(),
      id_reporter: user.id_user,
      reporter_user_name: user.user_name,
      target_type: req.target_type,
      id_word: req.id_word ?? null,
      id_sense: req.id_sense ?? null,
      id_example: req.id_example ?? null,
      target_preview: preview,
      reason: req.reason,
      details,
      status: "PENDING",
      resolved_by: null,
      resolution_notes: null,
      created_at: new Date().toISOString(),
      resolved_at: null,
    })

    const reports = readReportsStorage()
    reports.unshift(report)
    writeReportsStorage(reports)
    return clone(report)
  }

  async listReports(status = ""): Promise<ContentReport[]> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleAdmin)

    const targetStatus = status.trim().toUpperCase()
    const reports = readReportsStorage()
    return clone(
      targetStatus
        ? reports.filter((r) => r.status.toUpperCase() === targetStatus)
        : reports,
    )
  }

  async resolveReport(
    reportId: string,
    req: ResolveReportRequest,
  ): Promise<ContentReport> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleAdmin)

    const reports = readReportsStorage()
    const idx = reports.findIndex((r) => r.id_report === reportId)
    if (idx === -1) {
      throw new Error("Content report not found.")
    }

    const report = reports[idx]
    if (report.status !== "PENDING") {
      throw new Error("Conflict: this content report has already been resolved.")
    }

    const targetStatus = req.status.trim().toUpperCase()
    if (
      targetStatus !== "RESOLVED_HIDDEN" &&
      targetStatus !== "RESOLVED_AMENDED" &&
      targetStatus !== "DISMISSED"
    ) {
      throw new Error("Invalid report resolution status.")
    }

    const updated = new ContentReport({
      ...report,
      status: targetStatus,
      resolved_by: user.id_user,
      resolution_notes: req.resolution_notes?.trim() || null,
      resolved_at: new Date().toISOString(),
    })
    reports[idx] = updated
    writeReportsStorage(reports)

    if (targetStatus === "RESOLVED_HIDDEN" && updated.id_sense) {
      this.syncSenseStateInWords(updated.id_sense, "HIDDEN")
    }

    return clone(updated)
  }
}

class MockGovernanceAPI implements IGovernanceAPI {
  async redeemInvitationTicket(req: RedeemTicketRequest): Promise<UserProfile> {
    await delay()
    const user = requireActiveSession()
    const code = req.code.trim().toUpperCase()
    if (!code) {
      throw new Error("Invitation ticket code is required.")
    }

    const tickets = readTicketsStorage()
    const idx = tickets.findIndex((t) => t.code.toUpperCase() === code)
    if (idx === -1) {
      throw new Error("Invitation ticket not found.")
    }

    const ticket = tickets[idx]
    if (!ticket.is_active) {
      throw new Error("Conflict: this invitation ticket has been revoked.")
    }
    if (ticket.expires_at && Date.parse(ticket.expires_at) <= Date.now()) {
      throw new Error("Conflict: this invitation ticket has expired.")
    }
    if (ticket.current_uses >= ticket.max_uses) {
      throw new Error("Conflict: this invitation ticket has reached its maximum uses.")
    }

    const redemptions = readTicketRedemptionsStorage()
    const redeemedBy = redemptions[ticket.id_ticket] ?? []
    if (redeemedBy.includes(user.id_user)) {
      throw new Error("Conflict: you have already redeemed this invitation ticket.")
    }

    ticket.current_uses += 1
    tickets[idx] = ticket
    writeTicketsStorage(tickets)

    redemptions[ticket.id_ticket] = [...redeemedBy, user.id_user]
    writeTicketRedemptionsStorage(redemptions)

    let updatedUser = clone(user)
    if (
      ticket.granted_role === AccountRole.RoleEditor &&
      user.role === AccountRole.RoleLearner
    ) {
      updatedUser = new UserProfile({
        ...user,
        role: AccountRole.RoleEditor,
        updated_at: new Date().toISOString(),
      })
      syncUserGamification(updatedUser)
    }

    return clone(updatedUser)
  }

  async createEditorRequest(req: CreateEditorRequestDTO): Promise<EditorRequest> {
    await delay()
    const user = requireActiveSession()
    if (user.role === AccountRole.RoleEditor || user.role === AccountRole.RoleAdmin) {
      throw new Error(
        "ALREADY_PRIVILEGED: User already has the Editor or Administrator role.",
      )
    }

    const institution = req.institution_name.trim()
    const justification = req.justification.trim()
    if (institution.length < 3 || institution.length > 150) {
      throw new Error("Institution name must be between 3 and 150 characters.")
    }
    if (justification.length < 20) {
      throw new Error("Justification must be at least 20 characters.")
    }

    const requests = readEditorRequestsStorage()
    const hasPending = requests.some(
      (r) => r.id_user === user.id_user && r.status === RequestStatus.RequestPending,
    )
    if (hasPending) {
      throw new Error("RN02: You already have a pending promotion request.")
    }

    const created = new EditorRequest({
      id_request: crypto.randomUUID(),
      id_user: user.id_user,
      user_name: user.user_name,
      user_full_name: user.name,
      user_email: user.email,
      institution_name: institution,
      justification,
      credentials_url: req.credentials_url ?? null,
      status: RequestStatus.RequestPending,
      reviewed_by: null,
      review_notes: null,
      created_at: new Date().toISOString(),
      resolved_at: null,
    })

    requests.unshift(created)
    writeEditorRequestsStorage(requests)
    return clone(created)
  }

  async listMyEditorRequests(): Promise<EditorRequest[]> {
    await delay()
    const user = requireActiveSession()
    return clone(
      readEditorRequestsStorage().filter((r) => r.id_user === user.id_user),
    )
  }

  async listEditorRequests(status = ""): Promise<EditorRequest[]> {
    await delay()
    const user = requireActiveSession()
    requireRole(user, AccountRole.RoleAdmin)

    const targetStatus = status.trim().toUpperCase()
    const requests = readEditorRequestsStorage()
    return clone(
      targetStatus
        ? requests.filter((r) => r.status.toUpperCase() === targetStatus)
        : requests,
    )
  }

  async resolveEditorRequest(
    id: string,
    req: ResolveEditorRequestDTO,
  ): Promise<EditorRequest> {
    await delay()
    const admin = requireActiveSession()
    requireRole(admin, AccountRole.RoleAdmin)

    const requests = readEditorRequestsStorage()
    const idx = requests.findIndex((r) => r.id_request === id)
    if (idx === -1) {
      throw new Error("Editor promotion request not found.")
    }

    const existing = requests[idx]
    if (existing.status !== RequestStatus.RequestPending) {
      throw new Error("Conflict: this editor request has already been resolved.")
    }

    if (
      req.status !== RequestStatus.RequestApproved &&
      req.status !== RequestStatus.RequestRejected
    ) {
      throw new Error("Invalid resolution status; expected APPROVED or REJECTED.")
    }

    const resolved = new EditorRequest({
      ...existing,
      status: req.status,
      reviewed_by: admin.id_user,
      review_notes: req.review_notes?.trim() || null,
      resolved_at: new Date().toISOString(),
    })
    requests[idx] = resolved
    writeEditorRequestsStorage(requests)

    if (req.status === RequestStatus.RequestApproved) {
      const accounts = readAccountsStorage()
      const accIdx = accounts.findIndex((a) => a.user.id_user === existing.id_user)
      if (accIdx !== -1 && accounts[accIdx].user.role === AccountRole.RoleLearner) {
        const promotedUser = new UserProfile({
          ...accounts[accIdx].user,
          role: AccountRole.RoleEditor,
          updated_at: new Date().toISOString(),
        })
        accounts[accIdx] = {
          ...accounts[accIdx],
          user: promotedUser,
        }
        writeAccountsStorage(accounts)
        const session = readStorage()
        if (session?.id_user === promotedUser.id_user) {
          writeStorage(promotedUser)
        }
      }
    }

    return clone(resolved)
  }

  async createInvitationTicket(req: CreateTicketRequest): Promise<InvitationTicket> {
    await delay()
    const admin = requireActiveSession()
    requireRole(admin, AccountRole.RoleAdmin)

    if (!req.max_uses || req.max_uses < 1) {
      throw new Error("max_uses must be at least 1.")
    }

    const randomSuffix = Math.floor(cryptoRandomFraction() * 36 ** 4)
      .toString(36)
      .padStart(4, "0")
      .toUpperCase()
    const rawCode = req.code?.trim().toUpperCase() || `PAL-${randomSuffix}-2026`

    const tickets = readTicketsStorage()
    if (tickets.some((t) => t.code.toUpperCase() === rawCode)) {
      throw new Error("Conflict: an invitation ticket with this code already exists.")
    }

    const ticket = new InvitationTicket({
      id_ticket: crypto.randomUUID(),
      code: rawCode,
      created_by: admin.id_user,
      granted_role: req.granted_role || AccountRole.RoleLearner,
      institution_name: req.institution_name?.trim() || null,
      max_uses: req.max_uses,
      current_uses: 0,
      is_active: true,
      expires_at: req.expires_at ?? null,
      created_at: new Date().toISOString(),
    })

    tickets.unshift(ticket)
    writeTicketsStorage(tickets)
    return clone(ticket)
  }

  async listInvitationTickets(activeOnly = false): Promise<InvitationTicket[]> {
    await delay()
    const admin = requireActiveSession()
    requireRole(admin, AccountRole.RoleAdmin)

    const nowMs = Date.now()
    const tickets = readTicketsStorage()
    if (!activeOnly) return clone(tickets)

    return clone(
      tickets.filter(
        (t) =>
          t.is_active &&
          t.current_uses < t.max_uses &&
          (!t.expires_at || Date.parse(t.expires_at) > nowMs),
      ),
    )
  }

  async revokeInvitationTicket(id: string): Promise<void> {
    await delay()
    const admin = requireActiveSession()
    requireRole(admin, AccountRole.RoleAdmin)

    const tickets = readTicketsStorage()
    const idx = tickets.findIndex((t) => t.id_ticket === id)
    if (idx === -1) {
      throw new Error("Invitation ticket not found.")
    }

    tickets[idx] = new InvitationTicket({
      ...tickets[idx],
      is_active: false,
    })
    writeTicketsStorage(tickets)
  }

  async listUsers(
    q = "",
    role = "",
    limit = 20,
    offset = 0,
  ): Promise<UserProfile[]> {
    await delay()
    const admin = requireActiveSession()
    requireRole(admin, AccountRole.RoleAdmin)

    const needle = normalize(q)
    const targetRole = role.trim().toUpperCase()
    const accounts = readAccountsStorage()
    const filtered = accounts
      .map((a) => a.user)
      .filter((u) => !targetRole || u.role.toUpperCase() === targetRole)
      .filter(
        (u) =>
          !needle ||
          normalize(u.name).includes(needle) ||
          normalize(u.user_name).includes(needle) ||
          normalize(u.email).includes(needle),
      )

    const safeOffset = Math.max(0, offset || 0)
    const safeLimit = Math.max(1, Math.min(100, limit || 20))
    return clone(filtered.slice(safeOffset, safeOffset + safeLimit))
  }

  async updateUserRoleOrStatus(
    id: string,
    req: UpdateUserRoleOrStatusRequest,
  ): Promise<UserProfile> {
    await delay()
    const admin = requireActiveSession()
    requireRole(admin, AccountRole.RoleAdmin)

    const accounts = readAccountsStorage()
    const idx = accounts.findIndex((a) => a.user.id_user === id)
    if (idx === -1) {
      throw new Error("User not found.")
    }

    const target = accounts[idx]
    const isCurrentlyActiveAdmin =
      target.is_active && target.user.role === AccountRole.RoleAdmin
    const demotingAdmin =
      req.role !== undefined &&
      req.role !== null &&
      req.role !== AccountRole.RoleAdmin
    const deactivatingAdmin = req.is_active === false

    if (isCurrentlyActiveAdmin && (demotingAdmin || deactivatingAdmin)) {
      const activeAdminsCount = accounts.filter(
        (a) => a.is_active && a.user.role === AccountRole.RoleAdmin,
      ).length
      if (activeAdminsCount <= 1) {
        throw new Error(
          "LAST_ADMIN_PROTECTED: Cannot demote or deactivate the only active administrator.",
        )
      }
    }

    const updatedUser = new UserProfile({
      ...target.user,
      role: req.role ?? target.user.role,
      updated_at: new Date().toISOString(),
    })
    const updatedActive = req.is_active ?? target.is_active

    accounts[idx] = {
      ...target,
      user: updatedUser,
      is_active: updatedActive,
    }
    writeAccountsStorage(accounts)

    const session = readStorage()
    if (session?.id_user === updatedUser.id_user) {
      if (!updatedActive) {
        writeStorage(null)
      } else {
        writeStorage(updatedUser)
      }
    }

    return clone(updatedUser)
  }
}

class MockMediaAPI implements IMediaAPI {
  async uploadImage(
    category: MediaCategory,
    filename: string,
    bytes: number[],
  ): Promise<ImageUploadResponse> {
    await delay()
    requireActiveSession()

    if (!["avatar", "credentials", "word", "sense"].includes(category)) {
      throw new Error("invalid category; must be 'avatar', 'credentials', 'word', or 'sense'")
    }
    if (!bytes || bytes.length === 0) {
      throw new Error("Image file cannot be empty.")
    }
    if (bytes.length > 5 * 1024 * 1024) {
      throw new Error("Image file exceeds 5 MB limit.")
    }

    const lowerName = filename.toLowerCase()
    let mimeType = "image/webp"
    if (lowerName.endsWith(".png")) {
      mimeType = "image/png"
    } else if (lowerName.endsWith(".jpg") || lowerName.endsWith(".jpeg")) {
      mimeType = "image/jpeg"
    }

    const uint8 = new Uint8Array(bytes)
    const chunkSize = 0x8000
    let binary = ""
    for (let i = 0; i < uint8.length; i += chunkSize) {
      const slice = uint8.subarray(i, i + chunkSize)
      binary += String.fromCodePoint(...slice)
    }
    const dataUrl = `data:${mimeType};base64,${btoa(binary)}`

    return new ImageUploadResponse({
      url: dataUrl,
      category,
      mime_type: mimeType,
      size: bytes.length,
      bytes: bytes.length,
    })
  }
}

export class MockAdapter implements IPalabrarioAPI {
  readonly arena = new MockArenaAPI()
  readonly auth = new MockAuthAPI()
  readonly curation = new MockCurationAPI()
  readonly dictionary = new MockDictionaryAPI()
  readonly governance = new MockGovernanceAPI()
  readonly mastery = new MockMasteryAPI()
  readonly media = new MockMediaAPI()
  readonly studio = new MockStudioAPI()
}
