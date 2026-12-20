-- +goose Up
ALTER TABLE competition
    ADD COLUMN created_by INT NULL DEFAULT NULL AFTER created,
    ADD INDEX fk_competition_created_by_idx (created_by),
    ADD CONSTRAINT fk_competition_created_by
        FOREIGN KEY (created_by) REFERENCES user (id)
        ON DELETE RESTRICT ON UPDATE RESTRICT;

-- +goose Down
ALTER TABLE competition
    DROP FOREIGN KEY fk_competition_created_by,
    DROP INDEX fk_competition_created_by_idx,
    DROP COLUMN created_by;
