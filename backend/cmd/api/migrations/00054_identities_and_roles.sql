-- +goose NO TRANSACTION
-- +goose Up
CREATE TABLE identity (
    id VARCHAR(36) NOT NULL,
    email VARCHAR(320) COLLATE utf8mb4_bin NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE INDEX uq_identity_email (email),
    UNIQUE INDEX uq_identity_verified (id, email)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE legacy_identity (
    user_id INT NOT NULL,
    identity_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (user_id),
    UNIQUE INDEX uq_legacy_identity (identity_id),
    CONSTRAINT fk_legacy_user FOREIGN KEY (user_id) REFERENCES user (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_legacy_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE cognito_identity (
    identity_id VARCHAR(36) NOT NULL,
    username VARCHAR(64) COLLATE utf8mb4_bin NOT NULL,
    subject VARCHAR(255) COLLATE utf8mb4_bin NULL,
    PRIMARY KEY (identity_id),
    UNIQUE INDEX uq_cognito_username (username),
    UNIQUE INDEX uq_cognito_subject (subject),
    CONSTRAINT fk_cognito_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE identity_competitor (
    identity_id VARCHAR(36) NOT NULL,
    competition_id VARCHAR(36) NOT NULL,
    competitor_id INT NOT NULL,
    PRIMARY KEY (identity_id, competition_id),
    INDEX ix_identity_competitor_scope (competitor_id, competition_id),
    CONSTRAINT fk_competitor_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_identity_competitor FOREIGN KEY (competitor_id, competition_id) REFERENCES competitor (id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE identity_organizer (
    identity_id VARCHAR(36) NOT NULL,
    organizer_id INT NOT NULL,
    verified_email VARCHAR(320) COLLATE utf8mb4_bin NOT NULL,
    PRIMARY KEY (identity_id, organizer_id),
    INDEX ix_organizer_identity (organizer_id),
    INDEX ix_organizer_verified (identity_id, verified_email),
    CONSTRAINT fk_organizer_verified_identity FOREIGN KEY (identity_id, verified_email) REFERENCES identity (id, email) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_identity_organizer FOREIGN KEY (organizer_id) REFERENCES organizer (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE identity_admin (
    identity_id VARCHAR(36) NOT NULL,
    verified_email VARCHAR(320) COLLATE utf8mb4_bin NOT NULL,
    PRIMARY KEY (identity_id),
    INDEX ix_admin_verified (identity_id, verified_email),
    CONSTRAINT fk_admin_verified_identity FOREIGN KEY (identity_id, verified_email) REFERENCES identity (id, email) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE identity_admin;
DROP TABLE identity_organizer;
DROP TABLE identity_competitor;
DROP TABLE cognito_identity;
DROP TABLE legacy_identity;
DROP TABLE identity;
