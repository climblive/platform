-- +goose Up
CREATE TABLE device_pairing (
    session_id VARCHAR(36) NOT NULL,
    code_hash BINARY(32) NOT NULL,
    created_at DATETIME(6) NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    consumed_at DATETIME(6) NULL,
    name VARCHAR(64) NOT NULL DEFAULT '',
    PRIMARY KEY (session_id),
    UNIQUE INDEX uq_device_pairing_code (code_hash),
    CONSTRAINT fk_device_pairing_session FOREIGN KEY (session_id) REFERENCES session (id) ON DELETE CASCADE ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE identity_registration_granter (
    identity_id VARCHAR(36) NOT NULL,
    competition_id VARCHAR(36) NOT NULL,
    created_at DATETIME(6) NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    revoked_at DATETIME(6) NULL,
    PRIMARY KEY (identity_id, competition_id),
    INDEX ix_registration_granter_competition (competition_id),
    CONSTRAINT fk_registration_granter_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_registration_granter_competition FOREIGN KEY (competition_id) REFERENCES competition (id) ON DELETE CASCADE ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE identity_registration_granter;
DROP TABLE device_pairing;
