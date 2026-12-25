package migrations

import (
	"context"
	"database/sql"
	"uuid"

	"github.com/go-errors/errors"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upLegacyIdentities, downLegacyIdentities)
}

func upLegacyIdentities(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "SELECT id, username FROM user ORDER BY id")
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer func() { _ = rows.Close() }()
	type legacyUser struct {
		id       int32
		username string
	}
	var users []legacyUser
	for rows.Next() {
		var user legacyUser
		if err := rows.Scan(&user.id, &user.username); err != nil {
			return errors.Wrap(err, 0)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return errors.Wrap(err, 0)
	}
	if err := rows.Close(); err != nil {
		return errors.Wrap(err, 0)
	}
	for _, user := range users {
		id := uuid.NewV4().String()
		if _, err := tx.ExecContext(ctx, "INSERT INTO identity (id) VALUES (?)", id); err != nil {
			return errors.Wrap(err, 0)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO legacy_identity (user_id, identity_id) VALUES (?, ?)", user.id, id); err != nil {
			return errors.Wrap(err, 0)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO cognito_identity (identity_id, username) VALUES (?, ?)", id, user.username); err != nil {
			return errors.Wrap(err, 0)
		}
	}
	return nil
}

func downLegacyIdentities(context.Context, *sql.Tx) error {
	return errors.New("identity backfill is irreversible; restore the pre-migration backup rather than replacing permanent identity IDs")
}
