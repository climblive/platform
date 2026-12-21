-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE competition
    DROP FOREIGN KEY fk_competition_3,
    DROP INDEX fk_competition_3,
    DROP COLUMN series_id,
    ALTER COLUMN grace_period SET DEFAULT 15,
    ADD INDEX ix_competition_archived_at (archived_at);

DROP TABLE series;

ALTER TABLE category DROP COLUMN color;

ALTER TABLE competitor
    ALTER COLUMN entered SET DEFAULT NULL,
    DROP INDEX index6,
    ADD INDEX index6 (scrubbed_at, scrub_before);

ALTER TABLE tick
    ALTER COLUMN revision SET DEFAULT 1,
    ADD INDEX ix_tick_competition (competition_id);

-- +goose Down
ALTER TABLE tick
    ALTER COLUMN revision SET DEFAULT 0,
    DROP INDEX ix_tick_competition;

ALTER TABLE competitor
    ALTER COLUMN entered SET DEFAULT CURRENT_TIMESTAMP,
    DROP INDEX index6,
    ADD INDEX index6 (scrub_before, scrubbed_at, name);

ALTER TABLE category ADD COLUMN color VARCHAR(7) NULL AFTER description;

CREATE TABLE series (
    id INT NOT NULL AUTO_INCREMENT,
    organizer_id INT NOT NULL,
    name VARCHAR(64) NOT NULL,
    PRIMARY KEY (id),
    INDEX fk_series_1 (organizer_id),
    INDEX index3 (id, organizer_id),
    CONSTRAINT fk_series_1
        FOREIGN KEY (organizer_id) REFERENCES organizer (id)
        ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

ALTER TABLE competition
    ADD COLUMN series_id INT NULL AFTER archived_at,
    ALTER COLUMN grace_period SET DEFAULT 300,
    DROP INDEX ix_competition_archived_at,
    ADD INDEX fk_competition_3 (series_id, organizer_id),
    ADD CONSTRAINT fk_competition_3
        FOREIGN KEY (series_id, organizer_id) REFERENCES series (id, organizer_id)
        ON DELETE RESTRICT ON UPDATE RESTRICT;
