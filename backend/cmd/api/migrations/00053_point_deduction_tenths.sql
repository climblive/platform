-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE competition
    ADD COLUMN point_deduction_tenths BIGINT NOT NULL DEFAULT 0 AFTER max_attempts;

UPDATE competition
SET point_deduction_tenths = SIGN(point_deduction) * (
    FLOOR(ABS(point_deduction) * 10)
    + (ABS(point_deduction) * 10 - FLOOR(ABS(point_deduction) * 10) >= 0.5)
);

ALTER TABLE competition DROP COLUMN point_deduction;

-- +goose Down
ALTER TABLE competition
    ADD COLUMN point_deduction DOUBLE NOT NULL DEFAULT 0 AFTER max_attempts;

UPDATE competition SET point_deduction = point_deduction_tenths / 10.0;

ALTER TABLE competition DROP COLUMN point_deduction_tenths;
