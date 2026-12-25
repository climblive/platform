-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE competitor DROP INDEX registration_code_UNIQUE, DROP COLUMN registration_code;
ALTER TABLE identity_competitor
    DROP FOREIGN KEY fk_identity_competitor;
ALTER TABLE identity_competitor
    ADD CONSTRAINT fk_identity_competitor FOREIGN KEY (competitor_id, competition_id)
    REFERENCES competitor (id, competition_id) ON DELETE CASCADE ON UPDATE RESTRICT;

-- +goose Down
SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Competitor session cutover is irreversible; restore a backup for operational rollback';
