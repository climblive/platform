-- +goose Up
ALTER TABLE identity DROP INDEX uq_identity_subject, DROP COLUMN cognito_subject;

CREATE TABLE email_challenge (
    id VARCHAR(36) NOT NULL,
    email VARCHAR(320) COLLATE utf8mb4_bin NOT NULL,
    code_hash BINARY(32) NOT NULL,
    context_hash BINARY(32) NOT NULL,
    created_at DATETIME(6) NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    failed_attempts INT NOT NULL DEFAULT 0,
    consumed_at DATETIME(6) NULL,
    PRIMARY KEY (id),
    INDEX ix_email_challenge_expiry (expires_at),
    CONSTRAINT chk_email_challenge_attempts CHECK (failed_attempts BETWEEN 0 AND 5)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE email_auth_limit (
    rate_key BINARY(32) NOT NULL,
    window_start DATETIME(6) NOT NULL,
    issued INT NOT NULL DEFAULT 0,
    verified INT NOT NULL DEFAULT 0,
    last_issued_at DATETIME(6) NULL,
    PRIMARY KEY (rate_key),
    INDEX ix_email_auth_limit_window (window_start)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE email_challenge;
DROP TABLE email_auth_limit;
ALTER TABLE identity
    ADD COLUMN cognito_subject VARCHAR(255) COLLATE utf8mb4_bin NULL AFTER email,
    ADD UNIQUE INDEX uq_identity_subject (cognito_subject);
