import {
  AccountRole,
  ContentReport,
  EditorRequest,
  Example,
  InvitationTicket,
  RequestStatus,
  ReviewDecision,
  SemanticConcept,
  SenseApprovalVote,
  SenseQuorumDetail,
  SenseQuorumItem,
  UserProfile,
} from "@bindings/palabrario/pkg/models/index.js"
import { MOCK_DEMO_PASSWORD, type MockAccountRecord } from "./user.fixture"

export const MOCK_ADMIN_EMAIL = "admin@palabrario.org"

export const mockAdminProfile: UserProfile = new UserProfile({
  id_user: "00000000-0000-4000-8000-000000000007",
  email: MOCK_ADMIN_EMAIL,
  name: "Mateo Alarcón",
  user_name: "mateo_admin",
  avatar_url: null,
  anchor_dialect: "ES",
  total_xp: 12400,
  current_level: 13,
  current_streak: 42,
  longest_streak: 75,
  role: AccountRole.RoleAdmin,
  created_at: "2025-08-15T09:00:00.000Z",
  updated_at: "2026-03-08T10:00:00.000Z",
})

export const mockAdminAccountRecord: MockAccountRecord = {
  user: mockAdminProfile,
  password: MOCK_DEMO_PASSWORD,
  is_active: true,
}

export const mockSemanticConcepts: SemanticConcept[] = [
  new SemanticConcept({
    id_concept: 1,
    concept_key: "public_bus",
    universal_description: "Vehículo automotor de transporte público urbano e interurbano",
    linked_senses_count: 3,
  }),
  new SemanticConcept({
    id_concept: 2,
    concept_key: "infant_baby",
    universal_description: "Ser humano recién nacido o de muy corta edad",
    linked_senses_count: 2,
  }),
  new SemanticConcept({
    id_concept: 3,
    concept_key: "work_job",
    universal_description: "Empleo, oficio u ocupación laboral remunerada",
    linked_senses_count: 2,
  }),
  new SemanticConcept({
    id_concept: 4,
    concept_key: "street_market",
    universal_description: "Mercado ambulante tradicional al aire libre",
    linked_senses_count: 1,
  }),
  new SemanticConcept({
    id_concept: 5,
    concept_key: "close_friend",
    universal_description: "Amigo cercano o compañero de confianza",
    linked_senses_count: 2,
  }),
]

export const mockSenseQuorumDetails: SenseQuorumDetail[] = [
  new SenseQuorumDetail({
    proposal: new SenseQuorumItem({
      id_sense: 901,
      id_word: 102,
      lemma: "Chamba",
      part_of_speech: "sustantivo femenino",
      region_code: "MX",
      region_name: "México",
      flag_emoji: "",
      short_definition: "Trabajo, empleo u ocupación",
      definition:
        "Voz coloquial muy extendida en México y Centroamérica para referirse al empleo, puesto de trabajo o tarea remunerada.",
      cultural_note:
        "Proviene de la década de 1940, asociada a los trámites de trabajadores mexicanos en Estados Unidos ante la Chamber of Commerce.",
      image_url: null,
      cefr_level: "B1",
      usage_frequency: "EVERYDAY",
      is_taboo_or_vulgar: false,
      state: "PROPOSED",
      author_id: "00000000-0000-4000-8000-000000000004",
      author_user_name: "editora_andina",
      author_full_name: "Sofía Mendoza",
      approvals_count: 2,
      required_quorum: 3,
      created_at: "2026-03-04T15:20:00.000Z",
    }),
    examples: [
      new Example({
        id_example: 9101,
        id_sense: 901,
        sentence: "Por fin conseguí una chamba estable cerca de mi casa.",
        source: "Habla cotidiana · México",
      }),
      new Example({
        id_example: 9102,
        id_sense: 901,
        sentence: "Hoy tengo mucha chamba pendiente antes del viernes.",
        source: "Conversación laboral · México",
      }),
    ],
    votes: [
      new SenseApprovalVote({
        id_sense: 901,
        id_editor: "00000000-0000-4000-8000-000000000005",
        editor_user_name: "caribe_viva",
        editor_full_name: "Lucía Fernández",
        editor_dialect: "CU",
        decision: ReviewDecision.DecisionApprove,
        feedback_notes: "Definición precisa y nota etimológica bien documentada.",
        approved_at: "2026-03-05T09:10:00.000Z",
      }),
      new SenseApprovalVote({
        id_sense: 901,
        id_editor: "00000000-0000-4000-8000-000000000006",
        editor_user_name: "paisa_parlante",
        editor_full_name: "Sebastián Restrepo",
        editor_dialect: "CO",
        decision: ReviewDecision.DecisionApprove,
        feedback_notes: "Ejemplos claros y naturales.",
        approved_at: "2026-03-06T14:40:00.000Z",
      }),
    ],
  }),
  new SenseQuorumDetail({
    proposal: new SenseQuorumItem({
      id_sense: 902,
      id_word: 103,
      lemma: "Fome",
      part_of_speech: "adjetivo",
      region_code: "CL",
      region_name: "Chile",
      flag_emoji: "",
      short_definition: "Aburrido, soso o sin gracia",
      definition:
        "Dicho de una situación, espectáculo, persona o relato que resulta tedioso, poco entretenido o carente de interés.",
      cultural_note:
        "Es uno de los chilenismos más frecuentes en todos los registros coloquiales del país.",
      image_url: null,
      cefr_level: "B1",
      usage_frequency: "EVERYDAY",
      is_taboo_or_vulgar: false,
      state: "PROPOSED",
      author_id: "00000000-0000-4000-8000-000000000002",
      author_user_name: "valentina_ospina",
      author_full_name: "Valentina Ospina",
      approvals_count: 1,
      required_quorum: 3,
      created_at: "2026-03-06T11:00:00.000Z",
    }),
    examples: [
      new Example({
        id_example: 9103,
        id_sense: 902,
        sentence: "La película estuvo súper fome, casi me quedo dormido.",
        source: "Habla juvenil · Chile",
      }),
    ],
    votes: [
      new SenseApprovalVote({
        id_sense: 902,
        id_editor: "00000000-0000-4000-8000-000000000004",
        editor_user_name: "editora_andina",
        editor_full_name: "Sofía Mendoza",
        editor_dialect: "CO",
        decision: ReviewDecision.DecisionApprove,
        feedback_notes: "Excelente ejemplo de uso chileno.",
        approved_at: "2026-03-07T08:30:00.000Z",
      }),
    ],
  }),
  new SenseQuorumDetail({
    proposal: new SenseQuorumItem({
      id_sense: 903,
      id_word: 104,
      lemma: "Aparcero",
      part_of_speech: "sustantivo masculino",
      region_code: "CO",
      region_name: "Colombia",
      flag_emoji: "",
      short_definition: "Amigo cercano o compañero",
      definition:
        "Término afectuoso empleado en Colombia para designar a un amigo íntimo, colega o compañero de aventuras.",
      cultural_note:
        "En la región paisa suele acortarse a «parce» o «parcero» en el habla urbana cotidiana.",
      image_url: null,
      cefr_level: "B2",
      usage_frequency: "COMMON",
      is_taboo_or_vulgar: false,
      state: "PROPOSED",
      author_id: "00000000-0000-4000-8000-000000000002",
      author_user_name: "valentina_ospina",
      author_full_name: "Valentina Ospina",
      approvals_count: 0,
      required_quorum: 3,
      created_at: "2026-03-08T17:15:00.000Z",
    }),
    examples: [
      new Example({
        id_example: 9104,
        id_sense: 903,
        sentence: "Ese aparcero mío siempre llega puntual al café.",
        source: "Crónica urbana · Medellín",
      }),
    ],
    votes: [],
  }),
  new SenseQuorumDetail({
    proposal: new SenseQuorumItem({
      id_sense: 904,
      id_word: 105,
      lemma: "Boleta",
      part_of_speech: "adjetivo",
      region_code: "CO",
      region_name: "Colombia",
      flag_emoji: "",
      short_definition: "Exagerado, llamativo o vergonzoso",
      definition:
        "Expresión coloquial usada en Colombia para describir algo o alguien que llama la atención de manera excesiva o resulta embarazoso.",
      cultural_note:
        "Uso juvenil extendido en Bogotá y el Eje Cafetero; admite el sustantivo abstracto «boleteo».",
      image_url: null,
      cefr_level: "B2",
      usage_frequency: "SLANG",
      is_taboo_or_vulgar: false,
      state: "DRAFT",
      author_id: "00000000-0000-4000-8000-000000000002",
      author_user_name: "valentina_ospina",
      author_full_name: "Valentina Ospina",
      approvals_count: 0,
      required_quorum: 3,
      created_at: "2026-03-09T10:00:00.000Z",
    }),
    examples: [
      new Example({
        id_example: 9105,
        id_sense: 904,
        sentence: "Qué boleta llegar tarde justo el día de la presentación.",
        source: "Habla juvenil · Bogotá",
      }),
    ],
    votes: [],
  }),
]

export const mockSenseQuorumItems: SenseQuorumItem[] = mockSenseQuorumDetails.map(
  (detail) => detail.proposal,
)

export const mockContentReports: ContentReport[] = [
  new ContentReport({
    id_report: "rep-0000-0000-4000-8000-000000000001",
    id_reporter: "00000000-0000-4000-8000-000000000001",
    reporter_user_name: "camila_rojas",
    target_type: "SENSE",
    id_word: 101,
    id_sense: 201,
    id_example: null,
    target_preview: "Guagua (Cuba) — Autobús de transporte público",
    reason: "INACCURATE",
    details: "Conviene mencionar también su uso cotidiano en las Islas Canarias.",
    status: "PENDING",
    resolved_by: null,
    resolution_notes: null,
    created_at: "2026-03-07T16:00:00.000Z",
    resolved_at: null,
  }),
  new ContentReport({
    id_report: "rep-0000-0000-4000-8000-000000000002",
    id_reporter: "00000000-0000-4000-8000-000000000002",
    reporter_user_name: "valentina_ospina",
    target_type: "EXAMPLE",
    id_word: 101,
    id_sense: 202,
    id_example: 302,
    target_preview: "La guagua se quedó dormida en brazos de su mamá.",
    reason: "OTHER",
    details: "Ejemplo revisado y confirmado sin errores ortográficos.",
    status: "DISMISSED",
    resolved_by: "00000000-0000-4000-8000-000000000007",
    resolution_notes: "El ejemplo cumple con las normas de estilo.",
    created_at: "2026-03-02T10:30:00.000Z",
    resolved_at: "2026-03-03T09:00:00.000Z",
  }),
]

export const mockEditorRequests: EditorRequest[] = [
  new EditorRequest({
    id_request: "erq-0000-0000-4000-8000-000000000001",
    id_user: "00000000-0000-4000-8000-000000000005",
    user_name: "caribe_viva",
    user_full_name: "Lucía Fernández",
    user_email: "lucia@caribeviva.org",
    institution_name: "Instituto Caro y Cuervo",
    justification:
      "Investigadora en lexicografía caribeña interesada en documentar variantes antillanas y centroamericanas.",
    credentials_url: null,
    status: RequestStatus.RequestPending,
    reviewed_by: null,
    review_notes: null,
    created_at: "2026-03-08T08:45:00.000Z",
    resolved_at: null,
  }),
  new EditorRequest({
    id_request: "erq-0000-0000-4000-8000-000000000002",
    id_user: "00000000-0000-4000-8000-000000000002",
    user_name: "valentina_ospina",
    user_full_name: "Valentina Ospina",
    user_email: "silas@palabrario.org",
    institution_name: "Universidad de Antioquia",
    justification:
      "Profesora de lingüística hispánica y coordinadora de glosarios dialectales andinos.",
    credentials_url: null,
    status: RequestStatus.RequestApproved,
    reviewed_by: "00000000-0000-4000-8000-000000000007",
    review_notes: "Trayectoria académica verificada.",
    created_at: "2025-09-01T10:00:00.000Z",
    resolved_at: "2025-09-02T14:20:00.000Z",
  }),
]

export const mockInvitationTickets: InvitationTicket[] = [
  new InvitationTicket({
    id_ticket: "tkt-0000-0000-4000-8000-000000000001",
    code: "PAL-UNAM-2026",
    created_by: "00000000-0000-4000-8000-000000000007",
    granted_role: AccountRole.RoleEditor,
    institution_name: "Facultad de Filosofía y Letras UNAM",
    max_uses: 10,
    current_uses: 2,
    is_active: true,
    expires_at: "2027-01-01T00:00:00.000Z",
    created_at: "2026-01-15T12:00:00.000Z",
  }),
  new InvitationTicket({
    id_ticket: "tkt-0000-0000-4000-8000-000000000002",
    code: "PAL-CERVANTES-2026",
    created_by: "00000000-0000-4000-8000-000000000007",
    granted_role: AccountRole.RoleLearner,
    institution_name: "Instituto Cervantes",
    max_uses: 50,
    current_uses: 12,
    is_active: true,
    expires_at: null,
    created_at: "2026-02-01T09:00:00.000Z",
  }),
]
