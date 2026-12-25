START TRANSACTION;

INSERT INTO identity_organizer (identity_id, organizer_id, verified_email)
SELECT identity.id, user_organizer.organizer_id, identity.email
FROM identity
JOIN legacy_identity ON legacy_identity.identity_id = identity.id
JOIN user_organizer ON user_organizer.user_id = legacy_identity.user_id
WHERE identity.email IS NOT NULL
ON DUPLICATE KEY UPDATE identity_id = identity_organizer.identity_id;

INSERT INTO identity_admin (identity_id, verified_email)
SELECT identity.id, identity.email
FROM identity
JOIN legacy_identity ON legacy_identity.identity_id = identity.id
JOIN user ON user.id = legacy_identity.user_id
WHERE user.admin = 1 AND identity.email IS NOT NULL
ON DUPLICATE KEY UPDATE identity_id = identity_admin.identity_id;

COMMIT;
