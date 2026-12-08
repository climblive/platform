package migrations

import (
	"context"
	"database/sql"
	"uuid"

	"github.com/go-errors/errors"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTxContext(upCompetitionUUID, downCompetitionUUID)
}

func upCompetitionUUID(ctx context.Context, db *sql.DB) error {
	for _, phase := range []func(context.Context, *sql.DB) error{
		addCompetitionUUIDColumns,
		assignCompetitionUUIDs,
		backfillCompetitionReferences,
		replaceCompetitionKeys,
		restoreCompetitionConstraints,
	} {
		if err := phase(ctx, db); err != nil {
			return err
		}
	}
	return nil
}

func addCompetitionUUIDColumns(ctx context.Context, db *sql.DB) error {
	return execCompetitionMigration(ctx, db,
		"ALTER TABLE contest ADD COLUMN uuid_id VARCHAR(36) NULL",
		"ALTER TABLE contest ADD COLUMN duplicated_from_uuid VARCHAR(36) NULL AFTER duplicated_from",
		"ALTER TABLE comp_class ADD COLUMN competition_id VARCHAR(36) NULL AFTER organizer_id",
		"ALTER TABLE contender ADD COLUMN competition_id VARCHAR(36) NULL AFTER organizer_id",
		"ALTER TABLE problem ADD COLUMN competition_id VARCHAR(36) NULL AFTER organizer_id",
		"ALTER TABLE tick ADD COLUMN competition_id VARCHAR(36) NULL AFTER organizer_id",
		"ALTER TABLE raffle ADD COLUMN competition_id VARCHAR(36) NULL AFTER organizer_id",
	)
}

func assignCompetitionUUIDs(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT id FROM contest UNION SELECT duplicated_from FROM contest WHERE duplicated_from IS NOT NULL ORDER BY id")
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer func() { _ = rows.Close() }()

	var ids []int32
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err != nil {
			return errors.Wrap(err, 0)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return errors.Wrap(err, 0)
	}
	if err := rows.Close(); err != nil {
		return errors.Wrap(err, 0)
	}

	for _, id := range ids {
		newID := uuid.New().String()
		if _, err := db.ExecContext(ctx, "UPDATE contest SET uuid_id = ? WHERE id = ?", newID, id); err != nil {
			return errors.Wrap(err, 0)
		}
		if _, err := db.ExecContext(ctx, "UPDATE contest SET duplicated_from_uuid = ? WHERE duplicated_from = ?", newID, id); err != nil {
			return errors.Wrap(err, 0)
		}
	}
	return nil
}

func backfillCompetitionReferences(ctx context.Context, db *sql.DB) error {
	return execCompetitionMigration(ctx, db,
		"UPDATE comp_class JOIN contest ON contest.id = comp_class.contest_id SET comp_class.competition_id = contest.uuid_id",
		"UPDATE contender JOIN contest ON contest.id = contender.contest_id SET contender.competition_id = contest.uuid_id",
		"UPDATE problem JOIN contest ON contest.id = problem.contest_id SET problem.competition_id = contest.uuid_id",
		"UPDATE tick JOIN contest ON contest.id = tick.contest_id SET tick.competition_id = contest.uuid_id",
		"UPDATE raffle JOIN contest ON contest.id = raffle.contest_id SET raffle.competition_id = contest.uuid_id",
	)
}

func replaceCompetitionKeys(ctx context.Context, db *sql.DB) error {
	return execCompetitionMigration(ctx, db,
		"ALTER TABLE raffle_winner DROP FOREIGN KEY fk_raffle_winner_1, DROP FOREIGN KEY fk_raffle_winner_2",
		"ALTER TABLE tick DROP FOREIGN KEY fk_tick_1, DROP FOREIGN KEY fk_tick_2",
		"ALTER TABLE contender DROP FOREIGN KEY fk_contender_1, DROP FOREIGN KEY fk_contender_2",
		"ALTER TABLE comp_class DROP FOREIGN KEY fk_comp_class_1",
		"ALTER TABLE problem DROP FOREIGN KEY fk_problem_1",
		"ALTER TABLE raffle DROP FOREIGN KEY fk_raffle_1",
		"ALTER TABLE contest DROP FOREIGN KEY fk_contest_2, DROP FOREIGN KEY fk_contest_3",
		`ALTER TABLE tick
			DROP INDEX fk_tick_1_idx, DROP INDEX fk_tick_2_idx,
			DROP COLUMN contest_id,
			MODIFY COLUMN competition_id VARCHAR(36) NOT NULL`,
		`ALTER TABLE contender
			DROP INDEX fk_contender_1_idx, DROP INDEX fk_contender_2_idx, DROP INDEX index5, DROP INDEX index6,
			DROP COLUMN contest_id,
			MODIFY COLUMN competition_id VARCHAR(36) NOT NULL`,
		`ALTER TABLE comp_class
			DROP INDEX index3, DROP INDEX fk_comp_class_1_idx,
			DROP COLUMN contest_id,
			MODIFY COLUMN competition_id VARCHAR(36) NOT NULL`,
		`ALTER TABLE problem
			DROP INDEX fk_problem_1_idx, DROP INDEX label_contest_unique, DROP INDEX index5,
			DROP COLUMN contest_id,
			MODIFY COLUMN competition_id VARCHAR(36) NOT NULL`,
		`ALTER TABLE raffle
			DROP INDEX fk_raffle_1_idx,
			DROP COLUMN contest_id,
			MODIFY COLUMN competition_id VARCHAR(36) NOT NULL`,
		`ALTER TABLE contest
			DROP COLUMN id,
			DROP COLUMN duplicated_from,
			CHANGE COLUMN uuid_id id VARCHAR(36) NOT NULL FIRST,
			CHANGE COLUMN duplicated_from_uuid duplicated_from VARCHAR(36) NULL DEFAULT NULL,
			ADD PRIMARY KEY (id),
			DROP INDEX index5,
			RENAME INDEX fk_contest_2_idx TO fk_competition_2_idx,
			RENAME INDEX fk_contest_3 TO fk_competition_3`,
		"RENAME TABLE contest TO competition",
	)
}

func restoreCompetitionConstraints(ctx context.Context, db *sql.DB) error {
	return execCompetitionMigration(ctx, db,
		`ALTER TABLE competition
			ADD INDEX index5 (id, organizer_id),
			ADD CONSTRAINT fk_competition_2 FOREIGN KEY (organizer_id) REFERENCES organizer (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_competition_3 FOREIGN KEY (series_id, organizer_id) REFERENCES series (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE comp_class
			ADD INDEX index3 (id, competition_id),
			ADD INDEX fk_comp_class_1_idx (competition_id, organizer_id),
			ADD CONSTRAINT fk_comp_class_1 FOREIGN KEY (competition_id, organizer_id) REFERENCES competition (id, organizer_id) ON DELETE CASCADE ON UPDATE RESTRICT`,
		`ALTER TABLE contender
			ADD INDEX fk_contender_1_idx (class_id, competition_id),
			ADD INDEX fk_contender_2_idx (competition_id, organizer_id),
			ADD INDEX index5 (id, organizer_id, competition_id),
			ADD INDEX index6 (scrub_before, scrubbed_at, name),
			ADD CONSTRAINT fk_contender_1 FOREIGN KEY (class_id, competition_id) REFERENCES comp_class (id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_contender_2 FOREIGN KEY (competition_id, organizer_id) REFERENCES competition (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE problem
			ADD INDEX fk_problem_1_idx (competition_id, organizer_id),
			ADD UNIQUE INDEX label_competition_unique (label, competition_id),
			ADD INDEX index5 (id, organizer_id, competition_id),
			ADD CONSTRAINT fk_problem_1 FOREIGN KEY (competition_id, organizer_id) REFERENCES competition (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE tick
			ADD INDEX fk_tick_1_idx (problem_id, organizer_id, competition_id),
			ADD INDEX fk_tick_2_idx (contender_id, organizer_id, competition_id),
			ADD CONSTRAINT fk_tick_1 FOREIGN KEY (problem_id, organizer_id, competition_id) REFERENCES problem (id, organizer_id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_tick_2 FOREIGN KEY (contender_id, organizer_id, competition_id) REFERENCES contender (id, organizer_id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE raffle
			ADD INDEX fk_raffle_1_idx (competition_id, organizer_id),
			DROP INDEX index3,
			ADD INDEX index3 (id, organizer_id),
			ADD CONSTRAINT fk_raffle_1 FOREIGN KEY (competition_id, organizer_id) REFERENCES competition (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE raffle_winner
			ADD CONSTRAINT fk_raffle_winner_1 FOREIGN KEY (raffle_id, organizer_id) REFERENCES raffle (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_raffle_winner_2 FOREIGN KEY (contender_id, organizer_id) REFERENCES contender (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
	)
}

func execCompetitionMigration(ctx context.Context, db *sql.DB, statements ...string) error {
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return errors.WrapPrefix(err, statement, 0)
		}
	}
	return nil
}

func downCompetitionUUID(context.Context, *sql.DB) error {
	return errors.New("competition UUID migration is irreversible; restore the pre-migration backup")
}
