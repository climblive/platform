-- name: GetCompetitor :one
SELECT sqlc.embed(competitor), result.*
FROM competitor
LEFT JOIN result ON result.competitor_id = id
WHERE id = ?;

-- name: GetIdentity :one
SELECT * FROM identity WHERE id = ?;

-- name: GetCompetitorAssociations :many
SELECT identity.id, identity.email
FROM identity_competitor
JOIN identity ON identity.id = identity_competitor.identity_id
WHERE identity_competitor.competitor_id = ?
ORDER BY identity.id;

-- name: RevokeCompetitorAssociation :exec
DELETE FROM identity_competitor WHERE competitor_id = ? AND identity_id = ?;

-- name: GetSessionByID :one
SELECT * FROM session WHERE id = ? FOR UPDATE;

-- name: GetIdentityByEmail :one
SELECT * FROM identity WHERE email = ?;

-- name: InsertIdentity :exec
INSERT INTO identity (id, email, created_at) VALUES (?, ?, ?);

-- name: GetIdentityByUsername :one
SELECT * FROM identity WHERE username = ?;
-- name: GetOrganizersByIdentity :many
SELECT organizer.* FROM organizer JOIN identity_organizer ON identity_organizer.organizer_id = organizer.id
WHERE identity_organizer.identity_id = ?;

-- name: GetSessionByHash :one
SELECT * FROM session WHERE secret_hash = ? FOR UPDATE;

-- name: InsertSession :exec
INSERT INTO session (id, identity_id, secret_hash, created_at, last_seen_at, expires_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: RenewSession :exec
UPDATE session SET last_seen_at = ?, expires_at = ? WHERE id = ? AND revoked_at IS NULL;

-- name: RevokeSession :exec
UPDATE session SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL;

-- name: GetIdentityCompetitor :one
SELECT competitor_id FROM identity_competitor WHERE identity_id = ? AND competition_id = ? FOR UPDATE;

-- name: AssignIdentityCompetitor :exec
INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE competitor_id = competitor_id;

-- name: AssignIdentityOrganizer :exec
INSERT INTO identity_organizer (identity_id, organizer_id) VALUES (?, ?)
ON DUPLICATE KEY UPDATE identity_id = identity_id;

-- name: AssignIdentityAdmin :exec
INSERT INTO identity_admin (identity_id) VALUES (?)
ON DUPLICATE KEY UPDATE identity_id = identity_id;

-- name: HasIdentityAdmin :one
SELECT EXISTS(SELECT 1 FROM identity_admin WHERE identity_id = ?);

-- name: HasIdentityOrganizer :one
SELECT EXISTS(SELECT 1 FROM identity_organizer WHERE identity_id = ? AND organizer_id = ?);

-- name: HasIdentityCompetitor :one
SELECT EXISTS(SELECT 1 FROM identity_competitor WHERE identity_id = ? AND competitor_id = ?);

-- name: GetCompetitorsByIdentity :many
SELECT sqlc.embed(competitor), result.*
FROM competitor
JOIN identity_competitor ic ON ic.competitor_id = competitor.id AND ic.competition_id = competitor.competition_id
LEFT JOIN result ON result.competitor_id = competitor.id
WHERE ic.identity_id = ? ORDER BY competitor.entered DESC, competitor.id DESC;

-- name: GetIdentityCompetitorsByCompetition :many
SELECT * FROM identity_competitor WHERE competition_id = ? FOR UPDATE;


-- name: GetTicketByCode :one
SELECT * FROM ticket WHERE registration_code = ?;

-- name: GetTicket :one
SELECT * FROM ticket WHERE id = ?;

-- name: LockTicketByCode :one
SELECT * FROM ticket WHERE registration_code = ? FOR UPDATE;

-- name: GetTicketsByCompetition :many
SELECT * FROM ticket WHERE competition_id = ? ORDER BY number;

-- name: LockTicketsByCompetition :many
SELECT * FROM ticket WHERE competition_id = ? ORDER BY number FOR UPDATE;

-- name: DeleteTicketsByCompetition :exec
DELETE FROM ticket WHERE competition_id = ?;

-- name: InsertTicket :exec
INSERT INTO ticket (id, number, competition_id, registration_code, competitor_id, created_at, claimed_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateTicket :exec
UPDATE ticket SET number = ?, competition_id = ?, registration_code = ?, competitor_id = ?, created_at = ?, claimed_at = ? WHERE id = ?;

-- name: LockCompetition :one
SELECT id FROM competition WHERE id = ? FOR UPDATE;

-- name: GetCompetitorsByCategory :many
SELECT sqlc.embed(competitor), result.*
FROM competitor
LEFT JOIN result ON result.competitor_id = id
WHERE category_id = sqlc.arg(category_id);

-- name: GetCompetitorsByCompetition :many
SELECT sqlc.embed(competitor), result.*
FROM competitor
LEFT JOIN result ON result.competitor_id = id
WHERE competition_id = sqlc.arg(competition_id);

-- name: DeleteCompetitor :exec
DELETE FROM competitor
WHERE id = ?;

-- name: CountCompetitors :one
SELECT COUNT(*)
FROM competitor
WHERE competition_id = sqlc.arg(competition_id);

-- name: UpsertCompetitor :execlastid
INSERT INTO
	competitor (id, organizer_id, competition_id, name, category_id, entered, disqualified, withdrawn_from_finals, scrubbed_at, scrub_before)
VALUES
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    competition_id = VALUES(competition_id),
    name = VALUES(name),
    category_id = VALUES(category_id),
    entered = VALUES(entered),
    disqualified = VALUES(disqualified),
    withdrawn_from_finals = VALUES(withdrawn_from_finals),
    scrubbed_at = VALUES(scrubbed_at),
    scrub_before = VALUES(scrub_before);

-- name: InsertCompetitor :execlastid
INSERT INTO
	competitor (id, organizer_id, competition_id, name, category_id, entered, disqualified, withdrawn_from_finals, scrubbed_at, scrub_before)
VALUES
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpsertResult :exec
INSERT INTO
    result (competitor_id, timestamp, score, placement, finalist, rank_order)
VALUES
    (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    timestamp = VALUES(timestamp),
    score = VALUES(score),
    placement = VALUES(placement),
    finalist = VALUES(finalist),
    rank_order = VALUES(rank_order);

-- name: GetCategory :one
SELECT *
FROM category
WHERE id = ?;

-- name: GetCategoriesByCompetition :many
SELECT *
FROM category
WHERE competition_id = sqlc.arg(competition_id);

-- name: DeleteCategory :exec
DELETE FROM category
WHERE id = ?;

-- name: UpsertCategory :execlastid
INSERT INTO 
	category (id, organizer_id, competition_id, name, description, time_begin, time_end)
VALUES 
	(?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    competition_id = VALUES(competition_id),
    name = VALUES(name),
    description = VALUES(description),
    time_begin = VALUES(time_begin),
    time_end = VALUES(time_end);

-- name: GetCompetition :one
SELECT sqlc.embed(competition), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM competition
LEFT JOIN category cc ON cc.competition_id = competition.id
LEFT JOIN competitor c ON c.competition_id = competition.id
WHERE competition.id = ?
GROUP BY competition.id;

-- name: GetAllCompetitions :many
SELECT sqlc.embed(competition), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM competition
LEFT JOIN category cc ON cc.competition_id = competition.id
LEFT JOIN competitor c ON c.competition_id = competition.id
GROUP BY competition.id;

-- name: UpsertCompetition :exec
INSERT INTO 
	competition (id, organizer_id, archived_at, name, description, location, country, qualifying_problems, finalists, use_points, pooled_points, max_attempts, point_deduction_tenths, info, grace_period, name_retention_time, created, created_by, duplicated_from)
VALUES 
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    archived_at = VALUES(archived_at),
    name = VALUES(name),
    description = VALUES(description),
    location = VALUES(location),
    country = VALUES(country),
    qualifying_problems = VALUES(qualifying_problems),
    finalists = VALUES(finalists),
    use_points = VALUES(use_points),
    pooled_points = VALUES(pooled_points),
    max_attempts = VALUES(max_attempts),
    point_deduction_tenths = VALUES(point_deduction_tenths),
    info = VALUES(info),
    grace_period = VALUES(grace_period),
    name_retention_time = VALUES(name_retention_time),
    created = VALUES(created),
    created_by = VALUES(created_by),
    duplicated_from = VALUES(duplicated_from);

-- name: DeleteCompetition :exec
DELETE FROM competition
WHERE id = ?;

-- name: GetCompetitionsByOrganizer :many
SELECT sqlc.embed(competition), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM competition
LEFT JOIN category cc ON cc.competition_id = competition.id
LEFT JOIN competitor c ON c.competition_id = competition.id
WHERE competition.organizer_id = ?
GROUP BY competition.id;

-- name: GetCompetitionsByIdentity :many
SELECT sqlc.embed(competition), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM competition
JOIN identity_organizer io ON io.organizer_id = competition.organizer_id
LEFT JOIN category cc ON cc.competition_id = competition.id
LEFT JOIN competitor c ON c.competition_id = competition.id
WHERE io.identity_id = ?
GROUP BY competition.id;

-- name: GetCompetitionsCurrentlyRunningOrByStartTime :many
SELECT sqlc.embed(competition), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end
FROM competition
JOIN category cc ON cc.competition_id = competition.id
WHERE archived_at IS NULL
GROUP BY competition.id
HAVING NOW() BETWEEN time_begin AND DATE_ADD(time_end, INTERVAL (competition.grace_period + 15) MINUTE)
    OR time_begin BETWEEN sqlc.arg(earliest_start_time) AND sqlc.arg(latest_start_time);

-- name: GetProblem :one
SELECT *
FROM problem
WHERE id = ?;

-- name: GetProblemByLabel :one
SELECT *
FROM problem
WHERE competition_id = sqlc.arg(competition_id) AND label = ?;

-- name: GetProblemsByCompetition :many
SELECT *
FROM problem
WHERE competition_id = sqlc.arg(competition_id);

-- name: DeleteProblem :exec
DELETE FROM problem
WHERE id = ?;

-- name: UpsertProblem :execlastid
INSERT INTO 
	problem (id, organizer_id, competition_id, label, hold_color_primary, hold_color_secondary, zone_1_enabled, zone_2_enabled, description, points_zone_1, points_zone_2, points_top, flash_bonus)
VALUES 
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    competition_id = VALUES(competition_id),
    label = VALUES(label),
    hold_color_primary = VALUES(hold_color_primary),
    hold_color_secondary = VALUES(hold_color_secondary),
    zone_1_enabled = VALUES(zone_1_enabled),
    zone_2_enabled = VALUES(zone_2_enabled),
    description = VALUES(description),
    points_zone_1 = VALUES(points_zone_1),
    points_zone_2 = VALUES(points_zone_2),
    points_top = VALUES(points_top),
    flash_bonus = VALUES(flash_bonus);

-- name: GetTick :one
SELECT *
FROM tick
WHERE id = ?;

-- name: GetTickByCompetitorAndProblem :one
SELECT *
FROM tick
WHERE competitor_id = sqlc.arg(competitor_id) AND problem_id = ?;

-- name: GetTicksByCompetitor :many
SELECT *
FROM tick
WHERE competitor_id = sqlc.arg(competitor_id);

-- name: GetTicksByCompetition :many
SELECT *
FROM tick
WHERE competition_id = sqlc.arg(competition_id);

-- name: GetTicksByProblem :many
SELECT *
FROM tick
WHERE problem_id = ?;

-- name: DeleteTick :exec
DELETE
FROM tick
WHERE id = ?;

-- name: UpsertTick :execresult
INSERT INTO
    tick (id, organizer_id, competition_id, competitor_id, problem_id, timestamp, revision, top, attempts_top, zone_1, attempts_zone_1, zone_2, attempts_zone_2)
VALUES
    (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = IF(VALUES(revision) > revision, VALUES(organizer_id), organizer_id),
    competition_id = IF(VALUES(revision) > revision, VALUES(competition_id), competition_id),
    competitor_id = IF(VALUES(revision) > revision, VALUES(competitor_id), competitor_id),
    problem_id = IF(VALUES(revision) > revision, VALUES(problem_id), problem_id),
    timestamp = IF(VALUES(revision) > revision, VALUES(timestamp), timestamp),
    top = IF(VALUES(revision) > revision, VALUES(top), top),
    attempts_top = IF(VALUES(revision) > revision, VALUES(attempts_top), attempts_top),
    zone_1 = IF(VALUES(revision) > revision, VALUES(zone_1), zone_1),
    attempts_zone_1 = IF(VALUES(revision) > revision, VALUES(attempts_zone_1), attempts_zone_1),
    zone_2 = IF(VALUES(revision) > revision, VALUES(zone_2), zone_2),
    attempts_zone_2 = IF(VALUES(revision) > revision, VALUES(attempts_zone_2), attempts_zone_2),
    revision = GREATEST(revision, VALUES(revision));

-- name: UpsertOrganizer :execlastid
INSERT INTO
    organizer (id, name)
VALUES
    (?, ?)
ON DUPLICATE KEY UPDATE
    name = VALUES(name);

-- name: GetIdentityProfile :one
SELECT identity.id, COALESCE(identity.username, '') AS username, identity.email,
    EXISTS(SELECT 1 FROM identity_admin WHERE identity_admin.identity_id = identity.id) AS admin
FROM identity WHERE identity.id = ?;

-- name: GetIdentityProfilesByOrganizer :many
SELECT identity.id, COALESCE(identity.username, '') AS username, identity.email,
    EXISTS(SELECT 1 FROM identity_admin WHERE identity_admin.identity_id = identity.id) AS admin
FROM identity JOIN identity_organizer io ON io.identity_id = identity.id
WHERE io.organizer_id = ?;

-- name: GetOrganizer :one
SELECT *
FROM organizer
WHERE id = ?;

-- name: GetAllOrganizers :many
SELECT *
FROM organizer;

-- name: GetRaffle :one
SELECT *
FROM raffle
WHERE id = ?;

-- name: GetRafflesByCompetition :many
SELECT *
FROM raffle
WHERE competition_id = sqlc.arg(competition_id);

-- name: UpsertRaffle :execlastid
INSERT INTO
    raffle (id, organizer_id, competition_id)
VALUES
    (?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    competition_id = VALUES(competition_id);

-- name: DeleteRaffle :exec
DELETE FROM raffle
WHERE id = ?;

-- name: GetRaffleWinners :many
SELECT sqlc.embed(raffle_winner), competitor.name, competitor.scrubbed_at
FROM raffle_winner
JOIN competitor ON competitor.id = raffle_winner.competitor_id
WHERE raffle_id = ?;

-- name: UpsertRaffleWinner :execlastid
INSERT INTO
    raffle_winner (id, organizer_id, raffle_id, competitor_id, timestamp)
VALUES
    (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    raffle_id = VALUES(raffle_id),
    competitor_id = VALUES(competitor_id),
    timestamp = VALUES(timestamp); 

-- name: DeleteRaffleWinner :exec
DELETE FROM raffle_winner
WHERE id = ?;

-- name: GetOrganizerInvitesByOrganizer :many
SELECT sqlc.embed(organizer_invite), organizer.name
FROM organizer_invite
JOIN organizer ON organizer.id = organizer_invite.organizer_id
WHERE organizer_id = ?;

-- name: GetOrganizerInvite :one
SELECT sqlc.embed(organizer_invite), organizer.name
FROM organizer_invite
JOIN organizer ON organizer.id = organizer_invite.organizer_id
WHERE organizer_invite.id = ?;

-- name: InsertOrganizerInvite :exec
INSERT INTO
    organizer_invite (id, organizer_id, expires_at)
VALUES
    (?, ?, ?);

-- name: DeleteOrganizerInvite :exec
DELETE FROM organizer_invite
WHERE id = ?;

-- name: GetScrubEligibleCompetitors :many
SELECT sqlc.embed(competitor), result.*
FROM competitor
LEFT JOIN result ON result.competitor_id = id
WHERE competitor.name != ''
  AND competitor.scrubbed_at IS NULL
  AND competitor.scrub_before < ?;

-- name: GetGlobalStats :one
SELECT
    COUNT(DISTINCT competition.id) AS competitions,
    COUNT(DISTINCT CASE WHEN competitor.entered IS NOT NULL THEN competitor.id END) AS competitors,
    COUNT(tick.id) AS ticks
FROM competition
LEFT JOIN competitor
    ON competitor.competition_id = competition.id AND competitor.disqualified = FALSE
LEFT JOIN tick ON tick.competitor_id = competitor.id AND tick.competition_id = competition.id
WHERE competition.archived_at IS NULL;

-- name: EnsureEmailAuthLimit :exec
INSERT INTO email_auth_limit (rate_key, window_start) VALUES (?, '2000-01-01')
ON DUPLICATE KEY UPDATE rate_key = rate_key;

-- name: LockEmailAuthLimit :one
SELECT * FROM email_auth_limit WHERE rate_key = ? FOR UPDATE;

-- name: StoreEmailAuthLimit :exec
UPDATE email_auth_limit SET window_start = ?, issued = ?, verified = ?, last_issued_at = ? WHERE rate_key = ?;

-- name: InsertEmailChallenge :exec
INSERT INTO email_challenge (id, email, code_hash, context_hash, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: GetEmailChallenge :one
SELECT * FROM email_challenge WHERE id = ? FOR UPDATE;

-- name: UpdateEmailChallenge :exec
UPDATE email_challenge SET failed_attempts = ?, consumed_at = ? WHERE id = ?;
-- name: InsertDevicePairing :exec
INSERT INTO device_pairing (session_id, code_hash, created_at, expires_at) VALUES (?, ?, ?, ?);

-- name: GetDevicePairing :one
SELECT * FROM device_pairing WHERE session_id = ?;

-- name: LockDevicePairing :one
SELECT * FROM device_pairing WHERE session_id = ? FOR UPDATE;

-- name: FindDevicePairing :one
SELECT * FROM device_pairing WHERE code_hash = ? FOR UPDATE;

-- name: UpdateDevicePairing :exec
UPDATE device_pairing SET code_hash = ?, expires_at = ?, consumed_at = ?, name = ? WHERE session_id = ?;

-- name: HasPersonalAccess :one
SELECT EXISTS(SELECT 1 FROM identity_competitor ic WHERE ic.identity_id = sqlc.arg(identity_id) FOR UPDATE)
 OR EXISTS(SELECT 1 FROM identity_organizer io WHERE io.identity_id = sqlc.arg(identity_id) FOR UPDATE)
 OR EXISTS(SELECT 1 FROM identity_admin ia WHERE ia.identity_id = sqlc.arg(identity_id) FOR UPDATE) AS allowed;

-- name: AssignIdentityRegistrationGranter :exec
INSERT INTO identity_registration_granter (identity_id, competition_id, created_at, expires_at, revoked_at) VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE created_at = VALUES(created_at), expires_at = VALUES(expires_at), revoked_at = VALUES(revoked_at);

-- name: GetRegistrationGranters :many
SELECT * FROM identity_registration_granter WHERE competition_id = ?;

-- name: HasIdentityRegistrationGranter :one
SELECT EXISTS(SELECT 1 FROM identity_registration_granter rg
 WHERE rg.identity_id = ? AND rg.competition_id = ? AND rg.revoked_at IS NULL
 AND rg.expires_at > sqlc.arg(now)) AS allowed;

-- name: GetRegistrationDevices :many
SELECT rg.*, dp.name, s.expires_at AS session_expires_at, s.revoked_at AS session_revoked_at FROM identity_registration_granter rg
 JOIN session s ON s.identity_id = rg.identity_id
 JOIN device_pairing dp ON dp.session_id = s.id
 WHERE rg.competition_id = ?;

-- name: GetSessionRegistrationDevices :many
SELECT rg.*, dp.name, s.expires_at AS session_expires_at, s.revoked_at AS session_revoked_at FROM identity_registration_granter rg
 JOIN session s ON s.identity_id = rg.identity_id
 JOIN device_pairing dp ON dp.session_id = s.id
 WHERE s.id = ?;

-- name: RenameRegistrationDevice :exec
UPDATE device_pairing dp JOIN session s ON s.id = dp.session_id SET dp.name = ? WHERE s.identity_id = ?;

-- name: RevokeRegistrationDevice :exec
UPDATE identity_registration_granter SET revoked_at = COALESCE(revoked_at, ?) WHERE identity_id = ? AND competition_id = ?;
