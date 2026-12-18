package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
)

func TestSkillRepo_GetExistingCodes_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewSkillRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetExistingCodes(t.Context(), []string{"java"})

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
