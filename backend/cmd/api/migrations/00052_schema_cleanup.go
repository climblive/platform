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
			DROP FOREIGN KEY fk_competition_3,
			DROP INDEX fk_competition_3,
			DROP COLUMN series_id,
			ALTER COLUMN grace_period SET DEFAULT 15,
			ADD INDEX ix_competition_archived_at (archived_at),
			ADD CONSTRAINT ck_competition_rules CHECK (
				qualifying_problems >= 0 AND finalists >= 0 AND max_attempts >= 0
				AND grace_period >= 0 AND name_retention_time >= 0)`,
		"DROP TABLE series",
		`ALTER TABLE category
			DROP COLUMN color,
			ADD CONSTRAINT ck_category_time_range CHECK (time_end > time_begin)`,
		`ALTER TABLE competitor
			ALTER COLUMN entered SET DEFAULT NULL,
			DROP INDEX index6,
			ADD INDEX index6 (scrubbed_at, scrub_before)`,
		`ALTER TABLE problem
			ADD CONSTRAINT ck_problem_points CHECK (
				points_top >= 0 AND points_zone_1 >= 0 AND points_zone_2 >= 0 AND flash_bonus >= 0)`,
		"UPDATE tick SET revision = 1 WHERE revision = 0",
		`ALTER TABLE tick
			ALTER COLUMN revision SET DEFAULT 1,
			ADD INDEX ix_tick_competition (competition_id),
			ADD CONSTRAINT ck_tick_revision CHECK (revision >= 1),
			ADD CONSTRAINT ck_tick_attempts CHECK (
				attempts_top >= 0 AND attempts_zone_1 >= 0 AND attempts_zone_2 >= 0)`,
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
