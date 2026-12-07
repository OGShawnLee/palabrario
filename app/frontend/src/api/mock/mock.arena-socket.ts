import type { ArenaRoomEvent } from "@/api/contract/arena.contract"
import {
  ArenaParticipant,
  ArenaQuestion,
  ArenaRoomState,
  Deck,
  InternalArenaQuestion,
  MatchPackage,
  MatchReplayDetail,
  MatchRoundReplay,
  MatchStatus,
  MatchSummary,
  ParticipantRoundAnswer,
  ParticipantRoundAttempt,
  RoundResultPayload,
  SenseDetail,
  UserProfile,
} from "@bindings/palabrario/pkg/models/index.js"
import { mockWords } from "./fixtures/words.fixture"

interface CuratedArenaSeed {
  id_sense: number
  lemma: string
  region_name: string
  part_of_speech: string
  short_definition: string
  definition: string
  example_sentence?: string
  image_url?: string
}

const CURATED_ARENA_BANK: CuratedArenaSeed[] = [
  {
    id_sense: 9001,
    lemma: "Chamba",
    region_name: "México",
    part_of_speech: "sustantivo femenino",
    short_definition: "Trabajo u ocupación laboral",
    definition: "Empleo, oficio o actividad remunerada que alguien desempeña.",
    example_sentence: "Conseguí una nueva ____ en el centro de la ciudad.",
  },
  {
    id_sense: 9002,
    lemma: "Fome",
    region_name: "Chile",
    part_of_speech: "adjetivo",
    short_definition: "Aburrido o falto de gracia",
    definition: "Que carece de interés, diversión o atractivo.",
    example_sentence: "La película de anoche estuvo muy ____ y nos fuimos temprano.",
  },
  {
    id_sense: 9003,
    lemma: "Parcero",
    region_name: "Colombia",
    part_of_speech: "sustantivo masculino",
    short_definition: "Amigo cercano o compañero de confianza",
    definition: "Persona con la que se mantiene una amistad estrecha y cotidiana.",
    example_sentence: "Mi ____ me ayudó a preparar la mudanza este fin de semana.",
  },
  {
    id_sense: 9004,
    lemma: "Laburo",
    region_name: "Argentina",
    part_of_speech: "sustantivo masculino",
    short_definition: "Trabajo o esfuerzo laboral diario",
    definition: "Ocupación o tarea profesional en el español rioplatense.",
    example_sentence: "Salgo del ____ a las seis y nos tomamos unos mates.",
  },
  {
    id_sense: 9005,
    lemma: "Chévere",
    region_name: "Venezuela",
    part_of_speech: "adjetivo",
    short_definition: "Muy bueno, agradable o excelente",
    definition: "Que resulta simpático, atractivo o de gran calidad.",
    example_sentence: "Qué ____ quedó la reunión con todos los amigos del barrio.",
  },
  {
    id_sense: 9006,
    lemma: "Jato",
    region_name: "Perú",
    part_of_speech: "sustantivo masculino",
    short_definition: "Casa o vivienda familiar",
    definition: "Domicilio o lugar donde vive una persona en el habla coloquial peruana.",
    example_sentence: "Hoy nos reunimos en mi ____ para estudiar juntos.",
  },
  {
    id_sense: 9007,
    lemma: "Curro",
    region_name: "España",
    part_of_speech: "sustantivo masculino",
    short_definition: "Trabajo o empleo cotidiano",
    definition: "Ocupación laboral remunerada en el registro coloquial peninsular.",
    example_sentence: "Tengo mucho ____ esta semana y casi no descanso.",
  },
  {
    id_sense: 9008,
    lemma: "Bochinche",
    region_name: "Cuba",
    part_of_speech: "sustantivo masculino",
    short_definition: "Alboroto, ruido o chisme animado",
    definition: "Escándalo o confusión causada por voces y risas en grupo.",
    example_sentence: "Se armó tremendo ____ cuando empezó la música en la plaza.",
  },
  {
    id_sense: 9009,
    lemma: "Cachai",
    region_name: "Chile",
    part_of_speech: "verbo",
    short_definition: "Entiendes o captas lo que digo",
    definition: "Forma coloquial de comprobar si el interlocutor comprende el mensaje.",
    example_sentence: "Primero estudiamos las tarjetas y luego jugamos, ¿____?",
  },
  {
    id_sense: 9010,
    lemma: "Vaina",
    region_name: "Colombia",
    part_of_speech: "sustantivo femenino",
    short_definition: "Cosa, asunto o situación cualquiera",
    definition: "Término comodín para referirse a un objeto, problema o hecho.",
    example_sentence: "No entiendo cómo funciona esta ____ todavía.",
  },
  {
    id_sense: 9011,
    lemma: "Pana",
    region_name: "República Dominicana",
    part_of_speech: "sustantivo común",
    short_definition: "Amigo leal y cercano",
    definition: "Compañero de confianza con quien se comparte trato afectuoso.",
    example_sentence: "Siempre puedes contar con tu ____ en los momentos difíciles.",
  },
  {
    id_sense: 9012,
    lemma: "Quilombo",
    region_name: "Argentina",
    part_of_speech: "sustantivo masculino",
    short_definition: "Lío, desorden o problema grande",
    definition: "Situación caótica o confusa de resolver.",
    example_sentence: "El tráfico de la avenida se volvió un ____ después de la lluvia.",
  },
  {
    id_sense: 9013,
    lemma: "Tiquismiquis",
    region_name: "España",
    part_of_speech: "adjetivo",
    short_definition: "Persona excesivamente delicada o exigente",
    definition: "Alguien que pone reparos por detalles mínimos o insignificantes.",
    example_sentence: "No seas tan ____ con la ortografía del borrador.",
  },
  {
    id_sense: 9014,
    lemma: "Cuate",
    region_name: "México",
    part_of_speech: "sustantivo masculino",
    short_definition: "Amigo íntimo o compañero",
    definition: "Persona con la que se tiene una relación cercana de amistad.",
    example_sentence: "Mi ____ me recomendó este restaurante de tacos.",
  },
  {
    id_sense: 9015,
    lemma: "Almendrón",
    region_name: "Cuba",
    part_of_speech: "sustantivo masculino",
    short_definition: "Automóvil clásico de mediados del siglo XX",
    definition: "Coche antiguo estadounidense usado frecuentemente como taxi colectivo.",
    example_sentence: "Tomamos un ____ por el Malecón al caer la tarde.",
  },
  {
    id_sense: 9016,
    lemma: "Chibolo",
    region_name: "Perú",
    part_of_speech: "sustantivo masculino",
    short_definition: "Niño o joven de poca edad",
    definition: "Persona joven o adolescente en el español coloquial peruano.",
    example_sentence: "Cuando era ____ jugaba fútbol todas las tardes en el parque.",
  },
  {
    id_sense: 9017,
    lemma: "Botija",
    region_name: "Uruguay",
    part_of_speech: "sustantivo común",
    short_definition: "Niño o muchacho joven",
    definition: "Término afectivo uruguayo para referirse a un chico o joven.",
    example_sentence: "Los ____ salieron corriendo apenas sonó el timbre.",
  },
  {
    id_sense: 9018,
    lemma: "Chamo",
    region_name: "Venezuela",
    part_of_speech: "sustantivo masculino",
    short_definition: "Chico, muchacho o joven",
    definition: "Forma coloquial de llamar a una persona joven o amigo.",
    example_sentence: "Ese ____ aprendió cinco dialectos en un solo semestre.",
  },
  {
    id_sense: 9019,
    lemma: "Pololo",
    region_name: "Chile",
    part_of_speech: "sustantivo masculino",
    short_definition: "Novio o pareja sentimental",
    definition: "Persona con la que se mantiene un noviazgo en el habla chilena.",
    example_sentence: "Invitó a su ____ a cenar empanadas el domingo.",
  },
  {
    id_sense: 9020,
    lemma: "Órale",
    region_name: "México",
    part_of_speech: "interjección",
    short_definition: "Expresión de acuerdo, ánimo o asombro",
    definition: "Interjección versátil para aceptar una propuesta o mostrar sorpresa.",
    example_sentence: "¡____, qué buena idea tuviste para practicar vocabulario!",
  },
]

interface BotPersona {
  id_user: string
  user_name: string
  name: string
  dialect_code: string
}

const BOT_PERSONAS: BotPersona[] = [
  {
    id_user: "bot-marianag",
    user_name: "marianag",
    name: "Mariana Gómez",
    dialect_code: "CO",
  },
  {
    id_user: "bot-paisa_parlante",
    user_name: "paisa_parlante",
    name: "Mateo Restrepo",
    dialect_code: "CO",
  },
  {
    id_user: "bot-andresv",
    user_name: "andresv",
    name: "Andrés Valdivia",
    dialect_code: "CL",
  },
  {
    id_user: "bot-diego_monterrey",
    user_name: "diego_monterrey",
    name: "Diego Garza",
    dialect_code: "MX",
  },
]

function shuffle<T>(items: T[]): T[] {
  const copy = [...items]
  for (let i = copy.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[copy[i], copy[j]] = [copy[j], copy[i]]
  }
  return copy
}

export function calculateRoundPoints(isCorrect: boolean, elapsedMs: number, roundTimeSec: number): number {
  if (!isCorrect || roundTimeSec <= 0) return 0
  const tMaxMs = roundTimeSec * 1000
  if (elapsedMs > tMaxMs) return 0
  const clamped = Math.max(0, Math.min(elapsedMs, tMaxMs))
  const pts = Math.floor(500 + 500 * (1 - clamped / tMaxMs))
  return Math.max(500, Math.min(1000, pts))
}

export function buildMockMatchQuestions(
  deck: Deck,
  totalRounds: number,
  roundTimeSec: number,
): InternalArenaQuestion[] {
  const rounds = Math.max(8, Math.min(20, totalRounds || 8))
  const timeSec = Math.max(10, Math.min(30, roundTimeSec || 15))

  const wordById = new Map(mockWords.map((w) => [w.id_word, w]))
  const pool: CuratedArenaSeed[] = []
  const seenSenseIds = new Set<number>()

  const pushSense = (sense: SenseDetail) => {
    if (seenSenseIds.has(sense.id_sense)) return
    seenSenseIds.add(sense.id_sense)
    const parentWord = wordById.get(sense.id_word)
    const lemma = parentWord?.lemma ?? `Término ${sense.id_sense}`
    const sentence = sense.examples?.[0]?.sentence
    const escaped = lemma.replace(/[.*+?^${}()|[\]\\]/g, String.raw`\$&`)
    const maskedSentence = sentence
      ? sentence.replace(new RegExp(escaped, "i"), "____")
      : undefined
    pool.push({
      id_sense: sense.id_sense,
      lemma,
      region_name: sense.region_name || "Hispanoamérica",
      part_of_speech: parentWord?.part_of_speech || "expresión",
      short_definition: sense.short_definition,
      definition: sense.definition,
      example_sentence: maskedSentence?.includes("____") ? maskedSentence : undefined,
      image_url: sense.image_url ?? undefined,
    })
  }

  for (const item of deck.items ?? []) {
    if (item.sense) {
      pushSense(item.sense)
    }
  }
  for (const word of mockWords) {
    for (const sense of word.senses ?? []) {
      pushSense(sense)
    }
  }
  for (const seed of CURATED_ARENA_BANK) {
    if (!seenSenseIds.has(seed.id_sense)) {
      seenSenseIds.add(seed.id_sense)
      pool.push(seed)
    }
  }

  const visualPool = Array.from(
    new Set(pool.map((s) => s.image_url).filter((url): url is string => Boolean(url && url.trim().length > 0))),
  )
  const selectedSeeds = shuffle(pool).slice(0, rounds)

  return selectedSeeds.map((seed, idx) => {
    const roundNumber = idx + 1
    const explanation = `En ${seed.region_name}, «${seed.lemma}» (${seed.part_of_speech}) significa: ${seed.definition}`

    // RN13: WORD_TO_IMAGE only when 4+ unique image assets exist in the pool and the sense has an image
    if (seed.image_url && visualPool.length >= 4 && idx % 4 === 3) {
      const distractors = shuffle(visualPool.filter((u) => u !== seed.image_url)).slice(0, 3)
      const options = shuffle([seed.image_url, ...distractors])
      return new InternalArenaQuestion({
        round_number: roundNumber,
        id_sense: seed.id_sense,
        lemma: seed.lemma,
        modality: "WORD_TO_IMAGE",
        prompt: `Selecciona la imagen que representa «${seed.lemma}» (${seed.region_name}).`,
        options,
        correct_option: seed.image_url,
        explanation,
        time_limit_secs: timeSec,
      })
    }

    const modalityCycle = idx % 3
    if (modalityCycle === 0) {
      const distractors = shuffle(
        pool.filter((other) => other.id_sense !== seed.id_sense && other.short_definition !== seed.short_definition),
      )
        .slice(0, 3)
        .map((other) => other.short_definition)
      const options = shuffle([seed.short_definition, ...distractors])
      return new InternalArenaQuestion({
        round_number: roundNumber,
        id_sense: seed.id_sense,
        lemma: seed.lemma,
        modality: "WORD_TO_DEFINITION",
        prompt: `¿Cuál es la definición correcta de «${seed.lemma}» (${seed.region_name})?`,
        options,
        correct_option: seed.short_definition,
        explanation,
        time_limit_secs: timeSec,
      })
    }

    if (modalityCycle === 1) {
      const distractors = shuffle(
        pool.filter((other) => other.id_sense !== seed.id_sense && other.lemma.toLowerCase() !== seed.lemma.toLowerCase()),
      )
        .slice(0, 3)
        .map((other) => other.lemma)
      const options = shuffle([seed.lemma, ...distractors])
      return new InternalArenaQuestion({
        round_number: roundNumber,
        id_sense: seed.id_sense,
        lemma: seed.lemma,
        modality: "DEFINITION_TO_WORD",
        prompt: `¿Qué término de ${seed.region_name} corresponde a: «${seed.short_definition}»?`,
        options,
        correct_option: seed.lemma,
        explanation,
        time_limit_secs: timeSec,
      })
    }

    const sentencePrompt =
      seed.example_sentence ??
      `Completa la expresión de ${seed.region_name}: «En la charla cotidiana usamos ____ para referirnos a ${seed.short_definition.toLowerCase()}.»`
    const distractors = shuffle(
      pool.filter((other) => other.id_sense !== seed.id_sense && other.lemma.toLowerCase() !== seed.lemma.toLowerCase()),
    )
      .slice(0, 3)
      .map((other) => other.lemma)
    const options = shuffle([seed.lemma, ...distractors])

    return new InternalArenaQuestion({
      round_number: roundNumber,
      id_sense: seed.id_sense,
      lemma: seed.lemma,
      modality: "SENTENCE_COMPLETION",
      prompt: sentencePrompt,
      options,
      correct_option: seed.lemma,
      explanation,
      time_limit_secs: timeSec,
    })
  })
}

interface InternalSimParticipant {
  participant: ArenaParticipant
  isBot: boolean
  correctCount: number
  totalTimeSpentMs: number
  attempts: ParticipantRoundAttempt[]
}

export interface ConnectMockRoomOptions {
  pkg: MatchPackage
  hostUserName?: string
  participantCount?: number
  onConsolidated?: (
    replay: MatchReplayDetail,
    xpEarned: number,
    rank: number,
    idMatch: string,
  ) => void
}

export class MockArenaSocket {
  private readonly eventListeners = new Set<(event: ArenaRoomEvent) => void>()
  private readonly closedListeners = new Set<(reason: string) => void>()
  private readonly timers = new Set<ReturnType<typeof setTimeout>>()

  private activePkg: MatchPackage | null = null
  private activeUserId: string | null = null
  private roomState: ArenaRoomState | null = null
  private readonly participants = new Map<string, InternalSimParticipant>()
  private roundStartedAt = 0
  private roundFinished = false
  private readonly roundAnswered = new Set<string>()
  private roundTimer: ReturnType<typeof setTimeout> | null = null
  private onConsolidated: ConnectMockRoomOptions["onConsolidated"] = undefined

  private scheduleTimer(fn: () => void, ms: number): ReturnType<typeof setTimeout> {
    const id = setTimeout(() => {
      this.timers.delete(id)
      fn()
    }, ms)
    this.timers.add(id)
    return id
  }

  private clearAllTimers(): void {
    if (this.roundTimer !== null) {
      clearTimeout(this.roundTimer)
      this.timers.delete(this.roundTimer)
      this.roundTimer = null
    }
    for (const id of this.timers) {
      clearTimeout(id)
    }
    this.timers.clear()
  }

  private emitEvent(event: ArenaRoomEvent): void {
    for (const cb of this.eventListeners) {
      cb(event)
    }
  }

  private emitClosed(reason: string): void {
    for (const cb of this.closedListeners) {
      cb(reason)
    }
  }

  private buildSortedLeaderboard(): ArenaParticipant[] {
    const sorted = Array.from(this.participants.values()).sort((a, b) => {
      if (b.participant.score !== a.participant.score) {
        return b.participant.score - a.participant.score
      }
      if (b.correctCount !== a.correctCount) {
        return b.correctCount - a.correctCount
      }
      return a.totalTimeSpentMs - b.totalTimeSpentMs
    })

    return sorted.map((entry, index) => {
      entry.participant.rank = index + 1
      return new ArenaParticipant(entry.participant)
    })
  }

  private broadcastRoomState(): void {
    if (!this.roomState) return
    this.roomState.participants = this.buildSortedLeaderboard()
    this.emitEvent({
      type: "ROOM_STATE",
      payload: new ArenaRoomState(this.roomState),
    })
  }

  connect(roomCode: string, user: UserProfile, opts: ConnectMockRoomOptions): Promise<void> {
    this.clearAllTimers()
    this.participants.clear()
    this.roundAnswered.clear()
    this.roundFinished = false

    const { pkg } = opts
    this.activePkg = pkg
    this.activeUserId = user.id_user
    this.onConsolidated = opts.onConsolidated

    const userIsHost =
      pkg.host_user_id === user.id_user ||
      pkg.host_user_id === "mock-host" ||
      opts.hostUserName === user.user_name

    this.participants.set(
      user.id_user,
      {
        participant: new ArenaParticipant({
          id_user: user.id_user,
          user_name: user.user_name,
          name: user.name,
          avatar_url: user.avatar_url ?? "",
          score: 0,
          rank: 1,
          is_host: userIsHost,
          is_ready: true,
          dialect_code: user.anchor_dialect,
          flag_emoji: "",
        }),
        isBot: false,
        correctCount: 0,
        totalTimeSpentMs: 0,
        attempts: [],
      },
    )

    const desiredBots = Math.max(2, Math.min(3, (opts.participantCount ?? 3) - 1))
    const selectedBots = BOT_PERSONAS.slice(0, desiredBots)
    selectedBots.forEach((bot, idx) => {
      const botIsHost = !userIsHost && idx === 0
      const botUserName = botIsHost && opts.hostUserName ? opts.hostUserName : bot.user_name
      this.participants.set(bot.id_user, {
        participant: new ArenaParticipant({
          id_user: bot.id_user,
          user_name: botUserName,
          name: bot.name,
          avatar_url: "",
          score: 0,
          rank: idx + 2,
          is_host: botIsHost,
          is_ready: true,
          dialect_code: bot.dialect_code,
          flag_emoji: "",
        }),
        isBot: true,
        correctCount: 0,
        totalTimeSpentMs: 0,
        attempts: [],
      })
    })

    this.roomState = new ArenaRoomState({
      room_code: roomCode,
      deck_id: pkg.id_deck,
      deck_title: pkg.deck_title,
      status: MatchStatus.MatchStatusWaiting,
      total_rounds: pkg.total_rounds,
      current_round: 0,
      round_time_sec: pkg.round_time_sec,
      participants: this.buildSortedLeaderboard(),
    })

    this.scheduleTimer(() => {
      this.broadcastRoomState()
      // If user joined a public room hosted by a bot, auto-start after 2.5s
      if (!userIsHost && this.roomState?.status === MatchStatus.MatchStatusWaiting) {
        this.scheduleTimer(() => {
          if (this.roomState?.status === MatchStatus.MatchStatusWaiting) {
            this.beginMatchSequence()
          }
        }, 2500)
      }
    }, 25)
    return Promise.resolve()
  }

  startMatch(): Promise<void> {
    if (!this.roomState || !this.activeUserId) {
      return Promise.reject(new Error("No active connection to the arena room."))
    }
    const me = this.participants.get(this.activeUserId)
    if (!me?.participant.is_host) {
      return Promise.reject(new Error("Only the room host can start the match."))
    }
    if (this.roomState.status !== MatchStatus.MatchStatusWaiting) {
      return Promise.resolve()
    }
    this.beginMatchSequence()
    return Promise.resolve()
  }

  private beginMatchSequence(): void {
    if (this.roomState?.status !== MatchStatus.MatchStatusWaiting) return
    this.roomState.status = MatchStatus.MatchStatusInProgress
    this.broadcastRoomState()
    this.emitEvent({
      type: "COUNTDOWN",
      payload: { seconds: 3 },
    })
    this.scheduleTimer(() => {
      this.startRound(1)
    }, 3000)
  }

  private startRound(roundNum: number): void {
    if (!this.roomState || !this.activePkg) return
    if (this.roomState.status !== MatchStatus.MatchStatusInProgress) return

    const q = this.activePkg.questions[roundNum - 1]
    if (!q) {
      this.finishMatch()
      return
    }

    this.roomState.current_round = roundNum
    this.roundFinished = false
    this.roundStartedAt = Date.now()
    this.roundAnswered.clear()

    // Never leak correct_option in QUESTION event
    this.emitEvent({
      type: "QUESTION",
      payload: new ArenaQuestion({
        round_number: q.round_number,
        modality: q.modality,
        prompt: q.prompt,
        options: [...q.options],
        explanation: q.explanation,
        time_limit_secs: this.roomState.round_time_sec,
      }),
    })

    const maxBotDelayMs = Math.max(1800, Math.min(this.roomState.round_time_sec * 650, 6500))
    for (const entry of this.participants.values()) {
      if (!entry.isBot) continue
      const delayMs = 900 + Math.floor(Math.random() * maxBotDelayMs)
      this.scheduleTimer(() => {
        if (this.roundFinished || this.roomState?.current_round !== roundNum) return
        const isCorrect = Math.random() < 0.72
        const wrongOptions = q.options.filter((opt) => opt !== q.correct_option)
        const chosen = isCorrect
          ? q.correct_option
          : wrongOptions[Math.floor(Math.random() * wrongOptions.length)] ?? q.options[0]
        this.recordParticipantAnswer(entry.participant.id_user, roundNum, chosen)
      }, delayMs)
    }

    this.roundTimer = this.scheduleTimer(() => {
      if (!this.roundFinished && this.roomState?.current_round === roundNum) {
        this.finishCurrentRound()
      }
    }, this.roomState.round_time_sec * 1000)
  }

  submitAnswer(roundNumber: number, selectedOption: string): Promise<void> {
    if (!this.roomState || !this.activeUserId) {
      return Promise.reject(new Error("No active connection to the arena room."))
    }
    if (this.roomState.status !== MatchStatus.MatchStatusInProgress) {
      return Promise.resolve()
    }
    this.recordParticipantAnswer(this.activeUserId, roundNumber, selectedOption)
    return Promise.resolve()
  }

  private recordParticipantAnswer(userId: string, roundNumber: number, selectedOption: string): void {
    if (!this.roomState || !this.activePkg || this.roundFinished) return
    if (roundNumber !== this.roomState.current_round) return
    if (this.roundAnswered.has(userId)) return

    const q = this.activePkg.questions[roundNumber - 1]
    const entry = this.participants.get(userId)
    if (!q || !entry) return

    this.roundAnswered.add(userId)
    const elapsedMs = Math.max(1, Date.now() - this.roundStartedAt)
    const isCorrect = selectedOption.trim() === q.correct_option.trim()
    const points = calculateRoundPoints(isCorrect, elapsedMs, this.roomState.round_time_sec)

    entry.participant.score += points
    entry.totalTimeSpentMs += elapsedMs
    if (isCorrect) {
      entry.correctCount += 1
    }
    entry.attempts.push(
      new ParticipantRoundAttempt({
        round_number: roundNumber,
        id_sense: q.id_sense,
        id_question: q.id_question ?? null,
        selected_option: selectedOption,
        is_correct: isCorrect,
        time_spent_ms: elapsedMs,
        points_earned: points,
      }),
    )

    if (this.roundAnswered.size >= this.participants.size) {
      this.finishCurrentRound()
    }
  }

  private finishCurrentRound(): void {
    if (!this.roomState || !this.activePkg || this.roundFinished) return
    this.roundFinished = true
    if (this.roundTimer !== null) {
      clearTimeout(this.roundTimer)
      this.timers.delete(this.roundTimer)
      this.roundTimer = null
    }

    const roundNum = this.roomState.current_round
    const q = this.activePkg.questions[roundNum - 1]
    if (!q) return

    const timeoutMs = this.roomState.round_time_sec * 1000
    for (const entry of this.participants.values()) {
      if (!this.roundAnswered.has(entry.participant.id_user)) {
        entry.totalTimeSpentMs += timeoutMs
        entry.attempts.push(
          new ParticipantRoundAttempt({
            round_number: roundNum,
            id_sense: q.id_sense,
            id_question: q.id_question ?? null,
            selected_option: "",
            is_correct: false,
            time_spent_ms: timeoutMs,
            points_earned: 0,
          }),
        )
      }
    }

    const leaderboard = this.buildSortedLeaderboard()
    this.roomState.participants = leaderboard

    this.emitEvent({
      type: "ROUND_RESULT",
      payload: new RoundResultPayload({
        round_number: roundNum,
        id_sense: q.id_sense,
        correct_option: q.correct_option,
        explanation: q.explanation,
        leaderboard,
      }),
    })

    if (roundNum < this.roomState.total_rounds) {
      this.scheduleTimer(() => {
        this.startRound(roundNum + 1)
      }, 3000)
    } else {
      this.scheduleTimer(() => {
        this.finishMatch()
      }, 3000)
    }
  }

  private finishMatch(): void {
    if (!this.roomState || !this.activePkg) return

    this.roomState.status = MatchStatus.MatchStatusFinished
    const podium = this.buildSortedLeaderboard()
    const winnerId = podium[0]?.id_user ?? null
    const finishedAt = new Date().toISOString()

    const summary = new MatchSummary({
      id_match: this.activePkg.id_match,
      room_code: this.activePkg.room_code,
      id_deck: this.activePkg.id_deck,
      deck_title: this.activePkg.deck_title,
      winner_user_id: winnerId,
      status: MatchStatus.MatchStatusFinished,
      total_rounds: this.activePkg.total_rounds,
      round_time_sec: this.activePkg.round_time_sec,
      podium,
      finished_at: finishedAt,
    })

    const rounds: MatchRoundReplay[] = this.activePkg.questions.map((q) => {
      const answers: ParticipantRoundAnswer[] = podium.map((p) => {
        const entry = this.participants.get(p.id_user)
        const att = entry?.attempts.find((a) => a.round_number === q.round_number)
        return new ParticipantRoundAnswer({
          id_user: p.id_user,
          user_name: p.user_name,
          name: p.name,
          avatar_url: p.avatar_url,
          dialect_code: p.dialect_code,
          flag_emoji: "",
          selected_option: att?.selected_option ?? "",
          is_correct: att?.is_correct ?? false,
          time_spent_ms: att?.time_spent_ms ?? this.activePkg!.round_time_sec * 1000,
          points_earned: att?.points_earned ?? 0,
        })
      })

      return new MatchRoundReplay({
        round_number: q.round_number,
        id_sense: q.id_sense,
        lemma: q.lemma || `Término ${q.id_sense}`,
        modality: q.modality,
        prompt: q.prompt,
        options: [...q.options],
        correct_option: q.correct_option,
        explanation: q.explanation,
        answers,
      })
    })

    const replay = new MatchReplayDetail({
      ...summary,
      rounds,
    })

    const meRank = podium.find((p) => p.id_user === this.activeUserId)?.rank ?? 4
    const xpByRank: Record<number, number> = { 1: 150, 2: 100, 3: 75 }
    const xpEarned = xpByRank[meRank] ?? 40

    this.onConsolidated?.(replay, xpEarned, meRank, this.activePkg.id_match)

    this.emitEvent({
      type: "PODIUM",
      payload: summary,
    })

    this.scheduleTimer(() => {
      this.clearAllTimers()
      this.activePkg = null
      this.roomState = null
      this.activeUserId = null
      this.participants.clear()
      this.emitClosed("Match finished.")
    }, 50)
  }

  leaveRoom(): Promise<void> {
    this.clearAllTimers()
    this.activePkg = null
    this.roomState = null
    this.activeUserId = null
    this.participants.clear()
    this.roundAnswered.clear()
    this.roundFinished = false
    return Promise.resolve()
  }

  onRoomEvent(callback: (event: ArenaRoomEvent) => void): () => void {
    this.eventListeners.add(callback)
    return () => {
      this.eventListeners.delete(callback)
    }
  }

  onRoomClosed(callback: (reason: string) => void): () => void {
    this.closedListeners.add(callback)
    return () => {
      this.closedListeners.delete(callback)
    }
  }
}
