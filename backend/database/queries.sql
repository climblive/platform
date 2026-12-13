-- name: GetCompetitor :one
SELECT sqlc.embed(contender), result.*
FROM contender
LEFT JOIN result ON result.contender_id = id
WHERE id = ?;

-- name: GetCompetitorByCode :one
SELECT sqlc.embed(contender), result.*
FROM contender
LEFT JOIN result ON result.contender_id = id
WHERE registration_code = ?;

-- name: GetCompetitorsByCategory :many
SELECT sqlc.embed(contender), result.*
FROM contender
LEFT JOIN result ON result.contender_id = id
WHERE class_id = sqlc.arg(category_id);

-- name: GetCompetitorsByCompetition :many
SELECT sqlc.embed(contender), result.*
FROM contender
LEFT JOIN result ON result.contender_id = id
WHERE contest_id = sqlc.arg(competition_id);

-- name: DeleteCompetitor :exec
DELETE FROM contender
WHERE id = ?;

-- name: CountCompetitors :one
SELECT COUNT(*)
FROM contender
WHERE contest_id = sqlc.arg(competition_id);

-- name: UpsertCompetitor :execlastid
INSERT INTO
	contender (id, organizer_id, contest_id, registration_code, name, class_id, entered, disqualified, withdrawn_from_finals, scrubbed_at, scrub_before)
VALUES
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    contest_id = VALUES(contest_id),
    registration_code = VALUES(registration_code),
    name = VALUES(name),
    class_id = VALUES(class_id),
    entered = VALUES(entered),
    disqualified = VALUES(disqualified),
    withdrawn_from_finals = VALUES(withdrawn_from_finals),
    scrubbed_at = VALUES(scrubbed_at),
    scrub_before = VALUES(scrub_before);

-- name: UpsertResult :exec
INSERT INTO
    result (contender_id, timestamp, score, placement, finalist, rank_order)
VALUES
    (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    timestamp = VALUES(timestamp),
    score = VALUES(score),
    placement = VALUES(placement),
    finalist = VALUES(finalist),
    rank_order = VALUES(rank_order);

-- name: GetCategory :one
SELECT sqlc.embed(comp_class)
FROM comp_class
WHERE id = ?;

-- name: GetCategoriesByCompetition :many
SELECT sqlc.embed(comp_class)
FROM comp_class
WHERE contest_id = sqlc.arg(competition_id);

-- name: DeleteCategory :exec
DELETE FROM comp_class
WHERE id = ?;

-- name: UpsertCategory :execlastid
INSERT INTO 
	comp_class (id, organizer_id, contest_id, name, description, color, time_begin, time_end)
VALUES 
	(?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    contest_id = VALUES(contest_id),
    name = VALUES(name),
    description = VALUES(description),
    color = VALUES(color),
    time_begin = VALUES(time_begin),
    time_end = VALUES(time_end);

-- name: GetCompetition :one
SELECT sqlc.embed(contest), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM contest
LEFT JOIN comp_class cc ON cc.contest_id = contest.id
LEFT JOIN contender c ON c.contest_id = contest.id
WHERE contest.id = ?
GROUP BY contest.id;

-- name: GetAllCompetitions :many
SELECT sqlc.embed(contest), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM contest
LEFT JOIN comp_class cc ON cc.contest_id = contest.id
LEFT JOIN contender c ON c.contest_id = contest.id
GROUP BY contest.id;

-- name: UpsertCompetition :execlastid
INSERT INTO 
	contest (id, organizer_id, archived_at, series_id, name, description, location, country, qualifying_problems, finalists, use_points, pooled_points, max_attempts, point_deduction, info, grace_period, name_retention_time, created, duplicated_from)
VALUES 
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    archived_at = VALUES(archived_at),
    series_id = VALUES(series_id),
    name = VALUES(name),
    description = VALUES(description),
    location = VALUES(location),
    country = VALUES(country),
    qualifying_problems = VALUES(qualifying_problems),
    finalists = VALUES(finalists),
    use_points = VALUES(use_points),
    pooled_points = VALUES(pooled_points),
    max_attempts = VALUES(max_attempts),
    point_deduction = VALUES(point_deduction),
    info = VALUES(info),
    grace_period = VALUES(grace_period),
    name_retention_time = VALUES(name_retention_time),
    created = VALUES(created),
    duplicated_from = VALUES(duplicated_from);

-- name: DeleteCompetition :exec
DELETE FROM contest
WHERE id = ?;

-- name: GetCompetitionsByOrganizer :many
SELECT sqlc.embed(contest), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM contest
LEFT JOIN comp_class cc ON cc.contest_id = contest.id
LEFT JOIN contender c ON c.contest_id = contest.id
WHERE contest.organizer_id = ?
GROUP BY contest.id;

-- name: GetCompetitionsByUser :many
SELECT sqlc.embed(contest), MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end, COUNT(DISTINCT CASE WHEN c.entered IS NOT NULL THEN c.id END) AS registered_competitors
FROM contest
JOIN user_organizer uo ON uo.organizer_id = contest.organizer_id
LEFT JOIN comp_class cc ON cc.contest_id = contest.id
LEFT JOIN contender c ON c.contest_id = contest.id
WHERE uo.user_id = ?
GROUP BY contest.id;

-- name: GetCompetitionsCurrentlyRunningOrByStartTime :many
SELECT
	*
FROM (
    SELECT contest.*, MIN(cc.time_begin) AS time_begin, MAX(cc.time_end) AS time_end
    FROM contest
    JOIN comp_class cc ON cc.contest_id = contest.id
    WHERE archived_at IS NULL
    GROUP BY contest.id) AS sub
WHERE
    NOW() BETWEEN sub.time_begin AND DATE_ADD(sub.time_end, INTERVAL (sub.grace_period + 15) MINUTE)
	OR sub.time_begin BETWEEN sqlc.arg(earliest_start_time) AND sqlc.arg(latest_start_time);

-- name: GetProblem :one
SELECT sqlc.embed(problem)
FROM problem
WHERE id = ?;

-- name: GetProblemByLabel :one
SELECT sqlc.embed(problem)
FROM problem
WHERE contest_id = sqlc.arg(competition_id) AND label = ?;

-- name: GetProblemsByCompetition :many
SELECT sqlc.embed(problem)
FROM problem
WHERE contest_id = sqlc.arg(competition_id);

-- name: DeleteProblem :exec
DELETE FROM problem
WHERE id = ?;

-- name: UpsertProblem :execlastid
INSERT INTO 
	problem (id, organizer_id, contest_id, label, hold_color_primary, hold_color_secondary, zone_1_enabled, zone_2_enabled, description, points_zone_1, points_zone_2, points_top, flash_bonus)
VALUES 
	(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    contest_id = VALUES(contest_id),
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
SELECT sqlc.embed(tick)
FROM tick
WHERE id = ?;

-- name: GetTickByCompetitorAndProblem :one
SELECT sqlc.embed(tick)
FROM tick
WHERE contender_id = sqlc.arg(competitor_id) AND problem_id = ?;

-- name: GetTicksByCompetitor :many
SELECT sqlc.embed(tick)
FROM tick
WHERE contender_id = sqlc.arg(competitor_id);

-- name: GetTicksByCompetition :many
SELECT sqlc.embed(tick)
FROM tick
WHERE contest_id = sqlc.arg(competition_id);

-- name: GetTicksByProblem :many
SELECT sqlc.embed(tick)
FROM tick
WHERE problem_id = ?;

-- name: DeleteTick :exec
DELETE
FROM tick
WHERE id = ?;

-- name: UpsertTick :execresult
INSERT INTO
    tick (id, organizer_id, contest_id, contender_id, problem_id, timestamp, revision, top, attempts_top, zone_1, attempts_zone_1, zone_2, attempts_zone_2)
VALUES
    (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = IF(VALUES(revision) > revision, VALUES(organizer_id), organizer_id),
    contest_id = IF(VALUES(revision) > revision, VALUES(contest_id), contest_id),
    contender_id = IF(VALUES(revision) > revision, VALUES(contender_id), contender_id),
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

-- name: UpsertUser :execlastid
INSERT INTO
    user (id, username, admin)
VALUES
    (?, ?, ?)
ON DUPLICATE KEY UPDATE
    username = VALUES(username),
    admin = VALUES(admin);

-- name: GetUserByUsername :many
SELECT sqlc.embed(user), sqlc.embed(organizer)
FROM user
LEFT JOIN user_organizer uo ON uo.user_id = user.id
LEFT JOIN organizer ON organizer.id = uo.organizer_id
WHERE username = ?;

-- name: GetUsersByOrganizer :many
SELECT sqlc.embed(user)
FROM user
LEFT JOIN user_organizer uo ON uo.user_id = user.id
WHERE uo.organizer_id = ?;

-- name: AddUserToOrganizer :exec
INSERT INTO
    user_organizer (user_id, organizer_id)
VALUES
    (?, ?);

-- name: GetOrganizer :one
SELECT *
FROM organizer
WHERE id = ?;

-- name: GetAllOrganizers :many
SELECT *
FROM organizer;

-- name: GetRaffle :one
SELECT sqlc.embed(raffle)
FROM raffle
WHERE id = ?;

-- name: GetRafflesByCompetition :many
SELECT sqlc.embed(raffle)
FROM raffle
WHERE contest_id = sqlc.arg(competition_id);

-- name: UpsertRaffle :execlastid
INSERT INTO
    raffle (id, organizer_id, contest_id)
VALUES
    (?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    contest_id = VALUES(contest_id);

-- name: DeleteRaffle :exec
DELETE FROM raffle
WHERE id = ?;

-- name: GetRaffleWinners :many
SELECT sqlc.embed(raffle_winner), contender.name, contender.scrubbed_at
FROM raffle_winner
JOIN contender ON contender.id = raffle_winner.contender_id
WHERE raffle_id = ?;

-- name: UpsertRaffleWinner :execlastid
INSERT INTO
    raffle_winner (id, organizer_id, raffle_id, contender_id, timestamp)
VALUES
    (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    organizer_id = VALUES(organizer_id),
    raffle_id = VALUES(raffle_id),
    contender_id = VALUES(contender_id),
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
SELECT sqlc.embed(contender), result.*
FROM contender
LEFT JOIN result ON result.contender_id = id
WHERE contender.name != ''
  AND contender.scrub_before IS NOT NULL
  AND contender.scrub_before < ?;

-- name: GetGlobalStats :one
SELECT
    COUNT(DISTINCT competition.id) AS competitions,
    COUNT(DISTINCT CASE WHEN competitor.entered IS NOT NULL THEN competitor.id END) AS competitors,
    COUNT(tick.id) AS ticks
FROM contest AS competition
LEFT JOIN contender AS competitor
    ON competitor.contest_id = competition.id AND competitor.disqualified = FALSE
LEFT JOIN tick ON tick.contender_id = competitor.id AND tick.contest_id = competition.id
WHERE competition.archived_at IS NULL;
