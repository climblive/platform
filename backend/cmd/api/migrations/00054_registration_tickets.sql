-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE competitor ADD INDEX ix_competitor_competition (id, competition_id);

CREATE TABLE ticket (
    id VARCHAR(36) NOT NULL,
    number INT NOT NULL,
    competition_id VARCHAR(36) NOT NULL,
    registration_code VARCHAR(16) NOT NULL,
    competitor_id INT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    claimed_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE INDEX uq_ticket_number (competition_id, number),
    UNIQUE INDEX uq_ticket_code (registration_code),
    UNIQUE INDEX uq_ticket_competitor (competitor_id),
    INDEX ix_ticket_competition (competition_id),
    INDEX ix_ticket_competitor_scope (competitor_id, competition_id),
    CONSTRAINT fk_ticket_competition FOREIGN KEY (competition_id) REFERENCES competition (id)
        ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_ticket_competitor FOREIGN KEY (competitor_id, competition_id) REFERENCES competitor (id, competition_id)
        ON DELETE CASCADE ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

INSERT INTO ticket (id, number, competition_id, registration_code, competitor_id, created_at, claimed_at)
SELECT UUID(), c.id, c.competition_id, c.registration_code,
    CASE WHEN c.entered IS NOT NULL OR c.category_id IS NOT NULL OR COALESCE(c.name, '') <> ''
        OR c.scrubbed_at IS NOT NULL OR c.disqualified OR c.withdrawn_from_finals
        OR EXISTS (SELECT 1 FROM tick WHERE competitor_id = c.id)
        OR EXISTS (SELECT 1 FROM result WHERE competitor_id = c.id)
        OR EXISTS (SELECT 1 FROM raffle_winner WHERE competitor_id = c.id)
        THEN c.id ELSE NULL END,
    competition.created, c.entered
FROM competitor c JOIN competition ON competition.id = c.competition_id;

UPDATE ticket SET claimed_at = created_at WHERE competitor_id IS NOT NULL AND claimed_at IS NULL;
DELETE c FROM competitor c JOIN ticket t ON t.registration_code = c.registration_code WHERE t.competitor_id IS NULL;

-- +goose Down
INSERT INTO competitor (organizer_id, competition_id, registration_code)
SELECT competition.organizer_id, ticket.competition_id, ticket.registration_code
FROM ticket JOIN competition ON competition.id = ticket.competition_id
WHERE ticket.competitor_id IS NULL;

DROP TABLE ticket;
ALTER TABLE competitor DROP INDEX ix_competitor_competition;
