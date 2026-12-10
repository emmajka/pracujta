//go:build integration

package pg_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/pg"
)

//nolint:gosec // The local test database in docker-compose.yml.
const poolDefaultAdminURL = "postgres://postgres:postgres@127.0.0.1:5433/postgres?sslmode=disable"

func poolAdminURL() string {
	if value := os.Getenv("TEST_DATABASE_URL"); value != "" {
		return value
	}

	return poolDefaultAdminURL
}

func TestNewPool_AppliesStatementTimeout(t *testing.T) {
	t.Parallel()

	// When
	pool, err := pg.NewPool(t.Context(), poolAdminURL())

	// Then
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	var actual string
	require.NoError(t, pool.QueryRow(t.Context(), "SHOW statement_timeout").Scan(&actual))
	assert.Equal(t, "15s", actual)
}
