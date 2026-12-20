//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const jobPostingCategoryRepoPostingID = "0190a000-0000-7000-8000-000000000001"

type jobPostingCategoryRepoTest struct {
	pool *pgxpool.Pool
	db   *pg.DB

	target *postgres.JobPostingCategoryRepo
}

// newJobPostingCategoryRepoTestSetup stores the posting and the categories
// that the category rows point to.
func newJobPostingCategoryRepoTestSetup(t *testing.T) jobPostingCategoryRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	db := pg.NewDB(pool)
	_, err := pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ($1, 'aaaaaaaaaa', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')", jobPostingCategoryRepoPostingID)
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(), "INSERT INTO jobs.categories (code) VALUES ('backend'), ('frontend')")
	require.NoError(t, err)

	return jobPostingCategoryRepoTest{
		pool: pool,
		db:   db,

		target: postgres.NewJobPostingCategoryRepo(db),
	}
}

func TestJobPostingCategoryRepo_Create_StoresRowInOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	type row struct {
		PostingID    string
		Position     int
		Code         string
		CreatedNow   bool
		NeverUpdated bool
	}
	expected := []row{{jobPostingCategoryRepoPostingID, 0, "backend", true, true}}

	// When
	err := ts.target.Create(t.Context(), jobPostingCategoryRepoPostingID, []category.Code{"backend"})

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(), `SELECT job_posting_id::text, position, category_code,
		created_at > now() - interval '1 minute', updated_at IS NULL
		FROM jobs.job_posting_categories ORDER BY position`)
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

// The limit of one is a domain rule (per 0016), so the table must accept
// more than one and a higher limit needs no migration.
func TestJobPostingCategoryRepo_Create_StoresTwoDifferentCategoriesInOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	expected := []string{"frontend", "backend"}

	// When
	err := ts.target.Create(t.Context(), jobPostingCategoryRepoPostingID, []category.Code{"frontend", "backend"})

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(), "SELECT category_code FROM jobs.job_posting_categories ORDER BY position")
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingCategoryRepo_Create_Rejects(t *testing.T) {
	t.Parallel()

	// Each bad row follows a good one, so no rows means the good one was
	// rolled back too.
	tests := []struct {
		name               string
		categories         []category.Code
		expectedCode       string
		expectedConstraint string
	}{
		{
			name:               "repeated category",
			categories:         []category.Code{"backend", "frontend", "backend"},
			expectedCode:       "23505",
			expectedConstraint: "job_posting_categories_category_key",
		},
		{
			name:               "unknown code",
			categories:         []category.Code{"backend", "nope"},
			expectedCode:       "23503",
			expectedConstraint: "job_posting_categories_category_code_fkey",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingCategoryRepoTestSetup(t)

			// When
			actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
				return ts.target.Create(ctx, jobPostingCategoryRepoPostingID, tt.categories)
			})

			// Then
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			pgErr, ok := errors.AsType[*pgconn.PgError](actual)
			require.True(t, ok)
			assert.Equal(t, tt.expectedCode, pgErr.Code)
			assert.Equal(t, tt.expectedConstraint, pgErr.ConstraintName)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_categories").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingCategoryRepo_Create_StoresNothingWhenOneRowIsRejected(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// When
	actual := ts.target.Create(t.Context(), jobPostingCategoryRepoPostingID, []category.Code{"backend", "nope"})

	// Then
	require.Error(t, actual)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_categories").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingCategoryRepo_Create_RejectsTakenPosition(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(), jobPostingCategoryRepoPostingID, []category.Code{"backend"}))

	// When
	actual := ts.target.Create(t.Context(), jobPostingCategoryRepoPostingID, []category.Code{"frontend"})

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "job_posting_categories_pkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_categories").Scan(&count))
	assert.Equal(t, 1, count)
}

func TestJobPostingCategoryRepo_Create_RejectsUnknownPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// When
	actual := ts.target.Create(t.Context(), "0190a000-0000-7000-8000-0000000000ff", []category.Code{"backend"})

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23503", pgErr.Code)
	assert.Equal(t, "job_posting_categories_job_posting_id_fkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_categories").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingCategoryRepo_Create_StoresSameCategoryForAnotherPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	categories := []category.Code{"backend"}
	require.NoError(t, ts.target.Create(t.Context(), jobPostingCategoryRepoPostingID, categories))

	// When
	actual := ts.target.Create(t.Context(), "0190a000-0000-7000-8000-000000000002", categories)

	// Then
	require.NoError(t, actual)
}

func TestJobPostingCategoryRepo_Create_StoresNothingWhenContextEnds(t *testing.T) {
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
			ts := newJobPostingCategoryRepoTestSetup(t)

			// Given
			ctx := tt.newContext(t)

			// When
			actual := ts.target.Create(ctx, jobPostingCategoryRepoPostingID, []category.Code{"backend"})

			// Then
			require.ErrorIs(t, actual, tt.expectedErr)
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_categories").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingCategoryRepo_SchemaIndexesCategoryCode(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	expected := "CREATE INDEX job_posting_categories_category_code_idx " +
		"ON jobs.job_posting_categories USING btree (category_code)"

	// When
	var actual string
	err := ts.pool.QueryRow(t.Context(), "SELECT indexdef FROM pg_indexes WHERE schemaname = 'jobs' "+
		"AND indexname = 'job_posting_categories_category_code_idx'").Scan(&actual)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingCategoryRepo_GetByJobPostingID_ReturnsCodesInPositionOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	// The rows are stored out of order, so only the query can put them right.
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_categories (
		job_posting_id, position, category_code
	) VALUES ($1, 1, 'frontend'), ($1, 0, 'backend')`, jobPostingCategoryRepoPostingID)
	require.NoError(t, err)
	expected := []category.Code{"backend", "frontend"}

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingCategoryRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingCategoryRepo_GetByJobPostingID_ReturnsNothingForPostingWithoutRows(t *testing.T) {
	t.Parallel()
	ts := newJobPostingCategoryRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Other', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_posting_categories "+
		"(job_posting_id, position, category_code) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 0, 'backend')")
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingCategoryRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Empty(t, actual)
}
