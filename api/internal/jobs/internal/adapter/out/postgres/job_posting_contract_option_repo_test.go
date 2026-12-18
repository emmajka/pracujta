package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
)

func TestJobPostingContractOptionRepo_Create_SendsNothingForAnEmptyList(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingContractOptionRepo(pg.NewDB(pool))

	// When
	actual := target.Create(t.Context(), "0190a000-0000-7000-8000-000000000001", nil)

	// Then
	require.NoError(t, actual)
}

func TestJobPostingContractOptionRepo_Create_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingContractOptionRepo(pg.NewDB(pool))
	options := []domain.ContractOption{{Type: "b2b"}}

	// When
	actual := target.Create(t.Context(), "0190a000-0000-7000-8000-000000000001", options)

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}

func TestJobPostingContractOptionRepo_GetByJobPostingID_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingContractOptionRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetByJobPostingID(t.Context(), "0190a000-0000-7000-8000-000000000001")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
