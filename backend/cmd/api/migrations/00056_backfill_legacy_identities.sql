-- +goose NO TRANSACTION
-- +goose Up
START TRANSACTION;

INSERT INTO identity (id, username)
SELECT UUID(), username FROM user;

INSERT INTO identity_admin (identity_id)
SELECT identity.id FROM identity JOIN user ON identity.username = user.username COLLATE utf8mb4_bin WHERE user.admin;

INSERT INTO identity_organizer (identity_id, organizer_id)
SELECT identity.id, user_organizer.organizer_id
FROM user_organizer JOIN user ON user.id = user_organizer.user_id
JOIN identity ON identity.username = user.username COLLATE utf8mb4_bin;

COMMIT;

ALTER TABLE competition DROP FOREIGN KEY fk_competition_created_by;
ALTER TABLE competition MODIFY COLUMN created_by VARCHAR(36) NULL;
UPDATE competition JOIN user ON user.id = CAST(competition.created_by AS UNSIGNED)
JOIN identity ON identity.username = user.username COLLATE utf8mb4_bin
SET competition.created_by = identity.id;

ALTER TABLE competition ADD CONSTRAINT fk_competition_created_by
    FOREIGN KEY (created_by) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT;

DROP TABLE user_organizer;
DROP TABLE user;

-- +goose Down
SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Identity conversion is irreversible; restore the pre-migration backup rather than replacing permanent identity IDs';
