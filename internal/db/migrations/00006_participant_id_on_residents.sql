-- +goose Up
-- participant_id identifies a resident for the participant flow. Existing
-- residents get their resident_ref_id as participant_id, which is already
-- unique and fits in 64 characters. New residents start with NULL until a
-- participant ID is attached through POST /participants.
ALTER TABLE residents
    ADD COLUMN participant_id VARCHAR(64) NULL,
    ADD UNIQUE KEY uq_residents_participant_id (participant_id);

UPDATE residents SET participant_id = resident_ref_id;

-- +goose Down
ALTER TABLE residents
    DROP INDEX uq_residents_participant_id,
    DROP COLUMN participant_id;