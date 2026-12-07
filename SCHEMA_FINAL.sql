-- ==============================================================================
-- PALABRARIO - POSTGRESQL DDL COMPLETO CON FULL-TEXT SEARCH (FTS)
-- Motor: PostgreSQL 17
-- Extensiones: unaccent, pg_trgm (búsqueda difusa/trigramas)
-- Configuración de idioma: 'spanish' con tsvector indexado en GIN
-- ==============================================================================

-- ------------------------------------------------------------------------------
-- 1. EXTENSIONES INDISPENSABLES
-- ------------------------------------------------------------------------------
-- Soporte para ignorar acentos/tildes en español (ej. 'fácil' encuentra 'facil')
CREATE EXTENSION IF NOT EXISTS unaccent;
-- Soporte para autocompletado y tolerancia a errores tipográficos (fuzzy search)
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Configuración FTS en español insensible a acentos
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_ts_config WHERE cfgname = 'spanish_unaccent'
  ) THEN
    CREATE TEXT SEARCH CONFIGURATION spanish_unaccent (COPY = spanish);
    ALTER TEXT SEARCH CONFIGURATION spanish_unaccent
      ALTER MAPPING FOR hword, hword_part, word
      WITH unaccent, spanish_stem;
  END IF;
END $$;

-- ------------------------------------------------------------------------------
-- 2. TIPOS ENUMERADOS
-- ------------------------------------------------------------------------------
CREATE TYPE account_role AS ENUM ('LEARNER', 'EDITOR', 'ADMIN');
CREATE TYPE request_status AS ENUM ('PENDING', 'APPROVED', 'REJECTED');
CREATE TYPE word_gender AS ENUM ('MALE', 'FEMALE', 'NEUTRAL', 'AMBIGUOUS');
CREATE TYPE cefr_level AS ENUM ('A1', 'A2', 'B1', 'B2', 'C1', 'C2', 'NATIVO');
CREATE TYPE usage_frequency AS ENUM ('EVERYDAY', 'COMMON', 'RARE', 'SLANG', 'ARCHAIC');
CREATE TYPE review_state AS ENUM ('DRAFT', 'PROPOSED', 'APPROVED', 'HIDDEN');
CREATE TYPE review_decision AS ENUM ('APPROVE', 'REQUEST_CHANGES', 'REJECT');
CREATE TYPE report_target_type AS ENUM ('WORD', 'SENSE', 'EXAMPLE');
CREATE TYPE report_reason AS ENUM ('INACCURATE', 'OFFENSIVE_UNMARKED', 'SPAM_OR_VANDALISM', 'DUPLICATE', 'OTHER');
CREATE TYPE report_status AS ENUM ('PENDING', 'RESOLVED_HIDDEN', 'RESOLVED_AMENDED', 'DISMISSED');
CREATE TYPE mastery_stage AS ENUM ('NEW', 'LEARNING', 'REVIEWING', 'MASTERED');
CREATE TYPE xp_reason AS ENUM ('QUIZ_CORRECT', 'MATCH_WIN', 'DAILY_STREAK', 'DECK_COMPLETED', 'ACHIEVEMENT_UNLOCKED');
CREATE TYPE achievement_tier AS ENUM ('BRONZE', 'SILVER', 'GOLD', 'PLATINUM', 'DIAMOND');
CREATE TYPE achievement_category AS ENUM ('STREAK', 'COMPETITION', 'MASTERY', 'DIALECT_EXPLORER');
CREATE TYPE match_status AS ENUM ('WAITING', 'IN_PROGRESS', 'FINISHED');
CREATE TYPE question_type AS ENUM (
  'DEFINITION_TO_WORD',
  'WORD_TO_DEFINITION',
  'SENTENCE_COMPLETION',
  'REGIONAL_EQUIVALENT',
  'TONE_OR_REGISTER',
  'WORD_TO_IMAGE'
);

-- ------------------------------------------------------------------------------
-- 3. REGIONES Y DIALECTOS
-- ------------------------------------------------------------------------------
CREATE TABLE regions (
  id_region UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code VARCHAR(10) NOT NULL UNIQUE,         -- 'MX', 'ES', 'AR', 'CO', 'CL', 'CU', 'CAM', 'PAN'
  name VARCHAR(100) NOT NULL,
  parent_zone VARCHAR(100) NOT NULL,        -- 'Norteamérica', 'Rioplatense', 'Andina', 'Peninsular', 'Caribe'
  country_code VARCHAR(2),                  -- 'MX', 'ES', 'AR'
  flag_emoji VARCHAR(10) NOT NULL
);

-- ------------------------------------------------------------------------------
-- 4. CUENTAS, USUARIOS Y GOBERNANZA DE ACCESO (CU01, CU02, CU03, CU04)
-- ------------------------------------------------------------------------------
CREATE TABLE accounts (
  id_account UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email VARCHAR(255) NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role account_role NOT NULL DEFAULT 'LEARNER',
  is_active BOOLEAN NOT NULL DEFAULT true,
  token_version INTEGER NOT NULL DEFAULT 1 CHECK (token_version >= 1),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_accounts_email_lower ON accounts (LOWER(email));

CREATE TABLE refresh_tokens (
  id_token UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_account UUID NOT NULL REFERENCES accounts(id_account) ON DELETE CASCADE,
  token_hash CHAR(64) NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_refresh_tokens_account ON refresh_tokens(id_account);

CREATE TABLE users (
  id_user UUID PRIMARY KEY REFERENCES accounts(id_account) ON DELETE CASCADE,
  name VARCHAR(100) NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 100),
  user_name VARCHAR(50) NOT NULL UNIQUE CHECK (user_name ~ '^[a-z0-9][a-z0-9_-]{2,49}$'),
  avatar_url TEXT,
  anchor_dialect VARCHAR(10) NOT NULL DEFAULT 'MX' REFERENCES regions(code),

  -- Gamificación principal
  total_xp INTEGER NOT NULL DEFAULT 0,
  current_level INTEGER NOT NULL DEFAULT 1,
  current_streak INTEGER NOT NULL DEFAULT 0,
  longest_streak INTEGER NOT NULL DEFAULT 0,
  last_activity_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_users_user_name_lower ON users (LOWER(user_name));

-- CU02 & CU03: Solicitudes de acreditación para ascenso a Editor
CREATE TABLE editor_requests (
  id_request UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  institution_name VARCHAR(150) NOT NULL,
  justification TEXT NOT NULL,
  credentials_url TEXT NOT NULL,
  status request_status NOT NULL DEFAULT 'PENDING',
  reviewed_by UUID REFERENCES users(id_user) ON DELETE SET NULL,
  review_notes TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  resolved_at TIMESTAMPTZ
);

-- RN02: Un Aprendiz solo puede mantener una solicitud en estado PENDING a la vez
CREATE UNIQUE INDEX idx_unique_pending_editor_request
ON editor_requests(id_user)
WHERE status = 'PENDING';

-- CU04: Boletos de invitación institucionales o personales
CREATE TABLE invitation_tickets (
  id_ticket UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code VARCHAR(50) NOT NULL UNIQUE,
  created_by UUID NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
  granted_role account_role NOT NULL DEFAULT 'LEARNER',
  institution_name VARCHAR(150),
  max_uses INTEGER NOT NULL DEFAULT 1 CHECK (max_uses >= 1),
  current_uses INTEGER NOT NULL DEFAULT 0 CHECK (current_uses >= 0 AND current_uses <= max_uses),
  is_active BOOLEAN NOT NULL DEFAULT true,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ticket_redemptions (
  id_ticket UUID NOT NULL REFERENCES invitation_tickets(id_ticket) ON DELETE CASCADE,
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  redeemed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id_ticket, id_user)
);

-- ------------------------------------------------------------------------------
-- 5. NÚCLEO LÉXICO: WORDS, SENSES & EXAMPLES (CU05, CU06)
-- ------------------------------------------------------------------------------
CREATE TABLE words (
  id_word SERIAL PRIMARY KEY,
  lemma VARCHAR(100) NOT NULL,
  normalized_lemma VARCHAR(100) NOT NULL,   -- Minúsculas y sin acentos
  part_of_speech VARCHAR(50) NOT NULL,      -- 'sustantivo', 'verbo', 'modismo'
  gender word_gender DEFAULT 'NEUTRAL',
  etymology TEXT,

  -- El blurb estilo Vocabulary.com a nivel de palabra
  friendly_blurb TEXT,
  image_url TEXT,

  -- Región de origen endémica (null si es español panhispánico/general)
  id_origin_region UUID REFERENCES regions(id_region) ON DELETE SET NULL,

  -- Vector FTS generado automáticamente para búsquedas instantáneas
  search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('spanish_unaccent', coalesce(lemma, '')), 'A') ||
    setweight(to_tsvector('spanish_unaccent', coalesce(friendly_blurb, '')), 'B')
  ) STORED,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Índices de búsqueda para autocompletado y FTS
CREATE INDEX idx_words_search_vector ON words USING GIN(search_vector);
CREATE INDEX idx_words_normalized_trgm ON words USING GIN(normalized_lemma gin_trgm_ops);
CREATE INDEX idx_words_lemma_prefix ON words (normalized_lemma varchar_pattern_ops);

CREATE TABLE senses (
  id_sense SERIAL PRIMARY KEY,
  id_word INTEGER NOT NULL REFERENCES words(id_word) ON DELETE CASCADE,
  id_region UUID NOT NULL REFERENCES regions(id_region) ON DELETE RESTRICT,
  id_editor UUID NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,

  short_definition VARCHAR(255) NOT NULL,   -- Glosa rápida mostrada en el dropdown de búsqueda
  definition TEXT NOT NULL,
  is_primary BOOLEAN NOT NULL DEFAULT true,  -- Utilizado por el buscador y las trivias

  is_taboo_or_vulgar BOOLEAN NOT NULL DEFAULT false,
  cultural_note TEXT,
  image_url TEXT,

  cefr_level cefr_level DEFAULT 'B1',
  usage_frequency usage_frequency DEFAULT 'COMMON',
  state review_state NOT NULL DEFAULT 'DRAFT',

  -- Vector FTS para buscar directamente dentro de las definiciones de los sentidos
  sense_search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('spanish_unaccent', coalesce(short_definition, '')), 'A') ||
    setweight(to_tsvector('spanish_unaccent', coalesce(definition, '')), 'B') ||
    setweight(to_tsvector('spanish_unaccent', coalesce(cultural_note, '')), 'C')
  ) STORED,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_senses_search_vector ON senses USING GIN(sense_search_vector);
CREATE INDEX idx_senses_primary_lookup ON senses(id_word, is_primary) WHERE state = 'APPROVED';

CREATE TABLE examples (
  id_example SERIAL PRIMARY KEY,
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  id_editor UUID NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
  sentence TEXT NOT NULL,
  source VARCHAR(255),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ------------------------------------------------------------------------------
-- 6. EQUIVALENCIAS TRANSDIALECTALES (Heteronimia / ¿Cómo se dice allá?)
-- ------------------------------------------------------------------------------
CREATE TABLE semantic_concepts (
  id_concept SERIAL PRIMARY KEY,
  concept_key VARCHAR(100) NOT NULL UNIQUE, -- 'drinking_straw', 'popcorn', 'avocado'
  description TEXT NOT NULL
);

CREATE TABLE concept_mappings (
  id_concept INTEGER NOT NULL REFERENCES semantic_concepts(id_concept) ON DELETE CASCADE,
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  PRIMARY KEY (id_concept, id_sense)
);

-- ------------------------------------------------------------------------------
-- 7. GOBERNANZA COLABORATIVA Y MODERACIÓN (CU07, CU08, CU09)
-- ------------------------------------------------------------------------------
CREATE TABLE sense_approvals (
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  id_editor UUID NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
  decision review_decision NOT NULL DEFAULT 'APPROVE',
  feedback_notes TEXT,
  approved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id_sense, id_editor)
);

-- RN07 & RN06: Un editor no puede votar sobre su propia propuesta, y solo se votan sentidos en PROPOSED
CREATE OR REPLACE FUNCTION fn_prevent_self_approval()
RETURNS TRIGGER AS $$
DECLARE
  v_editor UUID;
  v_state review_state;
BEGIN
  SELECT id_editor, state INTO v_editor, v_state
  FROM senses
  WHERE id_sense = NEW.id_sense;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'Sentido no encontrado (%).', NEW.id_sense;
  END IF;

  IF v_state IS DISTINCT FROM 'PROPOSED' THEN
    RAISE EXCEPTION 'Regla RN06: Solo se pueden votar sentidos en estado PROPOSED (estado actual: %).', v_state;
  END IF;

  IF v_editor = NEW.id_editor THEN
    RAISE EXCEPTION 'Regla RN07: Un editor no puede emitir votos sobre su propia propuesta.';
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_prevent_self_approval
BEFORE INSERT OR UPDATE ON sense_approvals
FOR EACH ROW EXECUTE FUNCTION fn_prevent_self_approval();

-- RN06: Tras 3 aprobaciones de editores distintos sobre un sentido PROPOSED, se publica automáticamente
CREATE OR REPLACE FUNCTION fn_check_sense_approvals()
RETURNS TRIGGER AS $$
DECLARE
  approval_count INTEGER;
BEGIN
  SELECT count(*) INTO approval_count
  FROM sense_approvals
  WHERE id_sense = NEW.id_sense AND decision = 'APPROVE';

  IF approval_count >= 3 THEN
    UPDATE senses
    SET state = 'APPROVED', updated_at = now()
    WHERE id_sense = NEW.id_sense AND state = 'PROPOSED';
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_auto_approve_sense
AFTER INSERT OR UPDATE ON sense_approvals
FOR EACH ROW EXECUTE FUNCTION fn_check_sense_approvals();

-- CU09: Reportes de contenido léxico emitidos por la comunidad
CREATE TABLE content_reports (
  id_report UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_reporter UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  target_type report_target_type NOT NULL DEFAULT 'SENSE',
  id_word INTEGER REFERENCES words(id_word) ON DELETE CASCADE,
  id_sense INTEGER REFERENCES senses(id_sense) ON DELETE CASCADE,
  id_example INTEGER REFERENCES examples(id_example) ON DELETE CASCADE,
  reason report_reason NOT NULL,
  details TEXT NOT NULL,
  status report_status NOT NULL DEFAULT 'PENDING',
  resolved_by UUID REFERENCES users(id_user) ON DELETE SET NULL,
  resolution_notes TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  resolved_at TIMESTAMPTZ
);

CREATE INDEX idx_content_reports_status ON content_reports(status);

-- ------------------------------------------------------------------------------
-- 8. STUDIO: DECKS, COLECCIONES Y ELEMENTOS GUARDADOS (CU10, CU11)
-- ------------------------------------------------------------------------------
CREATE TABLE decks (
  id_deck SERIAL PRIMARY KEY,
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  title VARCHAR(150) NOT NULL,
  description TEXT,
  is_public BOOLEAN NOT NULL DEFAULT true,
  is_official BOOLEAN NOT NULL DEFAULT false,
  search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('spanish_unaccent', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('spanish_unaccent', coalesce(description, '')), 'B')
  ) STORED,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_decks_search_vector ON decks USING GIN(search_vector);

CREATE TABLE deck_items (
  id_deck INTEGER NOT NULL REFERENCES decks(id_deck) ON DELETE CASCADE,
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  sort_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (id_deck, id_sense)
);

-- Suscripción/Guardado de Barajas Públicas en el Studio de otros miembros
CREATE TABLE saved_decks (
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  id_deck INTEGER NOT NULL REFERENCES decks(id_deck) ON DELETE CASCADE,
  saved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id_user, id_deck)
);

CREATE TABLE collections (
  id_collection SERIAL PRIMARY KEY,
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  title VARCHAR(150) NOT NULL,
  description TEXT,
  is_public BOOLEAN NOT NULL DEFAULT true,
  is_featured BOOLEAN NOT NULL DEFAULT false,
  is_official BOOLEAN NOT NULL DEFAULT false,
  search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('spanish_unaccent', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('spanish_unaccent', coalesce(description, '')), 'B')
  ) STORED,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_collections_search_vector ON collections USING GIN(search_vector);

CREATE TABLE collection_decks (
  id_collection INTEGER NOT NULL REFERENCES collections(id_collection) ON DELETE CASCADE,
  id_deck INTEGER NOT NULL REFERENCES decks(id_deck) ON DELETE CASCADE,
  sort_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (id_collection, id_deck)
);

-- Suscripción/Guardado de Colecciones Públicas en el Studio de otros miembros (CU11 1a)
CREATE TABLE saved_collections (
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  id_collection INTEGER NOT NULL REFERENCES collections(id_collection) ON DELETE CASCADE,
  saved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id_user, id_collection)
);

-- ------------------------------------------------------------------------------
-- 9. MOTOR DE APRENDIZAJE (Mastery / SM-2) (CU12, CU13)
-- ------------------------------------------------------------------------------
CREATE TABLE user_mastery (
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  progress_stage mastery_stage NOT NULL DEFAULT 'NEW',
  mastery_percentage REAL NOT NULL DEFAULT 0.0,
  consecutive_correct INTEGER NOT NULL DEFAULT 0,
  times_reviewed INTEGER NOT NULL DEFAULT 0,
  
  -- Algoritmo matemático SuperMemo SM-2
  easiness_factor REAL NOT NULL DEFAULT 2.5,
  current_interval_days INTEGER NOT NULL DEFAULT 1,
  
  next_review_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_reviewed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id_user, id_sense)
);

CREATE INDEX idx_user_mastery_due_review ON user_mastery(id_user, next_review_at);

CREATE TABLE study_rounds (
  id_round UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  id_deck INTEGER REFERENCES decks(id_deck) ON DELETE SET NULL,
  mode VARCHAR(20) NOT NULL DEFAULT 'DUE' CHECK (mode IN ('DUE', 'PRACTICE')),
  total_questions INTEGER NOT NULL CHECK (total_questions >= 1),
  correct_first_try INTEGER NOT NULL DEFAULT 0,
  current_chain INTEGER NOT NULL DEFAULT 0,
  best_chain INTEGER NOT NULL DEFAULT 0,
  redeemed_count INTEGER NOT NULL DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'IN_PROGRESS' CHECK (status IN ('IN_PROGRESS', 'COMPLETED')),
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at TIMESTAMPTZ
);

CREATE INDEX idx_study_rounds_user_status ON study_rounds(id_user, status, started_at DESC);

CREATE TABLE study_round_items (
  id_round UUID NOT NULL REFERENCES study_rounds(id_round) ON DELETE CASCADE,
  item_order SMALLINT NOT NULL CHECK (item_order >= 1),
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  modality question_type NOT NULL,
  prompt TEXT NOT NULL,
  options_json JSONB NOT NULL DEFAULT '[]'::jsonb,
  correct_answer TEXT NOT NULL,
  accepts_typed_input BOOLEAN NOT NULL DEFAULT false,
  hint_text TEXT NOT NULL DEFAULT '',
  explanation TEXT NOT NULL DEFAULT '',
  was_due BOOLEAN NOT NULL DEFAULT true,
  prev_stage mastery_stage NOT NULL DEFAULT 'NEW',
  prev_mastery_percentage REAL NOT NULL DEFAULT 0.0,
  is_answered BOOLEAN NOT NULL DEFAULT false,
  answered_correctly BOOLEAN NOT NULL DEFAULT false,
  used_hint BOOLEAN NOT NULL DEFAULT false,
  was_redeemed BOOLEAN NOT NULL DEFAULT false,
  time_spent_ms INTEGER NOT NULL DEFAULT 0,
  xp_awarded INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (id_round, item_order),
  CONSTRAINT uq_study_round_sense UNIQUE (id_round, id_sense)
);

CREATE INDEX idx_study_round_items_round ON study_round_items(id_round, item_order);

-- ------------------------------------------------------------------------------
-- 10. GAMIFICACIÓN: LEDGER DE XP Y LOGROS (CU12, CU13, CU16)
-- ------------------------------------------------------------------------------
CREATE TABLE xp_transactions (
  id_transaction UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  amount_xp INTEGER NOT NULL,
  reason xp_reason NOT NULL,
  metadata_id VARCHAR(100),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_xp_transactions_user ON xp_transactions(id_user, created_at DESC);

CREATE TABLE achievements (
  id_achievement SERIAL PRIMARY KEY,
  slug VARCHAR(100) NOT NULL UNIQUE,
  title VARCHAR(150) NOT NULL,
  description TEXT NOT NULL,
  badge_icon_url TEXT,
  xp_reward INTEGER NOT NULL DEFAULT 100,
  tier achievement_tier NOT NULL DEFAULT 'BRONZE',
  category achievement_category NOT NULL,
  is_repeatable BOOLEAN NOT NULL DEFAULT true,
  milestones_json JSONB NOT NULL DEFAULT '[{"target":1,"tier":"BRONZE","xp_bonus":100}]'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE user_achievements (
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  id_achievement INTEGER NOT NULL REFERENCES achievements(id_achievement) ON DELETE CASCADE,
  unlocked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  times_earned INTEGER NOT NULL DEFAULT 1 CHECK (times_earned >= 0),
  progress_current INTEGER NOT NULL DEFAULT 1 CHECK (progress_current >= 0),
  current_tier achievement_tier NOT NULL DEFAULT 'BRONZE',
  first_earned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_earned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id_user, id_achievement)
);

-- ------------------------------------------------------------------------------
-- 11. BANCO DE PREGUNTAS CURADAS Y ARENA MULTIJUGADOR EN TIEMPO REAL (CU14, CU15, CU16)
-- ------------------------------------------------------------------------------
CREATE TABLE questions (
  id_question SERIAL PRIMARY KEY,
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  id_editor UUID NOT NULL REFERENCES users(id_user) ON DELETE RESTRICT,
  type question_type NOT NULL,
  prompt TEXT NOT NULL,
  custom_distractors JSONB NOT NULL,       -- Array JSON de 3 distractores: ["pitillo", "bombilla", "pajita"]
  explanation TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE matches (
  id_match UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_deck INTEGER NOT NULL REFERENCES decks(id_deck) ON DELETE CASCADE,
  host_user_id UUID REFERENCES users(id_user) ON DELETE SET NULL,
  room_code VARCHAR(10) NOT NULL UNIQUE,
  status match_status NOT NULL DEFAULT 'WAITING',
  winner_user_id UUID REFERENCES users(id_user) ON DELETE SET NULL,
  is_public BOOLEAN NOT NULL DEFAULT true,
  total_rounds INTEGER NOT NULL DEFAULT 8 CHECK (total_rounds BETWEEN 8 AND 20),
  round_time_sec INTEGER NOT NULL DEFAULT 15 CHECK (round_time_sec BETWEEN 10 AND 30),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at TIMESTAMPTZ
);

-- Registro relacional en 3NF de las rondas generadas al abrir una partida (CU14 / CU16 Replay)
CREATE TABLE match_rounds (
  id_match UUID NOT NULL REFERENCES matches(id_match) ON DELETE CASCADE,
  round_number SMALLINT NOT NULL CHECK (round_number >= 1),
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  id_question INTEGER REFERENCES questions(id_question) ON DELETE SET NULL,
  modality question_type NOT NULL DEFAULT 'WORD_TO_DEFINITION',
  prompt TEXT NOT NULL,
  option_a TEXT NOT NULL,
  option_b TEXT NOT NULL,
  option_c TEXT NOT NULL,
  option_d TEXT NOT NULL,
  correct_option TEXT NOT NULL,
  explanation TEXT NOT NULL,
  PRIMARY KEY (id_match, round_number)
);

CREATE TABLE match_participants (
  id_match UUID NOT NULL REFERENCES matches(id_match) ON DELETE CASCADE,
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  score INTEGER NOT NULL DEFAULT 0,
  final_rank INTEGER NOT NULL DEFAULT 0,
  correct_answers INTEGER NOT NULL DEFAULT 0,
  total_time_spent_ms INTEGER NOT NULL DEFAULT 0,
  xp_earned INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (id_match, id_user)
);

-- Registro de intentos individuales (CU12) y desglose por ronda en partidas de Arena (CU16 Replay)
CREATE TABLE quiz_attempts (
  id_attempt UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_user UUID NOT NULL REFERENCES users(id_user) ON DELETE CASCADE,
  id_sense INTEGER NOT NULL REFERENCES senses(id_sense) ON DELETE CASCADE,
  id_question INTEGER REFERENCES questions(id_question) ON DELETE SET NULL,
  id_match UUID REFERENCES matches(id_match) ON DELETE CASCADE,
  round_number SMALLINT,
  selected_option TEXT NOT NULL,
  is_correct BOOLEAN NOT NULL,
  quality_rating SMALLINT CHECK (quality_rating BETWEEN 0 AND 5),
  time_spent_ms INTEGER NOT NULL,
  points_earned INTEGER NOT NULL DEFAULT 0,
  answered_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  FOREIGN KEY (id_match, round_number) REFERENCES match_rounds(id_match, round_number) ON DELETE CASCADE,
  CONSTRAINT uq_match_round_user_attempt UNIQUE (id_match, round_number, id_user)
);

CREATE INDEX idx_quiz_attempts_match_round ON quiz_attempts(id_match, round_number);

-- ==============================================================================
-- 13. VISTA Y FUNCIÓN OPTIMIZADA DE BÚSQUEDA (ESTILO VOCABULARY.COM)
-- ==============================================================================

-- Función rápida para el dropdown del autocompletado Master-Detail (sin duplicados)
CREATE OR REPLACE FUNCTION search_vocabulary_dropdown(
  search_query TEXT,
  user_dialect VARCHAR DEFAULT 'MX',
  max_results INT DEFAULT 6
)
RETURNS TABLE (
  id_word INT,
  lemma VARCHAR,
  short_definition VARCHAR,
  flag_emoji VARCHAR,
  similarity REAL
) AS $$
  WITH matched_words AS (
    SELECT
      w.id_word,
      w.lemma,
      w.normalized_lemma,
      similarity(w.normalized_lemma, unaccent(lower(search_query))) AS sim
    FROM words w
    WHERE
      search_query IS NOT NULL AND length(trim(search_query)) > 0 AND (
        w.normalized_lemma ILIKE unaccent(lower(search_query)) || '%'
        OR w.search_vector @@ plainto_tsquery('spanish_unaccent', search_query)
        OR similarity(w.normalized_lemma, unaccent(lower(search_query))) > 0.25
      )
    ORDER BY
      w.normalized_lemma LIKE unaccent(lower(search_query)) || '%' DESC,
      sim DESC,
      w.lemma ASC
    LIMIT 15
  ),
  distinct_words AS (
    SELECT DISTINCT ON (mw.id_word)
      mw.id_word,
      mw.lemma,
      mw.normalized_lemma,
      coalesce(s.short_definition, 'Sin definición corta') AS short_definition,
      coalesce(r.flag_emoji, '🌐') AS flag_emoji,
      mw.sim AS similarity
    FROM matched_words mw
    LEFT JOIN senses s ON s.id_word = mw.id_word AND s.state = 'APPROVED'
    LEFT JOIN regions r ON r.id_region = s.id_region
    ORDER BY
      mw.id_word,
      (r.code = user_dialect) DESC NULLS LAST,
      s.is_primary DESC
  )
  SELECT
    dw.id_word,
    dw.lemma,
    dw.short_definition,
    dw.flag_emoji,
    dw.similarity
  FROM distinct_words dw
  ORDER BY
    dw.normalized_lemma LIKE unaccent(lower(search_query)) || '%' DESC,
    dw.similarity DESC,
    dw.lemma ASC
  LIMIT max_results;
$$ LANGUAGE sql STABLE;

-- ==============================================================================
-- 14. DATOS SEMILLA DETERMINÍSTICOS (SEEDS)
-- ==============================================================================

-- 1. Regiones Dialectales
INSERT INTO regions (id_region, code, name, parent_zone, country_code, flag_emoji) VALUES
('a1111111-0000-0000-0000-000000000001', 'MX', 'México', 'Norteamérica', 'MX', '🇲🇽'),
('a1111111-0000-0000-0000-000000000002', 'ES', 'España', 'Peninsular', 'ES', '🇪🇸'),
('a1111111-0000-0000-0000-000000000003', 'AR', 'Argentina', 'Rioplatense', 'AR', '🇦🇷'),
('a1111111-0000-0000-0000-000000000004', 'CO', 'Colombia', 'Andina', 'CO', '🇨🇴'),
('a1111111-0000-0000-0000-000000000005', 'CL', 'Chile', 'Cono Sur', 'CL', '🇨🇱'),
('a1111111-0000-0000-0000-000000000006', 'CU', 'Cuba', 'Caribe', 'CU', '🇨🇺'),
('a1111111-0000-0000-0000-000000000007', 'CAM', 'Centroamérica', 'Centroamérica', NULL, '🌎'),
('a1111111-0000-0000-0000-000000000008', 'PAN', 'Panhispánico', 'General', NULL, '🌐')
ON CONFLICT (code) DO NOTHING;

-- 8. Catálogo de Logros (Achievements)
INSERT INTO achievements (id_achievement, slug, title, description, badge_icon_url, xp_reward, tier, category, is_repeatable, milestones_json) VALUES
(1, 'primeros_pasos', 'First Steps', 'Complete your first solo study round or lexical review.', 'badge_steps', 50, 'BRONZE', 'MASTERY', false, '[{"target":1,"tier":"BRONZE","xp_bonus":50}]'::jsonb),
(2, 'chilango_master', 'Regional Specialist', 'Master senses within a single Spanish-speaking region.', 'badge_region', 100, 'BRONZE', 'DIALECT_EXPLORER', true, '[{"target":5,"tier":"BRONZE","xp_bonus":100},{"target":15,"tier":"SILVER","xp_bonus":250},{"target":40,"tier":"GOLD","xp_bonus":500},{"target":100,"tier":"DIAMOND","xp_bonus":1200}]'::jsonb),
(3, 'ojo_critico', 'Arena Contender', 'Complete live multiplayer matches in the Arena.', 'badge_arena', 150, 'BRONZE', 'COMPETITION', true, '[{"target":1,"tier":"BRONZE","xp_bonus":150},{"target":5,"tier":"SILVER","xp_bonus":300},{"target":15,"tier":"GOLD","xp_bonus":600},{"target":50,"tier":"DIAMOND","xp_bonus":1500}]'::jsonb)
ON CONFLICT (slug) DO UPDATE SET
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  badge_icon_url = EXCLUDED.badge_icon_url,
  xp_reward = EXCLUDED.xp_reward,
  tier = EXCLUDED.tier,
  category = EXCLUDED.category,
  is_repeatable = EXCLUDED.is_repeatable,
  milestones_json = EXCLUDED.milestones_json;

SELECT setval(
  pg_get_serial_sequence('achievements', 'id_achievement'),
  COALESCE((SELECT MAX(id_achievement) FROM achievements), 1),
  (SELECT COUNT(*) > 0 FROM achievements)
);

INSERT INTO achievements (slug, title, description, badge_icon_url, xp_reward, tier, category, is_repeatable, milestones_json) VALUES
('answer_chain_5', 'Sharp Chain', 'Hit a chain of 5 consecutive correct answers in a study round.', 'badge_chain_5', 75, 'BRONZE', 'STREAK', true, '[{"target":1,"tier":"BRONZE","xp_bonus":75},{"target":5,"tier":"SILVER","xp_bonus":175},{"target":25,"tier":"GOLD","xp_bonus":450},{"target":100,"tier":"DIAMOND","xp_bonus":1000}]'::jsonb),
('answer_chain_10', 'Unbroken Run', 'Hit a chain of 10 consecutive correct answers in a study round.', 'badge_chain_10', 150, 'SILVER', 'STREAK', true, '[{"target":1,"tier":"SILVER","xp_bonus":150},{"target":5,"tier":"GOLD","xp_bonus":350},{"target":20,"tier":"PLATINUM","xp_bonus":750},{"target":50,"tier":"DIAMOND","xp_bonus":1500}]'::jsonb),
('daily_streak', 'Daily Discipline', 'Maintain consecutive days of active study or Arena play.', 'badge_daily_streak', 100, 'BRONZE', 'STREAK', true, '[{"target":3,"tier":"BRONZE","xp_bonus":100},{"target":7,"tier":"SILVER","xp_bonus":250},{"target":30,"tier":"GOLD","xp_bonus":750},{"target":100,"tier":"DIAMOND","xp_bonus":2000}]'::jsonb),
('sense_mastered', 'Wordsmith', 'Promote lexical senses to the MASTERED stage.', 'badge_mastery', 100, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":100},{"target":10,"tier":"SILVER","xp_bonus":250},{"target":50,"tier":"GOLD","xp_bonus":600},{"target":150,"tier":"DIAMOND","xp_bonus":1500}]'::jsonb),
('clean_sweep', 'Clean Sweep', 'Complete a study round of at least 5 questions with 100% first-try accuracy.', 'badge_clean_sweep', 100, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":100},{"target":5,"tier":"SILVER","xp_bonus":250},{"target":20,"tier":"GOLD","xp_bonus":600},{"target":50,"tier":"PLATINUM","xp_bonus":1200}]'::jsonb),
('redemption_arc', 'Second Wind', 'Redeem missed senses correctly before the round ends.', 'badge_redemption', 60, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":60},{"target":10,"tier":"SILVER","xp_bonus":180},{"target":30,"tier":"GOLD","xp_bonus":450},{"target":100,"tier":"PLATINUM","xp_bonus":900}]'::jsonb),
('dialect_bridge', 'Dialect Bridge', 'Solve cross-regional equivalent challenges linking two Spanish varieties.', 'badge_dialect_bridge', 100, 'BRONZE', 'DIALECT_EXPLORER', true, '[{"target":1,"tier":"BRONZE","xp_bonus":100},{"target":5,"tier":"SILVER","xp_bonus":250},{"target":20,"tier":"GOLD","xp_bonus":550},{"target":50,"tier":"DIAMOND","xp_bonus":1200}]'::jsonb),
('polyglot_explorer', 'Pan-Hispanic Atlas', 'Study senses spanning distinct Spanish-speaking regions.', 'badge_atlas', 100, 'BRONZE', 'DIALECT_EXPLORER', true, '[{"target":2,"tier":"BRONZE","xp_bonus":100},{"target":4,"tier":"SILVER","xp_bonus":250},{"target":6,"tier":"GOLD","xp_bonus":500},{"target":8,"tier":"DIAMOND","xp_bonus":1000}]'::jsonb),
('deck_finisher', 'Deck Finisher', 'Finish complete solo study rounds.', 'badge_deck_finisher', 75, 'BRONZE', 'MASTERY', true, '[{"target":1,"tier":"BRONZE","xp_bonus":75},{"target":5,"tier":"SILVER","xp_bonus":200},{"target":25,"tier":"GOLD","xp_bonus":500},{"target":100,"tier":"DIAMOND","xp_bonus":1200}]'::jsonb)
ON CONFLICT (slug) DO UPDATE SET
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  badge_icon_url = EXCLUDED.badge_icon_url,
  xp_reward = EXCLUDED.xp_reward,
  tier = EXCLUDED.tier,
  category = EXCLUDED.category,
  is_repeatable = EXCLUDED.is_repeatable,
  milestones_json = EXCLUDED.milestones_json;

-- 9. Sincronización Dinámica de Secuencias SERIAL (100% agnóstica a cambios de esquema)
DO $$
DECLARE
  rec RECORD;
  max_id BIGINT;
  has_rows BOOLEAN;
BEGIN
  FOR rec IN
    SELECT
      n.nspname AS schema_name,
      t.relname AS table_name,
      a.attname AS column_name,
      pg_get_serial_sequence(format('%I.%I', n.nspname, t.relname), a.attname) AS seq_name
    FROM pg_class t
    JOIN pg_namespace n ON n.oid = t.relnamespace
    JOIN pg_attribute a ON a.attrelid = t.oid
    WHERE n.nspname = 'public'
      AND t.relkind = 'r'
      AND a.attnum > 0
      AND NOT a.attisdropped
      AND pg_get_serial_sequence(format('%I.%I', n.nspname, t.relname), a.attname) IS NOT NULL
  LOOP
    EXECUTE format('SELECT COALESCE(MAX(%I), 1), COUNT(*) > 0 FROM %I.%I', rec.column_name, rec.schema_name, rec.table_name)
      INTO max_id, has_rows;
    PERFORM setval(rec.seq_name, max_id, has_rows);
  END LOOP;
END $$;
