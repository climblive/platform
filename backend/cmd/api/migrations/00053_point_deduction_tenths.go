package migrations

import (
	"context"
	"database/sql"

	"github.com/go-errors/errors"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTxContext(upPointDeductionTenths, downPointDeductionTenths)
}

func upPointDeductionTenths(ctx context.Context, db *sql.DB) error {
	var count int64
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM competition
		WHERE point_deduction < 0 OR point_deduction > 2147483647`).Scan(&count)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if count != 0 {
		return errors.Errorf("point deduction migration: resolve %d out-of-range values before retrying", count)
	}

	for _, statement := range []string{
		`ALTER TABLE competition
			ADD COLUMN point_deduction_tenths BIGINT NOT NULL DEFAULT 0 AFTER max_attempts`,
		`UPDATE competition SET point_deduction_tenths = FLOOR(point_deduction * 10)
			+ (point_deduction * 10 - FLOOR(point_deduction * 10) >= 0.5)`,
		`ALTER TABLE competition
			DROP COLUMN point_deduction,
			ADD CONSTRAINT ck_competition_point_deduction_tenths CHECK (
				point_deduction_tenths BETWEEN 0 AND 21474836470)`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return errors.WrapPrefix(err, statement, 0)
		}
	}
	return nil
}

func downPointDeductionTenths(context.Context, *sql.DB) error {
	return errors.New("point deduction rounding is irreversible; restore the pre-migration backup")
}
