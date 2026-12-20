package migrations

import (
	"context"
	"database/sql"

	"github.com/go-errors/errors"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTxContext(upSchemaCleanup, downSchemaCleanup)
}

func upSchemaCleanup(ctx context.Context, db *sql.DB) error {
	for _, check := range []struct {
		name  string
		query string
	}{
		{
			name: "competition rules",
			query: `SELECT COUNT(*) FROM competition
				WHERE qualifying_problems < 0 OR finalists < 0 OR max_attempts < 0
				OR point_deduction < 0 OR point_deduction > 2147483647
				OR grace_period < 0 OR name_retention_time < 0`,
		},
		{
			name:  "category time ranges",
			query: "SELECT COUNT(*) FROM category WHERE time_end <= time_begin",
		},
		{
			name: "problem points",
			query: `SELECT COUNT(*) FROM problem
				WHERE points_top < 0 OR points_zone_1 < 0 OR points_zone_2 < 0 OR flash_bonus < 0`,
		},
		{
			name: "tick attempts",
			query: `SELECT COUNT(*) FROM tick
				WHERE attempts_top < 0 OR attempts_zone_1 < 0 OR attempts_zone_2 < 0`,
		},
		{
			name:  "scrubbed competitor names",
			query: "SELECT COUNT(*) FROM competitor WHERE scrubbed_at IS NOT NULL AND name != ''",
		},
	} {
		var count int64
		if err := db.QueryRowContext(ctx, check.query).Scan(&count); err != nil {
			return errors.Wrap(err, 0)
		}
		if count != 0 {
			return errors.Errorf("schema cleanup: resolve %d incompatible rows for %s before retrying", count, check.name)
		}
	}

	for _, statement := range []string{
		`ALTER TABLE competition
			ADD COLUMN point_deduction_tenths BIGINT NOT NULL DEFAULT 0 AFTER max_attempts`,
		`UPDATE competition SET point_deduction_tenths = FLOOR(point_deduction * 10)
			+ (point_deduction * 10 - FLOOR(point_deduction * 10) >= 0.5)`,
		`ALTER TABLE competition
			DROP FOREIGN KEY fk_competition_3,
			DROP INDEX fk_competition_3,
			DROP COLUMN series_id,
			DROP COLUMN point_deduction,
			ALTER COLUMN grace_period SET DEFAULT 15,
			RENAME INDEX fk_competition_2_idx TO ix_competition_organizer,
			RENAME INDEX fk_competition_created_by_idx TO ix_competition_created_by,
			RENAME INDEX index5 TO ix_competition_id_organizer,
			ADD INDEX ix_competition_archived_at (archived_at),
			DROP FOREIGN KEY fk_competition_2,
			ADD CONSTRAINT fk_competition_organizer FOREIGN KEY (organizer_id)
				REFERENCES organizer (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT ck_competition_rules CHECK (
				qualifying_problems >= 0 AND finalists >= 0 AND max_attempts >= 0
				AND point_deduction_tenths BETWEEN 0 AND 21474836470
				AND grace_period >= 0 AND name_retention_time >= 0)`,
		"DROP TABLE series",
		`ALTER TABLE category
			DROP COLUMN color,
			RENAME INDEX index3 TO ix_category_id_competition,
			RENAME INDEX fk_category_1_idx TO ix_category_competition_organizer,
			DROP FOREIGN KEY fk_category_1,
			ADD CONSTRAINT fk_category_competition FOREIGN KEY (competition_id, organizer_id)
				REFERENCES competition (id, organizer_id) ON DELETE CASCADE ON UPDATE RESTRICT,
			ADD CONSTRAINT ck_category_time_range CHECK (time_end > time_begin)`,
		`ALTER TABLE competitor
			ALTER COLUMN entered SET DEFAULT NULL,
			DROP INDEX index6,
			ADD INDEX ix_competitor_scrub_pending (scrubbed_at, scrub_before),
			RENAME INDEX fk_competitor_1_idx TO ix_competitor_category_competition,
			RENAME INDEX registration_code_UNIQUE TO uq_competitor_registration_code,
			RENAME INDEX fk_competitor_2_idx TO ix_competitor_competition_organizer,
			RENAME INDEX index5 TO ix_competitor_id_organizer_competition,
			DROP FOREIGN KEY fk_competitor_1,
			DROP FOREIGN KEY fk_competitor_2,
			ADD CONSTRAINT fk_competitor_category FOREIGN KEY (category_id, competition_id)
				REFERENCES category (id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_competitor_competition FOREIGN KEY (competition_id, organizer_id)
				REFERENCES competition (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE problem
			RENAME INDEX fk_problem_1_idx TO ix_problem_competition_organizer,
			RENAME INDEX label_competition_unique TO uq_problem_label_competition,
			RENAME INDEX index5 TO ix_problem_id_organizer_competition,
			DROP FOREIGN KEY fk_problem_1,
			ADD CONSTRAINT fk_problem_competition FOREIGN KEY (competition_id, organizer_id)
				REFERENCES competition (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT ck_problem_points CHECK (
				points_top >= 0 AND points_zone_1 >= 0 AND points_zone_2 >= 0 AND flash_bonus >= 0)`,
		"UPDATE tick SET revision = 1 WHERE revision = 0",
		`ALTER TABLE tick
			ALTER COLUMN revision SET DEFAULT 1,
			ADD INDEX ix_tick_competition (competition_id),
			RENAME INDEX fk_tick_1_idx TO ix_tick_problem_organizer_competition,
			RENAME INDEX fk_tick_2_idx TO ix_tick_competitor_organizer_competition,
			RENAME INDEX index4 TO uq_tick_competitor_problem,
			DROP FOREIGN KEY fk_tick_1,
			DROP FOREIGN KEY fk_tick_2,
			ADD CONSTRAINT fk_tick_problem FOREIGN KEY (problem_id, organizer_id, competition_id)
				REFERENCES problem (id, organizer_id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_tick_competitor FOREIGN KEY (competitor_id, organizer_id, competition_id)
				REFERENCES competitor (id, organizer_id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT ck_tick_revision CHECK (revision >= 1),
			ADD CONSTRAINT ck_tick_attempts CHECK (
				attempts_top >= 0 AND attempts_zone_1 >= 0 AND attempts_zone_2 >= 0)`,
		"ALTER TABLE user RENAME INDEX username_UNIQUE TO uq_user_username",
		`ALTER TABLE user_organizer
			RENAME INDEX fk_user_organizer_2_idx TO ix_user_organizer_organizer,
			DROP FOREIGN KEY fk_user_organizer_1,
			DROP FOREIGN KEY fk_user_organizer_2,
			ADD CONSTRAINT fk_user_organizer_user FOREIGN KEY (user_id)
				REFERENCES user (id) ON DELETE CASCADE ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_user_organizer_organizer FOREIGN KEY (organizer_id)
				REFERENCES organizer (id) ON DELETE CASCADE ON UPDATE RESTRICT`,
		`ALTER TABLE raffle
			RENAME INDEX fk_raffle_1_idx TO ix_raffle_competition_organizer,
			RENAME INDEX index3 TO ix_raffle_id_organizer,
			DROP FOREIGN KEY fk_raffle_1,
			ADD CONSTRAINT fk_raffle_competition FOREIGN KEY (competition_id, organizer_id)
				REFERENCES competition (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE raffle_winner
			RENAME INDEX fk_raffle_winner_1_idx TO ix_raffle_winner_raffle_organizer,
			RENAME INDEX fk_raffle_winner_2_idx TO ix_raffle_winner_competitor_organizer,
			RENAME INDEX index4 TO uq_raffle_winner_raffle_competitor,
			DROP FOREIGN KEY fk_raffle_winner_1,
			DROP FOREIGN KEY fk_raffle_winner_2,
			ADD CONSTRAINT fk_raffle_winner_raffle FOREIGN KEY (raffle_id, organizer_id)
				REFERENCES raffle (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
			ADD CONSTRAINT fk_raffle_winner_competitor FOREIGN KEY (competitor_id, organizer_id)
				REFERENCES competitor (id, organizer_id) ON DELETE RESTRICT ON UPDATE RESTRICT`,
		`ALTER TABLE result
			DROP FOREIGN KEY fk_result_1,
			ADD CONSTRAINT fk_result_competitor FOREIGN KEY (competitor_id)
				REFERENCES competitor (id) ON DELETE CASCADE ON UPDATE CASCADE`,
		`ALTER TABLE organizer_invite
			RENAME INDEX fk_organizer_invite_1_idx TO ix_organizer_invite_organizer,
			DROP FOREIGN KEY fk_organizer_invite_1,
			ADD CONSTRAINT fk_organizer_invite_organizer FOREIGN KEY (organizer_id)
				REFERENCES organizer (id) ON DELETE CASCADE ON UPDATE CASCADE`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return errors.WrapPrefix(err, statement, 0)
		}
	}
	return nil
}

func downSchemaCleanup(context.Context, *sql.DB) error {
	return errors.New("schema cleanup is irreversible; restore the pre-migration backup")
}
