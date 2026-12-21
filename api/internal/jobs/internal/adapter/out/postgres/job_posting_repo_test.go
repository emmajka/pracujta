package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
)

func TestJobPostingRepo_Create_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingRepo(pg.NewDB(pool))
	posting := &domain.JobPosting{
		ID:       "0190a000-0000-7000-8000-000000000001",
		PublicID: "aaaaaaaaaa",
		Title:    "Go developer",
		Status:   domain.StatusDraft,
	}

	// When
	actual := target.Create(t.Context(), posting)

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
	require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
}

func TestJobPostingRepo_GetByPublicID_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetByPublicID(t.Context(), "aaaaaaaaaa")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}

func TestJobPostingRepo_GetByPublicIDForUpdate_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetByPublicIDForUpdate(t.Context(), "aaaaaaaaaa")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}

func TestJobPostingRepo_UpdateStatus_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingRepo(pg.NewDB(pool))

	// When
	_, actual := target.UpdateStatus(t.Context(), "0190a000-0000-7000-8000-000000000001", "draft", "pending_review")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
