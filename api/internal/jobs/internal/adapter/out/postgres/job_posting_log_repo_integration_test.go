//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const (
	jobPostingLogRepoPostingID  = "0190a000-0000-7000-8000-000000000001"
	jobPostingLogRepoPublicID   = "aaaaaaaaaa"
	jobPostingLogRepoEmployerID = "0190a000-0000-7000-8000-00000000e001"
)

type jobPostingLogRepoTest struct {
	pool *pgxpool.Pool
	db   *pg.DB

	target *postgres.JobPostingLogRepo
}

func newJobPostingLogRepoTestSetup(t *testing.T) jobPostingLogRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	db := pg.NewDB(pool)

	return jobPostingLogRepoTest{
		pool: pool,
		db:   db,

		target: postgres.NewJobPostingLogRepo(db),
	}
}

func jobPostingLogRepoStorePosting(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(t.Context(),
		"INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) VALUES ($1, $2, $3, $4, $5)",
		jobPostingLogRepoPostingID, jobPostingLogRepoPublicID, "Go developer", "draft", jobPostingLogRepoEmployerID)
	require.NoError(t, err)
}

type jobPostingLogRepoRow struct {
	kind       string
	fromStatus string
	toStatus   string
	rev        int
	createdAt  time.Time
}

func jobPostingLogRepoRows(t *testing.T, pool *pgxpool.Pool) []jobPostingLogRepoRow {
	t.Helper()

	rows, err := pool.Query(t.Context(), `
		SELECT kind, from_status, to_status, rev, created_at
		FROM jobs.job_posting_log
		ORDER BY id`)
	require.NoError(t, err)
	defer rows.Close()

	var result []jobPostingLogRepoRow
	for rows.Next() {
		var row jobPostingLogRepoRow
		require.NoError(t, rows.Scan(
			&row.kind, &row.fromStatus, &row.toStatus, &row.rev, &row.createdAt,
		))
		result = append(result, row)
	}
	require.NoError(t, rows.Err())

	return result
}

func jobPostingLogRepoEntry(from, to domain.Status) domain.JobPostingLogEntry {
	return domain.JobPostingLogEntry{
		JobPostingID: jobPostingLogRepoPostingID,
		Kind:         domain.LogKindSubmitted,
		FromStatus:   from,
		ToStatus:     to,
	}
}

func TestJobPostingLogRepo_Create_StoresRow(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLogRepoTestSetup(t)

	// Given
	jobPostingLogRepoStorePosting(t, ts.pool)
	entry := jobPostingLogRepoEntry(domain.StatusDraft, domain.StatusPendingReview)

	// When
	actual := ts.target.Create(t.Context(), entry)

	// Then
	require.NoError(t, actual)
	rows := jobPostingLogRepoRows(t, ts.pool)
	require.Len(t, rows, 1)
	assert.Equal(t, "submitted", rows[0].kind)
	assert.Equal(t, "draft", rows[0].fromStatus)
	assert.Equal(t, "pending_review", rows[0].toStatus)
	assert.Equal(t, 1, rows[0].rev)
	assert.WithinDuration(t, time.Now(), rows[0].createdAt, time.Minute)
}

func TestJobPostingLogRepo_Create_CopiesRevOfThePosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLogRepoTestSetup(t)

	// Given
	jobPostingLogRepoStorePosting(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET rev = 3")
	require.NoError(t, err)
	entry := jobPostingLogRepoEntry(domain.StatusDraft, domain.StatusPendingReview)

	// When
	actual := ts.target.Create(t.Context(), entry)

	// Then
	require.NoError(t, actual)
	rows := jobPostingLogRepoRows(t, ts.pool)
	require.Len(t, rows, 1)
	assert.Equal(t, 3, rows[0].rev)
}

func TestJobPostingLogRepo_Create_KeepsRowsInOrderOfAdding(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLogRepoTestSetup(t)

	// Given
	jobPostingLogRepoStorePosting(t, ts.pool)

	// When
	first := ts.target.Create(t.Context(), jobPostingLogRepoEntry(domain.StatusDraft, domain.StatusPendingReview))
	second := ts.target.Create(t.Context(), jobPostingLogRepoEntry(domain.StatusPendingReview, "approved"))

	// Then
	require.NoError(t, first)
	require.NoError(t, second)
	rows := jobPostingLogRepoRows(t, ts.pool)
	require.Len(t, rows, 2)
	assert.Equal(t, "pending_review", rows[0].toStatus)
	assert.Equal(t, "approved", rows[1].toStatus)
}

func TestJobPostingLogRepo_Create_ReturnsNotFoundForUnknownPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLogRepoTestSetup(t)

	// Given
	entry := jobPostingLogRepoEntry(domain.StatusDraft, domain.StatusPendingReview)

	// When
	actual := ts.target.Create(t.Context(), entry)

	// Then
	require.ErrorIs(t, actual, domain.ErrJobPostingNotFound)
	assert.Empty(t, jobPostingLogRepoRows(t, ts.pool))
}

func TestJobPostingLogRepo_Create_JoinsTransaction(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLogRepoTestSetup(t)

	// Given
	jobPostingLogRepoStorePosting(t, ts.pool)
	entry := jobPostingLogRepoEntry(domain.StatusDraft, domain.StatusPendingReview)
	boom := errors.New("boom")

	// When
	actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
		if err := ts.target.Create(ctx, entry); err != nil {
			return err
		}

		return boom
	})

	// Then
	require.ErrorIs(t, actual, boom)
	assert.Empty(t, jobPostingLogRepoRows(t, ts.pool))
}

func TestJobPostingLogRepo_Create_RejectsUnknownKind(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLogRepoTestSetup(t)

	// Given
	jobPostingLogRepoStorePosting(t, ts.pool)
	entry := jobPostingLogRepoEntry(domain.StatusDraft, domain.StatusPendingReview)
	entry.Kind = "teleported"

	// When
	actual := ts.target.Create(t.Context(), entry)

	// Then
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23514", pgErr.Code)
	assert.Empty(t, jobPostingLogRepoRows(t, ts.pool))
}
