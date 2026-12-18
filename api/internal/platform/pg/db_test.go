package pg_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
)

func TestDB_InTx_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := pg.NewDB(pool)
	ran := false

	// When
	actual := target.InTx(t.Context(), func(context.Context) error {
		ran = true

		return nil
	})

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
	assert.False(t, ran)
}

func TestDB_InReadTx_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := pg.NewDB(pool)
	ran := false

	// When
	actual := target.InReadTx(t.Context(), func(context.Context) error {
		ran = true

		return nil
	})

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
	assert.False(t, ran)
}
