//go:build integration

package pg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

func TestNewPool_AppliesStatementTimeout(t *testing.T) {
	t.Parallel()

	// When
	pool, err := pg.NewPool(t.Context(), pgtest.AdminURL())

	// Then
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	var actual string
	require.NoError(t, pool.QueryRow(t.Context(), "SHOW statement_timeout").Scan(&actual))
	assert.Equal(t, "15s", actual)
}
