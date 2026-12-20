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
SIGNAL SQLSTATE '45000'
    SET MESSAGE_TEXT = 'Schema cleanup is irreversible; restore the pre-migration backup';
