-- +goose NO TRANSACTION
-- +goose Up
CREATE TABLE identity (
    id VARCHAR(36) NOT NULL,
    username VARCHAR(64) COLLATE utf8mb4_bin NULL,
    email VARCHAR(320) COLLATE utf8mb4_bin NULL,
    cognito_subject VARCHAR(255) COLLATE utf8mb4_bin NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE INDEX uq_identity_username (username),
    UNIQUE INDEX uq_identity_email (email),
    UNIQUE INDEX uq_identity_subject (cognito_subject)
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
    PRIMARY KEY (identity_id, organizer_id),
    INDEX ix_organizer_identity (organizer_id),
    CONSTRAINT fk_organizer_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_identity_organizer FOREIGN KEY (organizer_id) REFERENCES organizer (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE identity_admin (
    identity_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (identity_id),
    CONSTRAINT fk_admin_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE identity_admin;
DROP TABLE identity_organizer;
DROP TABLE identity_competitor;
DROP TABLE identity;
