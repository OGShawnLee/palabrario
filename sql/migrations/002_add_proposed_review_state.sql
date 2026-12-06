-- +goose Up
-- +goose NO TRANSACTION
-- ==============================================================================
-- Migration 002: Add 'PROPOSED' to review_state & scope quorum triggers (RN06)
-- Idempotent for live PostgreSQL 17 databases.
-- ==============================================================================

ALTER TYPE review_state ADD VALUE IF NOT EXISTS 'PROPOSED' AFTER 'DRAFT';

-- +goose StatementBegin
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
-- +goose StatementEnd

-- +goose StatementBegin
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
-- +goose StatementEnd
