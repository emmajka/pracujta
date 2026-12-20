//go:build integration

package pgtest

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/andrei-polukhin/pgdbtemplate"
	pgdbtemplatepgx "github.com/andrei-polukhin/pgdbtemplate-pgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// defaultAdminURL is the test database in docker-compose.yml.
//
//nolint:gosec // A local test database, not a real credential.
const defaultAdminURL = "postgres://postgres:postgres@127.0.0.1:5433/postgres?sslmode=disable"

// templates is set by Run. Each package is its own test binary.
var templates *pgdbtemplate.TemplateManager

// AdminURL returns TEST_DATABASE_URL, or the test database in docker-compose.yml.
func AdminURL() string {
	if value := os.Getenv("TEST_DATABASE_URL"); value != "" {
		return value
	}

	return defaultAdminURL
}

// Run migrates a template database from every directory in migrationsDirs,
// runs the package's tests and drops the template. TestMain passes the result
// to os.Exit.
func Run(m *testing.M, migrationsDirs ...string) int {
	ctx := context.Background()
	adminURL := AdminURL()

	provider := pgdbtemplatepgx.NewConnectionProvider(func(database string) string {
		return pgdbtemplate.ReplaceDatabaseInConnectionString(adminURL, database)
	})
	defer provider.Close()

	manager, err := pgdbtemplate.NewTemplateManager(pgdbtemplate.Config{
		ConnectionProvider: provider,
		MigrationRunner: pgdbtemplate.NewFileMigrationRunner(
			migrationsDirs, pgdbtemplate.AlphabeticalMigrationFilesSorting),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "create template manager:", err)

		return 1
	}
	if err := manager.Initialize(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "prepare the test database (is it running? try make test-integration):", err)

		return 1
	}
	defer func() {
		if err := manager.Cleanup(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "clean up the test database:", err)
		}
	}()
	templates = manager

	return m.Run()
}

// NewPool clones the migrated template into a new database and returns a pool
// on it. The pool and the database are removed when the test ends.
func NewPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	require.NotNil(t, templates, "call pgtest.Run from TestMain")

	conn, name, err := templates.CreateTestDatabase(t.Context())
	require.NoError(t, err)
	require.NoError(t, conn.Close())
	t.Cleanup(func() {
		assert.NoError(t, templates.DropTestDatabase(context.Background(), name))
	})

	pool, err := pgxpool.New(t.Context(), pgdbtemplate.ReplaceDatabaseInConnectionString(AdminURL(), name))
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool
}
