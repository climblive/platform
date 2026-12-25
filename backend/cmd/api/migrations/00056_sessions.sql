-- +goose Up
CREATE TABLE session (
    id VARCHAR(36) NOT NULL,
    identity_id VARCHAR(36) NOT NULL,
    secret_hash BINARY(32) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    last_seen_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP NULL,
    PRIMARY KEY (id),
    UNIQUE INDEX uq_session_secret (secret_hash),
    INDEX ix_session_identity (identity_id),
    INDEX ix_session_expiry (expires_at),
    CONSTRAINT fk_session_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE session;
