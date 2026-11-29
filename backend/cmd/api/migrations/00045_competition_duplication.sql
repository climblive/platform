-- +goose Up
ALTER TABLE contest
    ADD COLUMN duplicated_from INT NULL DEFAULT NULL AFTER created;

-- +goose Down
ALTER TABLE contest
    DROP COLUMN duplicated_from;
