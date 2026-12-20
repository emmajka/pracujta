package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers/internal/adapter/out/postgres"
	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/out"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
)

func TestEmployerRepo_Create_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewEmployerRepo(pg.NewDB(pool))
	employer := &domain.Employer{
		ID:       "0190a000-0000-7000-8000-000000000001",
		PublicID: "aaaaaaaaaa",
		Name:     "Acme",
	}

	// When
	actual := target.Create(t.Context(), employer)

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
	require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
}

func TestEmployerRepo_GetByPublicID_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewEmployerRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetByPublicID(t.Context(), "aaaaaaaaaa")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}

func TestEmployerRepo_GetByID_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewEmployerRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetByID(t.Context(), "0190a000-0000-7000-8000-000000000001")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
