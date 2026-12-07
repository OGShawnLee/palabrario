-- +goose Up
-- ==============================================================================
-- Migration 003: Deck Game (study_rounds, study_round_items) & Milestone Achievements
-- Idempotent for live PostgreSQL 17 databases.
-- ==============================================================================

-- 1. Extend achievements with repeatability & milestone definitions
ALTER TABLE achievements
  ADD COLUMN IF NOT EXISTS is_repeatable BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE achievements
  ADD COLUMN IF NOT EXISTS milestones_json JSONB NOT NULL DEFAULT '[{"target":1,"tier":"BRONZE","xp_bonus":100}]'::jsonb;

-- 2. Extend user_achievements with milestone tracking & backfill existing rows
ALTER TABLE user_achievements
  ADD COLUMN IF NOT EXISTS times_earned INTEGER NOT NULL DEFAULT 1 CHECK (times_earned >= 0);

ALTER TABLE user_achievements
  ADD COLUMN IF NOT EXISTS progress_current INTEGER NOT NULL DEFAULT 1 CHECK (progress_current >= 0);

ALTER TABLE user_achievements
  ADD COLUMN IF NOT EXISTS current_tier achievement_tier NOT NULL DEFAULT 'BRONZE';

ALTER TABLE user_achievements
  ADD COLUMN IF NOT EXISTS first_earned_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE user_achievements
  ADD COLUMN IF NOT EXISTS last_earned_at TIMESTAMPTZ NOT NULL DEFAULT now();

UPDATE user_achievements
SET
  first_earned_at = unlocked_at,
  last_earned_at = unlocked_at,
  times_earned = GREATEST(times_earned, 1),
  progress_current = GREATEST(progress_current, 1)
WHERE id_achievement IS NOT NULL;

-- 3. Server-authoritative solo study round tables
CREATE TABLE IF NOT EXISTS study_rounds (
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

CREATE INDEX IF NOT EXISTS idx_study_rounds_user_status ON study_rounds(id_user, status, started_at DESC);

CREATE TABLE IF NOT EXISTS study_round_items (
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

CREATE INDEX IF NOT EXISTS idx_study_round_items_round ON study_round_items(id_round, item_order);

-- 4. Seed 12 canonical achievements (preserving existing IDs 1, 2, 3)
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

-- 5. Resync SERIAL sequence for achievements
SELECT setval(
  pg_get_serial_sequence('achievements', 'id_achievement'),
  COALESCE((SELECT MAX(id_achievement) FROM achievements), 1),
  (SELECT COUNT(*) > 0 FROM achievements)
);
