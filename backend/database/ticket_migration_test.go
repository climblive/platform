package database_test

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/climblive/platform/backend/cmd/api/migrations"
	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
)

func TestTicketMigration(t *testing.T) {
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
	_, err = provider.UpTo(ctx, 52)
	require.NoError(t, err)
	for _, query := range []string{
		`INSERT INTO organizer (id, name) VALUES (1, 'Organizer')`,
		`INSERT INTO competition (id, organizer_id, name, qualifying_problems, finalists) VALUES ('019b4000-0000-7000-8000-000000000001', 1, 'Competition', 0, 0)`,
		`INSERT INTO category (id, organizer_id, competition_id, name, time_begin, time_end) VALUES (1, 1, '019b4000-0000-7000-8000-000000000001', 'Open', '2026-12-01', '2026-12-31')`,
		`INSERT INTO competitor (id, organizer_id, competition_id, registration_code) VALUES (10, 1, '019b4000-0000-7000-8000-000000000001', 'OLD00010')`,
		`INSERT INTO competitor (id, organizer_id, competition_id, registration_code, category_id, name, entered) VALUES (11, 1, '019b4000-0000-7000-8000-000000000001', 'OLD00011', 1, 'Alice', '2026-12-20')`,
		`INSERT INTO result (competitor_id, timestamp, score, placement, finalist, rank_order) VALUES (11, '2026-12-20', '100p', 1, 1, 1)`,
	} {
		_, err := db.ExecContext(ctx, query)
		require.NoError(t, err)
	}
	_, err = provider.UpTo(ctx, 53)
	require.NoError(t, err)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM competitor`).Scan(&count))
	assert.Equal(t, 1, count)
	var competitorID sql.NullInt32
	var claimedAt sql.NullTime
	require.NoError(t, db.QueryRowContext(ctx, `SELECT competitor_id, claimed_at FROM ticket WHERE registration_code = 'OLD00010'`).Scan(&competitorID, &claimedAt))
	assert.False(t, competitorID.Valid)
	assert.False(t, claimedAt.Valid)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT competitor_id, claimed_at FROM ticket WHERE registration_code = 'OLD00011'`).Scan(&competitorID, &claimedAt))
	assert.EqualValues(t, 11, competitorID.Int32)
	assert.True(t, claimedAt.Valid)
	var name, score string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT competitor.name, result.score FROM competitor JOIN result ON result.competitor_id = competitor.id WHERE competitor.id = 11`).Scan(&name, &score))
	assert.Equal(t, "Alice", name)
	assert.Equal(t, "100p", score)
	_, err = provider.DownTo(ctx, 52)
	require.NoError(t, err)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM competitor WHERE registration_code IN ('OLD00010', 'OLD00011')`).Scan(&count))
	assert.Equal(t, 2, count)
	_, err = provider.UpTo(ctx, 53)
	require.NoError(t, err)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ticket`).Scan(&count))
	assert.Equal(t, 2, count)
}
