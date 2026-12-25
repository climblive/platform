package database_test

import (
	"database/sql"
	"os"
	"strings"
	"testing"
	"uuid"

	_ "github.com/climblive/platform/backend/cmd/api/migrations"
	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
)

func TestIdentityMigrationAndRoleConstraints(t *testing.T) {
	ctx := t.Context()
	container, err := mariadb.Run(ctx, "mariadb:10.11", mariadb.WithDatabase("climblive"), mariadb.WithUsername("climblive"), mariadb.WithPassword("password"))
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)
	dsn, err := container.ConnectionString(ctx, "parseTime=true")
	require.NoError(t, err)
	db, err := sql.Open("mysql", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	provider, err := goose.NewProvider(goose.DialectMySQL, db, os.DirFS("../cmd/api/migrations"))
	require.NoError(t, err)
	_, err = provider.UpTo(ctx, 53)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO user (id, username, admin) VALUES (1, 'trusted-username', 1)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO organizer (id, name) VALUES (1, 'Existing organizer')`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO user_organizer (user_id, organizer_id) VALUES (1, 1)`)
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	var id, username string
	var email sql.NullString
	require.NoError(t, db.QueryRowContext(ctx, `SELECT identity.id, identity.email, cognito_identity.username FROM identity JOIN cognito_identity ON cognito_identity.identity_id = identity.id`).Scan(&id, &email, &username))
	_, err = uuid.Parse(id)
	require.NoError(t, err)
	assert.Equal(t, "trusted-username", username)
	assert.False(t, email.Valid)
	_, err = db.ExecContext(ctx, `INSERT INTO identity_admin (identity_id, verified_email) VALUES (?, 'unverified@example.com')`, id)
	require.Error(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO identity_organizer (identity_id, organizer_id, verified_email) VALUES (?, 1, 'unverified@example.com')`, id)
	require.Error(t, err)
	_, err = db.ExecContext(ctx, `UPDATE identity SET email = 'Alice@example.com' WHERE id = ?`, id)
	require.NoError(t, err)
	script, err := os.ReadFile("backfill_identity_roles.sql")
	require.NoError(t, err)
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	for range 2 {
		for _, statement := range strings.Split(string(script), ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			_, err := conn.ExecContext(ctx, statement)
			require.NoError(t, err)
		}
	}
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity_admin WHERE identity_id = ?`, id).Scan(&count))
	assert.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity_organizer WHERE identity_id = ? AND organizer_id = 1`, id).Scan(&count))
	assert.Equal(t, 1, count)
	_, err = db.ExecContext(ctx, `UPDATE identity SET email = NULL WHERE id = ?`, id)
	require.Error(t, err)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT username FROM user WHERE id = 1`).Scan(&username))
	assert.Equal(t, "trusted-username", username)
	var currentID string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT identity_id FROM legacy_identity WHERE user_id = 1`).Scan(&currentID))
	assert.Equal(t, id, currentID)
	competitionID := uuid.NewV4().String()
	_, err = db.ExecContext(ctx, `INSERT INTO competition (id, organizer_id, name, qualifying_problems, finalists) VALUES (?, 1, 'Competition', 0, 0)`, competitionID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO competitor (id, organizer_id, competition_id, registration_code) VALUES (1, 1, ?, '11111111'), (2, 1, ?, '22222222')`, competitionID, competitionID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, 1)`, id, competitionID)
	require.NoError(t, err)
	anonymousID := uuid.NewV4().String()
	_, err = db.ExecContext(ctx, `INSERT INTO identity (id) VALUES (?)`, anonymousID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, 1)`, anonymousID, competitionID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, 2)`, id, competitionID)
	require.Error(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, 1)`, anonymousID, uuid.NewV4().String())
	require.Error(t, err)
}
