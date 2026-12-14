//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg/pgtest"
)

const (
	jobPostingRepoMigrationsDir = "../../../../migrations"

	jobPostingRepoFirstID        = "0190a000-0000-7000-8000-000000000001"
	jobPostingRepoFirstPublicID  = "aaaaaaaaaa"
	jobPostingRepoSecondPublicID = "bbbbbbbbbb"
)

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, jobPostingRepoMigrationsDir))
}

type jobPostingRepoTest struct {
	pool *pgxpool.Pool

	target *postgres.JobPostingRepo
}

func newJobPostingRepoTestSetup(t *testing.T) jobPostingRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return jobPostingRepoTest{
		pool: pool,

		target: postgres.NewJobPostingRepo(pool),
	}
}

func jobPostingRepoPosting(id, publicID string) *domain.JobPosting {
	return &domain.JobPosting{
		ID:       domain.JobPostingID(id),
		PublicID: domain.JobPostingPublicID(publicID),
		Title:    "Go developer",
		Status:   domain.StatusDraft,
	}
}

func jobPostingRepoCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_postings").Scan(&count))

	return count
}

func TestJobPostingRepo_Create_StoresPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NoError(t, actual)
	var id, publicID, title, status string
	var createdAt time.Time
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT id::text, public_id, title, status, created_at FROM jobs.job_postings").
		Scan(&id, &publicID, &title, &status, &createdAt))
	assert.Equal(t, "0190a000-0000-7000-8000-000000000001", id)
	assert.Equal(t, "aaaaaaaaaa", publicID)
	assert.Equal(t, "Go developer", title)
	assert.Equal(t, "draft", status)
	assert.WithinDuration(t, time.Now(), createdAt, time.Minute)
}

func TestJobPostingRepo_Create_StoresTitleUnchanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		title string
	}{
		{name: "polish letter", title: "ł"},
		{name: "four byte character", title: "😀"},
		{name: "200 characters", title: strings.Repeat("ł", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingRepoTestSetup(t)

			// Given
			posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
			posting.Title = tt.title

			// When
			err := ts.target.Create(t.Context(), posting)

			// Then
			require.NoError(t, err)
			var actual string
			require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT title FROM jobs.job_postings").Scan(&actual))
			assert.Equal(t, tt.title, actual)
		})
	}
}

func TestJobPostingRepo_Create_ReturnsPublicIDTakenWhenPublicIDExists(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)))
	duplicate := jobPostingRepoPosting("0190a000-0000-7000-8000-000000000002", jobPostingRepoFirstPublicID)

	// When
	actual := ts.target.Create(t.Context(), duplicate)

	// Then
	require.ErrorIs(t, actual, out.ErrPublicIDTaken)
	assert.Equal(t, 1, jobPostingRepoCount(t, ts.pool))
}

func TestJobPostingRepo_Create_ReturnsPlainErrorWhenIDExists(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)))
	duplicate := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoSecondPublicID)

	// When
	actual := ts.target.Create(t.Context(), duplicate)

	// Then
	require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "job_postings_pkey", pgErr.ConstraintName)
	assert.Equal(t, 1, jobPostingRepoCount(t, ts.pool))
}

func TestJobPostingRepo_Create_AllowsOnlyOneOfConcurrentPostingsWithTheSamePublicID(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	const attempts = 20
	start := make(chan struct{})
	results := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			<-start
			id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", i)
			results[i] = ts.target.Create(t.Context(), jobPostingRepoPosting(id, jobPostingRepoFirstPublicID))
		})
	}

	// When
	close(start)
	wg.Wait()

	// Then
	var stored, taken int
	for _, err := range results {
		switch {
		case err == nil:
			stored++
		case errors.Is(err, out.ErrPublicIDTaken):
			taken++
		}
	}
	assert.Equal(t, 1, stored)
	assert.Equal(t, attempts-1, taken)
	assert.Equal(t, 1, jobPostingRepoCount(t, ts.pool))
}

func TestJobPostingRepo_Create_RejectsStatusOutsideDraft(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
	posting.Status = "published"

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23514", pgErr.Code)
	assert.Zero(t, jobPostingRepoCount(t, ts.pool))
}

func TestJobPostingRepo_Create_RejectsTitleWithNUL(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
	posting.Title = "Go\x00developer"

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "22021", pgErr.Code)
	assert.Zero(t, jobPostingRepoCount(t, ts.pool))
}

func TestJobPostingRepo_Create_StoresNothingWhenContextEnds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		newContext  func(t *testing.T) context.Context
		expectedErr error
	}{
		{
			name: "canceled",
			newContext: func(t *testing.T) context.Context {
				t.Helper()
				ctx, cancel := context.WithCancel(t.Context())
				cancel()

				return ctx
			},
			expectedErr: context.Canceled,
		},
		{
			name: "deadline exceeded",
			newContext: func(t *testing.T) context.Context {
				t.Helper()
				ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
				t.Cleanup(cancel)

				return ctx
			},
			expectedErr: context.DeadlineExceeded,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingRepoTestSetup(t)

			// Given
			ctx := tt.newContext(t)
			posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)

			// When
			actual := ts.target.Create(ctx, posting)

			// Then
			require.ErrorIs(t, actual, tt.expectedErr)
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			assert.Zero(t, jobPostingRepoCount(t, ts.pool))
		})
	}
}
