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

func TestJobPostingLogRepo_Create_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingLogRepo(pg.NewDB(pool))
	entry := domain.JobPostingLogEntry{
		JobPostingID: "0190a000-0000-7000-8000-000000000001",
		Kind:         domain.LogKindSubmitted,
		FromStatus:   domain.StatusDraft,
		ToStatus:     domain.StatusPendingReview,
	}

	// When
	actual := target.Create(t.Context(), entry)

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}

func TestJobPostingLogRepo_GetLatest_ReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := postgres.NewJobPostingLogRepo(pg.NewDB(pool))

	// When
	_, actual := target.GetLatest(t.Context(), "0190a000-0000-7000-8000-000000000001")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
