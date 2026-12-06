-- ==============================================================================
-- MOTOR DE APRENDIZAJE SM-2, MAESTRÍA Y GAMIFICACIÓN (CU12, CU13)
-- ==============================================================================

-- 1. Recuperar Tarjetas de Sesión de Estudio por Baraja
-- name: GetStudySessionCardsByDeck :many
SELECT 
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    r.flag_emoji,
    s.short_definition,
    s.definition,
    s.cultural_note,
    s.image_url,
    w.friendly_blurb,
    w.etymology,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar,
    um.id_user AS mastery_user_id,
    coalesce(um.progress_stage::TEXT, 'NEW') AS progress_stage,
    coalesce(um.mastery_percentage, 0.0)::REAL AS mastery_percentage,
    coalesce(um.consecutive_correct, 0)::INT AS consecutive_correct,
    coalesce(um.times_reviewed, 0)::INT AS times_reviewed,
    coalesce(um.easiness_factor, 2.5)::REAL AS easiness_factor,
    coalesce(um.current_interval_days, 1)::INT AS current_interval_days,
    coalesce(um.next_review_at, now()) AS next_review_at,
    coalesce(um.last_reviewed_at, now()) AS last_reviewed_at
FROM deck_items di
JOIN senses s ON s.id_sense = di.id_sense
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
LEFT JOIN user_mastery um ON um.id_sense = s.id_sense AND um.id_user = @user_id
WHERE di.id_deck = @deck_id
  AND s.state = 'APPROVED'
  AND (um.id_user IS NULL OR um.next_review_at <= now())
ORDER BY COALESCE(um.next_review_at, '1970-01-01'::timestamptz) ASC, di.sort_order ASC
LIMIT @limit_val;

-- 2. Conteo de Tarjetas Pendientes de Estudio por Baraja
-- name: CountDueStudySessionCardsByDeck :one
SELECT count(*)::INT
FROM deck_items di
JOIN senses s ON s.id_sense = di.id_sense
LEFT JOIN user_mastery um ON um.id_sense = s.id_sense AND um.id_user = @user_id
WHERE di.id_deck = @deck_id
  AND s.state = 'APPROVED'
  AND (um.id_user IS NULL OR um.next_review_at <= now());

-- 3. Recuperar Tarjetas de Sesión de Estudio de Todo el Studio (Propias + Guardadas)
-- name: GetStudySessionCardsAll :many
SELECT DISTINCT ON (s.id_sense)
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    r.flag_emoji,
    s.short_definition,
    s.definition,
    s.cultural_note,
    s.image_url,
    w.friendly_blurb,
    w.etymology,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar,
    um.id_user AS mastery_user_id,
    coalesce(um.progress_stage::TEXT, 'NEW') AS progress_stage,
    coalesce(um.mastery_percentage, 0.0)::REAL AS mastery_percentage,
    coalesce(um.consecutive_correct, 0)::INT AS consecutive_correct,
    coalesce(um.times_reviewed, 0)::INT AS times_reviewed,
    coalesce(um.easiness_factor, 2.5)::REAL AS easiness_factor,
    coalesce(um.current_interval_days, 1)::INT AS current_interval_days,
    coalesce(um.next_review_at, now()) AS next_review_at,
    coalesce(um.last_reviewed_at, now()) AS last_reviewed_at
FROM decks d
JOIN deck_items di ON di.id_deck = d.id_deck
JOIN senses s ON s.id_sense = di.id_sense
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
LEFT JOIN saved_decks sd ON sd.id_deck = d.id_deck AND sd.id_user = @user_id
LEFT JOIN user_mastery um ON um.id_sense = s.id_sense AND um.id_user = @user_id
WHERE (d.id_user = @user_id OR sd.id_user IS NOT NULL)
  AND s.state = 'APPROVED'
  AND (um.id_user IS NULL OR um.next_review_at <= now())
ORDER BY s.id_sense, COALESCE(um.next_review_at, '1970-01-01'::timestamptz) ASC
LIMIT @limit_val;

-- 4. Conteo de Tarjetas Pendientes en Todo el Studio
-- name: CountDueStudySessionCardsAll :one
SELECT count(DISTINCT s.id_sense)::INT
FROM decks d
JOIN deck_items di ON di.id_deck = d.id_deck
JOIN senses s ON s.id_sense = di.id_sense
LEFT JOIN saved_decks sd ON sd.id_deck = d.id_deck AND sd.id_user = @user_id
LEFT JOIN user_mastery um ON um.id_sense = s.id_sense AND um.id_user = @user_id
WHERE (d.id_user = @user_id OR sd.id_user IS NOT NULL)
  AND s.state = 'APPROVED'
  AND (um.id_user IS NULL OR um.next_review_at <= now());

-- 5. Obtener Estado de Maestría de un Sentido Específico
-- name: GetUserMasteryForSense :one
SELECT 
    id_user,
    id_sense,
    progress_stage::TEXT AS progress_stage,
    mastery_percentage,
    consecutive_correct,
    times_reviewed,
    easiness_factor,
    current_interval_days,
    next_review_at,
    last_reviewed_at
FROM user_mastery
WHERE id_user = $1 AND id_sense = $2;

-- 6. Upsert Estado de Maestría SM-2
-- name: UpsertUserMastery :one
INSERT INTO user_mastery (
    id_user,
    id_sense,
    progress_stage,
    mastery_percentage,
    consecutive_correct,
    times_reviewed,
    easiness_factor,
    current_interval_days,
    next_review_at,
    last_reviewed_at
) VALUES (
    @id_user,
    @id_sense,
    @progress_stage::mastery_stage,
    @mastery_percentage,
    @consecutive_correct,
    @times_reviewed,
    @easiness_factor,
    @current_interval_days,
    @next_review_at,
    @last_reviewed_at
)
ON CONFLICT (id_user, id_sense) DO UPDATE SET
    progress_stage = EXCLUDED.progress_stage,
    mastery_percentage = EXCLUDED.mastery_percentage,
    consecutive_correct = EXCLUDED.consecutive_correct,
    times_reviewed = EXCLUDED.times_reviewed,
    easiness_factor = EXCLUDED.easiness_factor,
    current_interval_days = EXCLUDED.current_interval_days,
    next_review_at = EXCLUDED.next_review_at,
    last_reviewed_at = EXCLUDED.last_reviewed_at
RETURNING 
    id_user,
    id_sense,
    progress_stage::TEXT AS progress_stage,
    mastery_percentage,
    consecutive_correct,
    times_reviewed,
    easiness_factor,
    current_interval_days,
    next_review_at,
    last_reviewed_at;

-- 7. Registrar Transacción en Ledger de XP (Inmutable)
-- name: InsertXPTransaction :one
INSERT INTO xp_transactions (
    id_user,
    amount_xp,
    reason,
    metadata_id,
    created_at
) VALUES (
    @id_user,
    @amount_xp,
    @reason::xp_reason,
    @metadata_id,
    now()
) RETURNING 
    id_transaction,
    id_user,
    amount_xp,
    reason::TEXT AS reason,
    metadata_id,
    created_at;

-- 8. Sumar XP y Actualizar Racha y Nivel Atómicamente
-- name: AddUserXPAndUpdateStreak :one
UPDATE users
SET 
  total_xp = total_xp + @amount_xp,
  current_level = ((total_xp + @amount_xp) / 1000) + 1,
  current_streak = CASE
    WHEN current_streak = 0 THEN 1
    WHEN last_activity_at::DATE = CURRENT_DATE THEN current_streak
    WHEN last_activity_at::DATE = CURRENT_DATE - INTERVAL '1 day' THEN current_streak + 1
    ELSE 1
  END,
  longest_streak = GREATEST(
    longest_streak,
    CASE
      WHEN current_streak = 0 THEN 1
      WHEN last_activity_at::DATE = CURRENT_DATE THEN current_streak
      WHEN last_activity_at::DATE = CURRENT_DATE - INTERVAL '1 day' THEN current_streak + 1
      ELSE 1
    END
  ),
  last_activity_at = now(),
  updated_at = now()
WHERE id_user = @id_user
RETURNING id_user, total_xp, current_level, current_streak, longest_streak;

-- 9. Conteo y Estadísticas del Tablero de Maestría
-- name: GetMasteryStageCounts :one
SELECT 
    count(*)::INT AS total_studied,
    count(*) FILTER (WHERE next_review_at <= now())::INT AS due_today,
    count(*) FILTER (WHERE progress_stage = 'NEW')::INT AS count_new,
    count(*) FILTER (WHERE progress_stage = 'LEARNING')::INT AS count_learning,
    count(*) FILTER (WHERE progress_stage = 'REVIEWING')::INT AS count_reviewing,
    count(*) FILTER (WHERE progress_stage = 'MASTERED')::INT AS count_mastered,
    COALESCE(avg(mastery_percentage), 0.0)::REAL AS global_retention
FROM user_mastery
WHERE id_user = $1;

-- 10. Perfil de Gamificación del Usuario
-- name: GetUserGamificationProfile :one
SELECT 
    id_user,
    total_xp,
    current_level,
    current_streak,
    longest_streak
FROM users
WHERE id_user = $1;

-- 11. Listar Logros con Estado para el Usuario
-- name: ListUserAchievements :many
SELECT 
    a.id_achievement,
    a.slug,
    a.title,
    a.description,
    coalesce(a.badge_icon_url, '') AS badge_icon_url,
    a.xp_reward,
    a.tier::TEXT AS tier,
    a.category::TEXT AS category,
    a.is_repeatable,
    a.milestones_json,
    (ua.id_user IS NOT NULL)::BOOLEAN AS is_unlocked,
    ua.unlocked_at,
    coalesce(ua.times_earned, 0)::INT AS times_earned,
    coalesce(ua.progress_current, 0)::INT AS progress_current,
    coalesce(ua.current_tier::TEXT, a.tier::TEXT) AS current_tier,
    ua.first_earned_at,
    ua.last_earned_at
FROM achievements a
LEFT JOIN user_achievements ua ON ua.id_achievement = a.id_achievement AND ua.id_user = $1
ORDER BY a.id_achievement ASC;

-- 12. Desbloquear Logro
-- name: UnlockUserAchievement :exec
INSERT INTO user_achievements (id_user, id_achievement, unlocked_at)
VALUES ($1, $2, now())
ON CONFLICT (id_user, id_achievement) DO NOTHING;

-- 13. Listar Tarjetas de Maestría por Etapa
-- name: ListMasteryCardsByStage :many
SELECT 
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    r.flag_emoji,
    s.short_definition,
    s.definition,
    s.cultural_note,
    s.image_url,
    w.friendly_blurb,
    w.etymology,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar,
    um.id_user AS mastery_user_id,
    um.progress_stage::TEXT AS progress_stage,
    um.mastery_percentage,
    um.consecutive_correct,
    um.times_reviewed,
    um.easiness_factor,
    um.current_interval_days,
    um.next_review_at,
    um.last_reviewed_at
FROM user_mastery um
JOIN senses s ON s.id_sense = um.id_sense
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
WHERE um.id_user = @user_id
  AND (sqlc.narg('stage')::VARCHAR IS NULL OR sqlc.narg('stage')::VARCHAR = '' OR um.progress_stage::TEXT = sqlc.narg('stage')::VARCHAR)
ORDER BY um.last_reviewed_at DESC;

-- 14. Listar Transacciones Recientes de XP
-- name: ListRecentXPTransactions :many
SELECT 
    id_transaction,
    id_user,
    amount_xp,
    reason::TEXT AS reason,
    metadata_id,
    created_at
FROM xp_transactions
WHERE id_user = $1
ORDER BY created_at DESC
LIMIT $2;

-- 15. Ejemplos de Sentidos
-- name: GetExamplesForSenses :many
SELECT 
    e.id_example,
    e.id_sense,
    e.id_editor,
    e.sentence,
    e.source,
    e.created_at,
    e.updated_at
FROM examples e
WHERE e.id_sense = ANY($1::int[])
ORDER BY e.id_example ASC;

-- ==============================================================================
-- 16. MODO PRÁCTICA, DISTRACTORES Y EQUIVALENTES REGIONALES (SOLO DECK GAME)
-- ==============================================================================

-- name: GetPracticeCardsByDeck :many
SELECT 
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    r.flag_emoji,
    s.short_definition,
    s.definition,
    s.cultural_note,
    s.image_url,
    w.friendly_blurb,
    w.etymology,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar,
    um.id_user AS mastery_user_id,
    coalesce(um.progress_stage::TEXT, 'NEW') AS progress_stage,
    coalesce(um.mastery_percentage, 0.0)::REAL AS mastery_percentage,
    coalesce(um.consecutive_correct, 0)::INT AS consecutive_correct,
    coalesce(um.times_reviewed, 0)::INT AS times_reviewed,
    coalesce(um.easiness_factor, 2.5)::REAL AS easiness_factor,
    coalesce(um.current_interval_days, 1)::INT AS current_interval_days,
    coalesce(um.next_review_at, now()) AS next_review_at,
    coalesce(um.last_reviewed_at, now()) AS last_reviewed_at
FROM deck_items di
JOIN senses s ON s.id_sense = di.id_sense
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
LEFT JOIN user_mastery um ON um.id_sense = s.id_sense AND um.id_user = @user_id
WHERE di.id_deck = @deck_id
  AND s.state = 'APPROVED'
ORDER BY
  CASE WHEN um.id_user IS NULL OR um.next_review_at <= now() THEN 0 ELSE 1 END ASC,
  COALESCE(um.mastery_percentage, 0.0) ASC,
  COALESCE(um.last_reviewed_at, '1970-01-01'::timestamptz) ASC,
  di.sort_order ASC
LIMIT @limit_val;

-- name: GetPracticeCardsAll :many
WITH studio_senses AS (
  SELECT DISTINCT s.id_sense
  FROM decks d
  JOIN deck_items di ON di.id_deck = d.id_deck
  JOIN senses s ON s.id_sense = di.id_sense
  LEFT JOIN saved_decks sd ON sd.id_deck = d.id_deck AND sd.id_user = @user_id
  WHERE (d.id_user = @user_id OR sd.id_user IS NOT NULL)
    AND s.state = 'APPROVED'
)
SELECT 
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    r.flag_emoji,
    s.short_definition,
    s.definition,
    s.cultural_note,
    s.image_url,
    w.friendly_blurb,
    w.etymology,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar,
    um.id_user AS mastery_user_id,
    coalesce(um.progress_stage::TEXT, 'NEW') AS progress_stage,
    coalesce(um.mastery_percentage, 0.0)::REAL AS mastery_percentage,
    coalesce(um.consecutive_correct, 0)::INT AS consecutive_correct,
    coalesce(um.times_reviewed, 0)::INT AS times_reviewed,
    coalesce(um.easiness_factor, 2.5)::REAL AS easiness_factor,
    coalesce(um.current_interval_days, 1)::INT AS current_interval_days,
    coalesce(um.next_review_at, now()) AS next_review_at,
    coalesce(um.last_reviewed_at, now()) AS last_reviewed_at
FROM studio_senses ss
JOIN senses s ON s.id_sense = ss.id_sense
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
LEFT JOIN user_mastery um ON um.id_sense = s.id_sense AND um.id_user = @user_id
ORDER BY
  CASE WHEN um.id_user IS NULL OR um.next_review_at <= now() THEN 0 ELSE 1 END ASC,
  COALESCE(um.mastery_percentage, 0.0) ASC,
  COALESCE(um.last_reviewed_at, '1970-01-01'::timestamptz) ASC,
  s.id_sense ASC
LIMIT @limit_val;

-- name: GetApprovedDeckSensePool :many
SELECT
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    s.short_definition,
    s.definition,
    s.image_url,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar
FROM deck_items di
JOIN senses s ON s.id_sense = di.id_sense
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
WHERE di.id_deck = @deck_id
  AND s.state = 'APPROVED'
ORDER BY di.sort_order ASC, s.id_sense ASC;

-- name: GetGlobalDistractorPool :many
SELECT
    s.id_sense,
    s.id_word,
    w.lemma,
    w.part_of_speech,
    r.code AS region_code,
    r.name AS region_name,
    s.short_definition,
    s.definition,
    s.image_url,
    s.usage_frequency::TEXT AS usage_frequency,
    s.is_taboo_or_vulgar
FROM senses s
JOIN words w ON w.id_word = s.id_word
JOIN regions r ON r.id_region = s.id_region
WHERE s.state = 'APPROVED'
  AND NOT (s.id_sense = ANY(@exclude_sense_ids::int[]))
ORDER BY s.id_sense ASC
LIMIT 40;

-- name: GetRegionalEquivalentsForSenses :many
SELECT
    cm1.id_sense AS source_id_sense,
    s2.id_sense,
    s2.id_word,
    w2.lemma,
    r2.code AS region_code,
    r2.name AS region_name,
    s2.short_definition
FROM concept_mappings cm1
JOIN senses s1 ON s1.id_sense = cm1.id_sense
JOIN concept_mappings cm2 ON cm2.id_concept = cm1.id_concept
JOIN senses s2 ON s2.id_sense = cm2.id_sense
JOIN words w2 ON w2.id_word = s2.id_word
JOIN regions r2 ON r2.id_region = s2.id_region
WHERE cm1.id_sense = ANY($1::int[])
  AND s2.state = 'APPROVED'
  AND s2.id_region <> s1.id_region
  AND s2.id_sense <> s1.id_sense
ORDER BY cm1.id_sense ASC, r2.code ASC, s2.id_sense ASC;

-- name: GetSameLemmaOtherRegionSenses :many
SELECT
    s1.id_sense AS source_id_sense,
    s2.id_sense,
    s2.id_word,
    w2.lemma,
    r2.code AS region_code,
    r2.name AS region_name,
    s2.short_definition,
    s2.definition
FROM senses s1
JOIN senses s2 ON s2.id_word = s1.id_word
JOIN words w2 ON w2.id_word = s2.id_word
JOIN regions r2 ON r2.id_region = s2.id_region
WHERE s1.id_sense = ANY($1::int[])
  AND s2.state = 'APPROVED'
  AND s2.id_region <> s1.id_region
  AND s2.id_sense <> s1.id_sense
ORDER BY s1.id_sense ASC, r2.code ASC, s2.id_sense ASC;

-- ==============================================================================
-- 17. PERSISTENCIA DE RONDAS DE ESTUDIO (SOLO DECK GAME)
-- ==============================================================================

-- name: CreateStudyRound :one
INSERT INTO study_rounds (
    id_user,
    id_deck,
    mode,
    total_questions
) VALUES (
    @id_user,
    @id_deck,
    @mode,
    @total_questions
)
RETURNING *;

-- name: GetStudyRoundByIDForUser :one
SELECT *
FROM study_rounds
WHERE id_round = @id_round AND id_user = @id_user;

-- name: InsertStudyRoundItem :one
INSERT INTO study_round_items (
    id_round,
    item_order,
    id_sense,
    modality,
    prompt,
    options_json,
    correct_answer,
    accepts_typed_input,
    hint_text,
    explanation,
    was_due,
    prev_stage,
    prev_mastery_percentage
) VALUES (
    @id_round,
    @item_order,
    @id_sense,
    @modality::question_type,
    @prompt,
    @options_json,
    @correct_answer,
    @accepts_typed_input,
    @hint_text,
    @explanation,
    @was_due,
    @prev_stage::mastery_stage,
    @prev_mastery_percentage
)
RETURNING
    id_round,
    item_order,
    id_sense,
    modality::TEXT AS modality,
    prompt,
    options_json,
    correct_answer,
    accepts_typed_input,
    hint_text,
    explanation,
    was_due,
    prev_stage::TEXT AS prev_stage,
    prev_mastery_percentage,
    is_answered,
    answered_correctly,
    used_hint,
    was_redeemed,
    time_spent_ms,
    xp_awarded;

-- name: ListStudyRoundItems :many
SELECT
    id_round,
    item_order,
    id_sense,
    modality::TEXT AS modality,
    prompt,
    options_json,
    correct_answer,
    accepts_typed_input,
    hint_text,
    explanation,
    was_due,
    prev_stage::TEXT AS prev_stage,
    prev_mastery_percentage,
    is_answered,
    answered_correctly,
    used_hint,
    was_redeemed,
    time_spent_ms,
    xp_awarded
FROM study_round_items
WHERE id_round = $1
ORDER BY item_order ASC;

-- name: GetStudyRoundItemBySense :one
SELECT
    id_round,
    item_order,
    id_sense,
    modality::TEXT AS modality,
    prompt,
    options_json,
    correct_answer,
    accepts_typed_input,
    hint_text,
    explanation,
    was_due,
    prev_stage::TEXT AS prev_stage,
    prev_mastery_percentage,
    is_answered,
    answered_correctly,
    used_hint,
    was_redeemed,
    time_spent_ms,
    xp_awarded
FROM study_round_items
WHERE id_round = @id_round AND id_sense = @id_sense;

-- name: UpdateStudyRoundItemAnswer :one
UPDATE study_round_items
SET
    is_answered = true,
    answered_correctly = @answered_correctly,
    used_hint = @used_hint,
    time_spent_ms = @time_spent_ms,
    xp_awarded = @xp_awarded
WHERE id_round = @id_round AND id_sense = @id_sense
RETURNING
    id_round,
    item_order,
    id_sense,
    modality::TEXT AS modality,
    prompt,
    options_json,
    correct_answer,
    accepts_typed_input,
    hint_text,
    explanation,
    was_due,
    prev_stage::TEXT AS prev_stage,
    prev_mastery_percentage,
    is_answered,
    answered_correctly,
    used_hint,
    was_redeemed,
    time_spent_ms,
    xp_awarded;

-- name: UpdateStudyRoundItemRedemption :one
UPDATE study_round_items
SET
    was_redeemed = true,
    xp_awarded = xp_awarded + @xp_awarded
WHERE id_round = @id_round AND id_sense = @id_sense
RETURNING
    id_round,
    item_order,
    id_sense,
    modality::TEXT AS modality,
    prompt,
    options_json,
    correct_answer,
    accepts_typed_input,
    hint_text,
    explanation,
    was_due,
    prev_stage::TEXT AS prev_stage,
    prev_mastery_percentage,
    is_answered,
    answered_correctly,
    used_hint,
    was_redeemed,
    time_spent_ms,
    xp_awarded;

-- name: UpdateStudyRoundProgress :one
UPDATE study_rounds
SET
    correct_first_try = @correct_first_try,
    current_chain = @current_chain,
    best_chain = @best_chain,
    redeemed_count = @redeemed_count
WHERE id_round = @id_round AND id_user = @id_user
RETURNING *;

-- name: CompleteStudyRoundRecord :one
UPDATE study_rounds
SET
    status = 'COMPLETED',
    completed_at = now()
WHERE id_round = @id_round AND id_user = @id_user
RETURNING *;

-- name: InsertSoloQuizAttempt :exec
INSERT INTO quiz_attempts (
    id_user,
    id_sense,
    selected_option,
    is_correct,
    quality_rating,
    time_spent_ms,
    points_earned
) VALUES (
    @id_user,
    @id_sense,
    @selected_option,
    @is_correct,
    @quality_rating,
    @time_spent_ms,
    @points_earned
);

-- ==============================================================================
-- 18. LOGROS CON HITOS REPETIBLES Y CONTEOS DE PROGRESO
-- ==============================================================================

-- name: GetAchievementBySlug :one
SELECT
    id_achievement,
    slug,
    title,
    description,
    coalesce(badge_icon_url, '') AS badge_icon_url,
    xp_reward,
    tier::TEXT AS tier,
    category::TEXT AS category,
    is_repeatable,
    milestones_json,
    created_at
FROM achievements
WHERE slug = $1;

-- name: GetUserAchievementBySlug :one
SELECT
    a.id_achievement,
    a.slug,
    a.title,
    a.description,
    coalesce(a.badge_icon_url, '') AS badge_icon_url,
    a.xp_reward,
    a.tier::TEXT AS tier,
    a.category::TEXT AS category,
    a.is_repeatable,
    a.milestones_json,
    (ua.id_user IS NOT NULL)::BOOLEAN AS is_unlocked,
    ua.unlocked_at,
    coalesce(ua.times_earned, 0)::INT AS times_earned,
    coalesce(ua.progress_current, 0)::INT AS progress_current,
    coalesce(ua.current_tier::TEXT, a.tier::TEXT) AS current_tier,
    ua.first_earned_at,
    ua.last_earned_at
FROM achievements a
LEFT JOIN user_achievements ua ON ua.id_achievement = a.id_achievement AND ua.id_user = $1
WHERE a.slug = $2;

-- name: UpsertUserAchievementProgress :one
INSERT INTO user_achievements (
    id_user,
    id_achievement,
    unlocked_at,
    times_earned,
    progress_current,
    current_tier,
    first_earned_at,
    last_earned_at
) VALUES (
    @id_user,
    @id_achievement,
    now(),
    @times_earned,
    @progress_current,
    @current_tier::achievement_tier,
    now(),
    now()
)
ON CONFLICT (id_user, id_achievement) DO UPDATE SET
    times_earned = EXCLUDED.times_earned,
    progress_current = EXCLUDED.progress_current,
    current_tier = EXCLUDED.current_tier,
    last_earned_at = now()
RETURNING
    id_user,
    id_achievement,
    unlocked_at,
    times_earned,
    progress_current,
    current_tier::TEXT AS current_tier,
    first_earned_at,
    last_earned_at;

-- name: CountUserMasteredSenses :one
SELECT count(*)::INT
FROM user_mastery
WHERE id_user = $1 AND progress_stage = 'MASTERED';

-- name: CountUserDistinctRegionsStudied :one
SELECT count(DISTINCT s.id_region)::INT
FROM user_mastery um
JOIN senses s ON s.id_sense = um.id_sense
WHERE um.id_user = $1 AND um.times_reviewed > 0;

-- name: GetUserTopMasteredRegionCount :one
SELECT COALESCE(MAX(region_count), 0)::INT AS top_count
FROM (
  SELECT count(*)::INT AS region_count
  FROM user_mastery um
  JOIN senses s ON s.id_sense = um.id_sense
  WHERE um.id_user = $1 AND um.progress_stage = 'MASTERED'
  GROUP BY s.id_region
) sub;

-- name: CountUserCompletedStudyRounds :one
SELECT count(*)::INT
FROM study_rounds
WHERE id_user = $1 AND status = 'COMPLETED';

-- name: CountUserArenaMatchesFinished :one
SELECT count(*)::INT
FROM match_participants mp
JOIN matches m ON m.id_match = mp.id_match
WHERE mp.id_user = $1 AND m.status = 'FINISHED';
