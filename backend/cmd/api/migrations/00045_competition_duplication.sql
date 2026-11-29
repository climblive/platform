-- +goose Up
ALTER TABLE contest
    ADD COLUMN duplicated_at TIMESTAMP NULL DEFAULT NULL AFTER created,
    ADD COLUMN duplicated_from INT NULL DEFAULT NULL AFTER duplicated_at;

-- +goose Down
ALTER TABLE contest
    DROP COLUMN duplicated_at,
    DROP COLUMN duplicated_from;
