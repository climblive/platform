-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE competition
    ADD COLUMN point_deduction_tenths BIGINT NOT NULL DEFAULT 0 AFTER max_attempts;

UPDATE competition
SET point_deduction_tenths = ROUND(point_deduction * 10);

ALTER TABLE competition DROP COLUMN point_deduction;

-- +goose Down
ALTER TABLE competition
    ADD COLUMN point_deduction DOUBLE NOT NULL DEFAULT 0 AFTER max_attempts;

UPDATE competition SET point_deduction = point_deduction_tenths / 10.0;

ALTER TABLE competition DROP COLUMN point_deduction_tenths;
