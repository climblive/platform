package database_test

import (
	"context"
	"database/sql"
	"io"
	"os"
	"testing"

	_ "github.com/climblive/platform/backend/cmd/api/migrations"
	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
)

func TestMigrations(t *testing.T) {
	start := func(ctx context.Context, scripts ...string) *mariadb.MariaDBContainer {
		container, err := mariadb.Run(ctx, "mariadb:10.11",
			mariadb.WithDatabase("climblive"),
			mariadb.WithUsername("climblive"),
			mariadb.WithPassword("password"),
			mariadb.WithScripts(scripts...),
		)
		testcontainers.CleanupContainer(t, container)
		require.NoError(t, err)
		return container
	}

	dump := func(ctx context.Context, container *mariadb.MariaDBContainer) string {
		code, output, err := container.Exec(ctx, []string{
			"mysqldump", "-uclimblive", "-ppassword", "--skip-dump-date",
			"--ignore-table=climblive.goose_db_version", "climblive",
		}, exec.Multiplexed())
		require.NoError(t, err)
		data, err := io.ReadAll(output)
		require.NoError(t, err)
		require.Zero(t, code, "%s", data)
		return string(data)
	}

	ctx := t.Context()
	schema := dump(ctx, start(ctx, "climblive.sql"))

	container := start(ctx)
	dsn, err := container.ConnectionString(ctx, "parseTime=true")
	require.NoError(t, err)
	db, err := sql.Open("mysql", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	provider, err := goose.NewProvider(goose.DialectMySQL, db, os.DirFS("../cmd/api/migrations"))
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)

	require.Equal(t, schema, dump(ctx, container))
}
