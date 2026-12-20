//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const jobPostingLocationRepoPostingID = "0190a000-0000-7000-8000-000000000001"

type jobPostingLocationRepoTest struct {
	pool *pgxpool.Pool
	db   *pg.DB

	target *postgres.JobPostingLocationRepo
}

// newJobPostingLocationRepoTestSetup stores the posting and the places that
// the location rows point to.
func newJobPostingLocationRepoTestSetup(t *testing.T) jobPostingLocationRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	db := pg.NewDB(pool)
	_, err := pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ($1, 'aaaaaaaaaa', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')", jobPostingLocationRepoPostingID)
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(), `INSERT INTO jobs.locations (code, type)
		VALUES ('gn-9002', 'city'), ('gn-9004', 'city'), ('PL', 'country')`)
	require.NoError(t, err)

	return jobPostingLocationRepoTest{
		pool: pool,
		db:   db,

		target: postgres.NewJobPostingLocationRepo(db),
	}
}

func TestJobPostingLocationRepo_Create_StoresRows(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	locations := []location.PostingLocation{
		{Code: "gn-9002", WorkModel: "office", StreetAddress: "ł Street 1"},
		{Code: "gn-9002", WorkModel: "office", StreetAddress: "B Street 2"},
		{
			Code:             "gn-9002",
			WorkModel:        "hybrid",
			StreetAddress:    "B Street 2",
			HybridAttendance: location.HybridAttendance{MinDays: 1, MaxDays: 2, Period: "week"},
		},
		{Code: "gn-9004", WorkModel: "hybrid"},
		{
			Code:             "gn-9004",
			WorkModel:        "hybrid",
			StreetAddress:    "C Street 3",
			HybridAttendance: location.HybridAttendance{MinDays: 8, Period: "month"},
		},
		{Code: "gn-9004", WorkModel: "office_access"},
		{Code: "PL", WorkModel: "remote"},
	}
	type row struct {
		PostingID     string
		Position      int
		Code          string
		WorkModel     string
		StreetAddress *string
		MinDays       *int
		MaxDays       *int
		Period        *string
		CreatedNow    bool
		NeverUpdated  bool
	}
	id := "0190a000-0000-7000-8000-000000000001"
	expected := []row{
		{id, 0, "gn-9002", "office", new("ł Street 1"), nil, nil, nil, true, true},
		{id, 1, "gn-9002", "office", new("B Street 2"), nil, nil, nil, true, true},
		{id, 2, "gn-9002", "hybrid", new("B Street 2"), new(1), new(2), new("week"), true, true},
		{id, 3, "gn-9004", "hybrid", nil, nil, nil, nil, true, true},
		{id, 4, "gn-9004", "hybrid", new("C Street 3"), new(8), nil, new("month"), true, true},
		{id, 5, "gn-9004", "office_access", nil, nil, nil, nil, true, true},
		{id, 6, "PL", "remote", nil, nil, nil, nil, true, true},
	}

	// When
	err := ts.target.Create(t.Context(), jobPostingLocationRepoPostingID, locations)

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(), `SELECT job_posting_id::text, position, location_code, work_model,
		street_address, hybrid_min_days, hybrid_max_days, hybrid_period,
		created_at > now() - interval '1 minute', updated_at IS NULL
		FROM jobs.job_posting_locations ORDER BY position`)
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingLocationRepo_Create_Rejects(t *testing.T) {
	t.Parallel()

	// Each bad row follows a good one, so no rows means the good one was
	// rolled back too.
	tests := []struct {
		name               string
		locations          []location.PostingLocation
		expectedCode       string
		expectedConstraint string
	}{
		{
			name: "repeated option with no street",
			locations: []location.PostingLocation{
				{Code: "gn-9002", WorkModel: "office"},
				{Code: "gn-9002", WorkModel: "office"},
			},
			expectedCode:       "23505",
			expectedConstraint: "job_posting_locations_option_key",
		},
		{
			name: "unknown code",
			locations: []location.PostingLocation{
				{Code: "PL", WorkModel: "remote"},
				{Code: "gn-9999", WorkModel: "office"},
			},
			expectedCode:       "23503",
			expectedConstraint: "job_posting_locations_location_code_fkey",
		},
		{
			name: "unknown work model",
			locations: []location.PostingLocation{
				{Code: "PL", WorkModel: "remote"},
				{Code: "gn-9002", WorkModel: "freelance"},
			},
			expectedCode:       "23514",
			expectedConstraint: "job_posting_locations_work_model_check",
		},
		{
			name: "unknown hybrid period",
			locations: []location.PostingLocation{
				{Code: "PL", WorkModel: "remote"},
				{
					Code:             "gn-9002",
					WorkModel:        "hybrid",
					HybridAttendance: location.HybridAttendance{MinDays: 1, Period: "year"},
				},
			},
			expectedCode:       "23514",
			expectedConstraint: "job_posting_locations_hybrid_period_check",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingLocationRepoTestSetup(t)

			// When
			actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
				return ts.target.Create(ctx, jobPostingLocationRepoPostingID, tt.locations)
			})

			// Then
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			pgErr, ok := errors.AsType[*pgconn.PgError](actual)
			require.True(t, ok)
			assert.Equal(t, tt.expectedCode, pgErr.Code)
			assert.Equal(t, tt.expectedConstraint, pgErr.ConstraintName)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_locations").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingLocationRepo_Create_StoresNothingWhenOneRowIsRejected(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	locations := []location.PostingLocation{
		{Code: "PL", WorkModel: "remote"},
		{Code: "gn-9002", WorkModel: "office"},
		{Code: "gn-9999", WorkModel: "office"},
	}

	// When
	actual := ts.target.Create(t.Context(), jobPostingLocationRepoPostingID, locations)

	// Then
	require.Error(t, actual)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_locations").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingLocationRepo_Create_StoresEightyRowsInOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	locations := make([]location.PostingLocation, 80)
	expected := make([]string, 80)
	for i := range locations {
		expected[i] = fmt.Sprintf("Street %d", i)
		locations[i] = location.PostingLocation{Code: "gn-9002", WorkModel: "office", StreetAddress: expected[i]}
	}

	// When
	err := ts.target.Create(t.Context(), jobPostingLocationRepoPostingID, locations)

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(),
		"SELECT street_address FROM jobs.job_posting_locations ORDER BY position")
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingLocationRepo_Create_RejectsTakenPosition(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	stored := []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}
	require.NoError(t, ts.target.Create(t.Context(), jobPostingLocationRepoPostingID, stored))
	other := []location.PostingLocation{{Code: "gn-9002", WorkModel: "office"}}

	// When
	actual := ts.target.Create(t.Context(), jobPostingLocationRepoPostingID, other)

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "job_posting_locations_pkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_locations").Scan(&count))
	assert.Equal(t, 1, count)
}

func TestJobPostingLocationRepo_Create_RejectsUnknownPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	locations := []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}

	// When
	actual := ts.target.Create(t.Context(), "0190a000-0000-7000-8000-0000000000ff", locations)

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23503", pgErr.Code)
	assert.Equal(t, "job_posting_locations_job_posting_id_fkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_locations").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingLocationRepo_Create_StoresSameOptionForAnotherPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	locations := []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}
	require.NoError(t, ts.target.Create(t.Context(), jobPostingLocationRepoPostingID, locations))

	// When
	actual := ts.target.Create(t.Context(), "0190a000-0000-7000-8000-000000000002", locations)

	// Then
	require.NoError(t, actual)
}

func TestJobPostingLocationRepo_Create_StoresNothingWhenContextEnds(t *testing.T) {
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
			ts := newJobPostingLocationRepoTestSetup(t)

			// Given
			ctx := tt.newContext(t)
			locations := []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}

			// When
			actual := ts.target.Create(ctx, jobPostingLocationRepoPostingID, locations)

			// Then
			require.ErrorIs(t, actual, tt.expectedErr)
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_locations").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingLocationRepo_GetByJobPostingID_ReturnsRowsInPositionOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	// The rows are stored out of order, so only the query can put them right.
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_locations (
		job_posting_id, position, location_code, work_model, street_address,
		hybrid_min_days, hybrid_max_days, hybrid_period
	) VALUES
		($1, 3, 'PL', 'remote', NULL, NULL, NULL, NULL),
		($1, 1, 'gn-9002', 'hybrid', 'B Street 2', 1, 2, 'week'),
		($1, 4, 'gn-9004', 'hybrid', NULL, NULL, NULL, NULL),
		($1, 0, 'gn-9002', 'office', 'ł Street 1', NULL, NULL, NULL),
		($1, 2, 'gn-9004', 'hybrid', 'C Street 3', 8, NULL, 'month')`, jobPostingLocationRepoPostingID)
	require.NoError(t, err)
	expected := []location.PostingLocation{
		{Code: "gn-9002", WorkModel: "office", StreetAddress: "ł Street 1"},
		{
			Code:             "gn-9002",
			WorkModel:        "hybrid",
			StreetAddress:    "B Street 2",
			HybridAttendance: location.HybridAttendance{MinDays: 1, MaxDays: 2, Period: "week"},
		},
		{
			Code:             "gn-9004",
			WorkModel:        "hybrid",
			StreetAddress:    "C Street 3",
			HybridAttendance: location.HybridAttendance{MinDays: 8, Period: "month"},
		},
		{Code: "PL", WorkModel: "remote"},
		{Code: "gn-9004", WorkModel: "hybrid"},
	}

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingLocationRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingLocationRepo_GetByJobPostingID_ReturnsNothingForPostingWithoutRows(t *testing.T) {
	t.Parallel()
	ts := newJobPostingLocationRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Other', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_posting_locations "+
		"(job_posting_id, position, location_code, work_model) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 0, 'PL', 'remote')")
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingLocationRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Empty(t, actual)
}
