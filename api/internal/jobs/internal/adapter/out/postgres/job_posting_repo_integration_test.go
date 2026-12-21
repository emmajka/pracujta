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
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const (
	jobPostingRepoMigrationsDir = "../../../../migrations"

	jobPostingRepoFirstID        = "0190a000-0000-7000-8000-000000000001"
	jobPostingRepoFirstPublicID  = "aaaaaaaaaa"
	jobPostingRepoSecondPublicID = "bbbbbbbbbb"
	jobPostingRepoEmployerID     = "0190a000-0000-7000-8000-00000000e001"
)

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, jobPostingRepoMigrationsDir))
}

type jobPostingRepoTest struct {
	pool *pgxpool.Pool
	db   *pg.DB

	target *postgres.JobPostingRepo
}

func newJobPostingRepoTestSetup(t *testing.T) jobPostingRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	db := pg.NewDB(pool)

	return jobPostingRepoTest{
		pool: pool,
		db:   db,

		target: postgres.NewJobPostingRepo(db),
	}
}

func jobPostingRepoPosting(id, publicID string) *domain.JobPosting {
	return &domain.JobPosting{
		ID:         domain.JobPostingID(id),
		PublicID:   domain.JobPostingPublicID(publicID),
		Title:      "Go developer",
		Status:     domain.StatusDraft,
		EmployerID: jobPostingRepoEmployerID,
	}
}

func jobPostingRepoCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_postings").Scan(&count))

	return count
}

func jobPostingRepoStore(t *testing.T, pool *pgxpool.Pool, status string) {
	t.Helper()

	_, err := pool.Exec(t.Context(),
		"INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) VALUES ($1, $2, $3, $4, $5)",
		jobPostingRepoFirstID, jobPostingRepoFirstPublicID, "Go developer", status, jobPostingRepoEmployerID)
	require.NoError(t, err)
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

func TestJobPostingRepo_Create_StoresScalarFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		apply              domain.Apply
		workTime           domain.WorkTime
		seniority          domain.Seniority
		expectedApplyType  string
		expectedApplyValue string
		expectedWorkTime   string
		expectedSeniority  string
	}{
		{
			name:               "email and part time",
			apply:              domain.Apply{Kind: domain.ApplyKindEmail, Value: "jobs@example.com"},
			workTime:           domain.WorkTimePart,
			seniority:          domain.SeniorityJunior,
			expectedApplyType:  "email",
			expectedApplyValue: "jobs@example.com",
			expectedWorkTime:   "part_time",
			expectedSeniority:  "junior",
		},
		{
			name:               "link and full time",
			apply:              domain.Apply{Kind: domain.ApplyKindLink, Value: "https://example.com/jobs/1"},
			workTime:           domain.WorkTimeFull,
			seniority:          domain.SenioritySenior,
			expectedApplyType:  "link",
			expectedApplyValue: "https://example.com/jobs/1",
			expectedWorkTime:   "full_time",
			expectedSeniority:  "senior",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingRepoTestSetup(t)

			// Given
			posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
			posting.Description = "First line\nSecond line"
			posting.Apply = tt.apply
			posting.WorkTime = tt.workTime
			posting.Seniority = tt.seniority

			// When
			actual := ts.target.Create(t.Context(), posting)

			// Then
			require.NoError(t, actual)
			var description, applyType, applyValue, workTime, seniority string
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT description, apply_type, apply_value, work_time, seniority FROM jobs.job_postings").
				Scan(&description, &applyType, &applyValue, &workTime, &seniority))
			assert.Equal(t, "First line\nSecond line", description)
			assert.Equal(t, tt.expectedApplyType, applyType)
			assert.Equal(t, tt.expectedApplyValue, applyValue)
			assert.Equal(t, tt.expectedWorkTime, workTime)
			assert.Equal(t, tt.expectedSeniority, seniority)
		})
	}
}

func TestJobPostingRepo_Create_StoresEverySeniority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		seniority string
	}{
		{name: "intern", seniority: "intern"},
		{name: "junior", seniority: "junior"},
		{name: "mid", seniority: "mid"},
		{name: "senior", seniority: "senior"},
		{name: "lead", seniority: "lead"},
		{name: "manager", seniority: "manager"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingRepoTestSetup(t)

			// Given
			posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
			posting.Seniority = domain.Seniority(tt.seniority)

			// When
			err := ts.target.Create(t.Context(), posting)

			// Then
			require.NoError(t, err)
			var actual string
			require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT seniority FROM jobs.job_postings").Scan(&actual))
			assert.Equal(t, tt.seniority, actual)
		})
	}
}

func TestJobPostingRepo_Create_StoresEmployerID(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NoError(t, actual)
	var employerID string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT employer_id::text FROM jobs.job_postings").Scan(&employerID))
	assert.Equal(t, "0190a000-0000-7000-8000-00000000e001", employerID)
	var companyNameColumns int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM information_schema.columns "+
			"WHERE table_schema = 'jobs' AND table_name = 'job_postings' AND column_name = 'company_name'").
		Scan(&companyNameColumns))
	assert.Equal(t, 0, companyNameColumns)
}

func TestJobPostingRepo_Create_StoresAbsentFieldsAsNull(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NoError(t, actual)
	var description, applyType, applyValue, workTime, seniority *string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT description, apply_type, apply_value, work_time, seniority FROM jobs.job_postings").
		Scan(&description, &applyType, &applyValue, &workTime, &seniority))
	assert.Nil(t, description)
	assert.Nil(t, applyType)
	assert.Nil(t, applyValue)
	assert.Nil(t, workTime)
	assert.Nil(t, seniority)
}

func TestJobPostingRepo_Create_JoinsTransaction(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
	boom := errors.New("boom")

	// When
	actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
		if err := ts.target.Create(ctx, posting); err != nil {
			return err
		}

		return boom
	})

	// Then
	require.ErrorIs(t, actual, boom)
	assert.Zero(t, jobPostingRepoCount(t, ts.pool))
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

func TestJobPostingRepo_Create_RejectsUnknownStatus(t *testing.T) {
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

func TestJobPostingRepo_Create_RejectsUnknownCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		workTime  domain.WorkTime
		seniority domain.Seniority
		apply     domain.Apply
	}{
		{name: "unknown work time", workTime: "night_shift"},
		{name: "unknown seniority", seniority: "principal"},
		{name: "unknown apply type", apply: domain.Apply{Kind: "fax", Value: "jobs@example.com"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingRepoTestSetup(t)

			// Given
			posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
			posting.WorkTime = tt.workTime
			posting.Seniority = tt.seniority
			posting.Apply = tt.apply

			// When
			actual := ts.target.Create(t.Context(), posting)

			// Then
			require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
			pgErr, ok := errors.AsType[*pgconn.PgError](actual)
			require.True(t, ok)
			assert.Equal(t, "23514", pgErr.Code)
			assert.Zero(t, jobPostingRepoCount(t, ts.pool))
		})
	}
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

func TestJobPostingRepo_GetByPublicID_ReturnsStoredFields(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_postings (
		id, public_id, title, status, employer_id, description,
		apply_type, apply_value, work_time, seniority
	) VALUES
		('0190a000-0000-7000-8000-000000000001', 'aaaaaaaaaa', 'Other', 'draft',
			'0190a000-0000-7000-8000-00000000e001', 'Other text', 'link', 'https://example.com/other',
			'full_time', 'junior'),
		('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'ł Go developer', 'draft',
			'0190a000-0000-7000-8000-00000000e002', 'ł line one', 'email', 'jobs@example.com',
			'part_time', 'senior')`)
	require.NoError(t, err)
	expected := &domain.JobPosting{
		ID:          "0190a000-0000-7000-8000-000000000002",
		PublicID:    "bbbbbbbbbb",
		Title:       "ł Go developer",
		Status:      "draft",
		Rev:         1,
		EmployerID:  "0190a000-0000-7000-8000-00000000e002",
		Description: "ł line one",
		Apply:       domain.Apply{Kind: "email", Value: "jobs@example.com"},
		WorkTime:    "part_time",
		Seniority:   "senior",
	}

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), "bbbbbbbbbb")

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingRepo_GetByPublicID_ReturnsZeroValuesForNulls(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000001', 'aaaaaaaaaa', 'Go developer', 'draft', "+
		"'0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	expected := &domain.JobPosting{
		ID:         "0190a000-0000-7000-8000-000000000001",
		PublicID:   "aaaaaaaaaa",
		Title:      "Go developer",
		Status:     "draft",
		Rev:        1,
		EmployerID: jobPostingRepoEmployerID,
	}

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), "aaaaaaaaaa")

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingRepo_GetByPublicID_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000001', 'aaaaaaaaaa', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), "zzzzzzzzzz")

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Nil(t, actual)
}

func TestJobPostingRepo_Create_StoresPendingReview(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)
	posting.Status = domain.StatusPendingReview

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NoError(t, actual)
	var status string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	assert.Equal(t, "pending_review", status)
}

func TestJobPostingRepo_Create_StartsRevAtOne(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	posting := jobPostingRepoPosting(jobPostingRepoFirstID, jobPostingRepoFirstPublicID)

	// When
	actual := ts.target.Create(t.Context(), posting)

	// Then
	require.NoError(t, actual)
	var rev int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT rev FROM jobs.job_postings").Scan(&rev))
	assert.Equal(t, 1, rev)
}

func TestJobPostingRepo_GetByPublicID_ReturnsPendingReview(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "pending_review")

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), jobPostingRepoFirstPublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("pending_review"), actual.Status)
}

func TestJobPostingRepo_UpdateStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		from domain.Status
		to   domain.Status
	}{
		{name: "a draft to pending review", from: "draft", to: "pending_review"},
		{name: "pending review to approved", from: "pending_review", to: "approved"},
		{name: "pending review to a draft", from: "pending_review", to: "draft"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingRepoTestSetup(t)

			// Given
			jobPostingRepoStore(t, ts.pool, string(tt.from))
			var createdBefore time.Time
			require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT created_at FROM jobs.job_postings").
				Scan(&createdBefore))

			// When
			actual, err := ts.target.UpdateStatus(t.Context(), jobPostingRepoFirstID, tt.from, tt.to)

			// Then
			require.NoError(t, err)
			assert.True(t, actual)
			var status string
			var createdAt time.Time
			var updatedAt *time.Time
			require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status, created_at, updated_at FROM jobs.job_postings").
				Scan(&status, &createdAt, &updatedAt))
			assert.Equal(t, string(tt.to), status)
			assert.Equal(t, createdBefore, createdAt)
			require.NotNil(t, updatedAt)
			assert.WithinDuration(t, time.Now(), *updatedAt, time.Minute)
		})
	}
}

func TestJobPostingRepo_UpdateStatus_LeavesRevAlone(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "pending_review")
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET rev = 3")
	require.NoError(t, err)

	// When
	_, err = ts.target.UpdateStatus(t.Context(), jobPostingRepoFirstID, "pending_review", "approved")

	// Then
	require.NoError(t, err)
	var rev int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT rev FROM jobs.job_postings").Scan(&rev))
	assert.Equal(t, 3, rev)
}

func TestJobPostingRepo_UpdateStatus_ReturnsFalseForOtherStatus(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "pending_review")

	// When
	actual, err := ts.target.UpdateStatus(t.Context(), jobPostingRepoFirstID, "draft", "pending_review")

	// Then
	require.NoError(t, err)
	assert.False(t, actual)
	var status string
	var updatedAt *time.Time
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status, updated_at FROM jobs.job_postings").
		Scan(&status, &updatedAt))
	assert.Equal(t, "pending_review", status)
	assert.Nil(t, updatedAt)
}

func TestJobPostingRepo_UpdateStatus_ReturnsFalseForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "draft")

	// When
	const unknownID = "0190a000-0000-7000-8000-00000000ffff"
	actual, err := ts.target.UpdateStatus(t.Context(), unknownID, "draft", "pending_review")

	// Then
	require.NoError(t, err)
	assert.False(t, actual)
	var status string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	assert.Equal(t, "draft", status)
}

func TestJobPostingRepo_UpdateStatus_RejectsUnknownStatus(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "pending_review")

	// When
	_, actual := ts.target.UpdateStatus(t.Context(), jobPostingRepoFirstID, "pending_review", "published")

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23514", pgErr.Code)
	var status string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	assert.Equal(t, "pending_review", status)
}

func TestJobPostingRepo_UpdateStatus_JoinsTransaction(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "draft")
	boom := errors.New("boom")

	// When
	actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
		if _, err := ts.target.UpdateStatus(ctx, jobPostingRepoFirstID, "draft", "pending_review"); err != nil {
			return err
		}

		return boom
	})

	// Then
	require.ErrorIs(t, actual, boom)
	var status string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	assert.Equal(t, "draft", status)
}

func TestJobPostingRepo_GetByPublicID_ReturnsRev(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "pending_review")
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET rev = 3")
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), jobPostingRepoFirstPublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, 3, actual.Rev)
}

func TestJobPostingRepo_GetByPublicIDForUpdate_ReturnsWhatGetByPublicIDReturns(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_postings (
		id, public_id, title, status, employer_id, description,
		apply_type, apply_value, work_time, seniority
	) VALUES ($1, $2, 'ł Go developer', 'draft', $3, 'ł line one', 'email', 'jobs@example.com',
		'part_time', 'senior')`,
		jobPostingRepoFirstID, jobPostingRepoFirstPublicID, jobPostingRepoEmployerID)
	require.NoError(t, err)
	expected, err := ts.target.GetByPublicID(t.Context(), jobPostingRepoFirstPublicID)
	require.NoError(t, err)

	// When
	var actual *domain.JobPosting
	err = ts.db.InTx(t.Context(), func(ctx context.Context) error {
		var getErr error
		actual, getErr = ts.target.GetByPublicIDForUpdate(ctx, jobPostingRepoFirstPublicID)

		return getErr
	})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingRepo_GetByPublicIDForUpdate_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "draft")

	// When
	var actual *domain.JobPosting
	err := ts.db.InTx(t.Context(), func(ctx context.Context) error {
		var getErr error
		actual, getErr = ts.target.GetByPublicIDForUpdate(ctx, "zzzzzzzzzz")

		return getErr
	})

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Nil(t, actual)
}

func TestJobPostingRepo_GetByPublicIDForUpdate_WaitsForTheLock(t *testing.T) {
	t.Parallel()
	ts := newJobPostingRepoTestSetup(t)

	// Given
	jobPostingRepoStore(t, ts.pool, "draft")
	locked := make(chan struct{})
	release := make(chan struct{})
	holderDone := make(chan error, 1)
	go func() {
		holderDone <- ts.db.InTx(t.Context(), func(ctx context.Context) error {
			if _, err := ts.target.GetByPublicIDForUpdate(ctx, jobPostingRepoFirstPublicID); err != nil {
				return err
			}
			close(locked)
			<-release

			return nil
		})
	}()
	select {
	case <-locked:
	case err := <-holderDone:
		require.NoError(t, err)
		require.FailNow(t, "the lock holder ended before it held the lock")
	}
	waitCtx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	t.Cleanup(cancel)

	// When
	waiting := ts.db.InTx(waitCtx, func(ctx context.Context) error {
		_, err := ts.target.GetByPublicIDForUpdate(ctx, jobPostingRepoFirstPublicID)

		return err
	})
	close(release)
	require.NoError(t, <-holderDone)
	afterCommit := ts.db.InTx(t.Context(), func(ctx context.Context) error {
		_, err := ts.target.GetByPublicIDForUpdate(ctx, jobPostingRepoFirstPublicID)

		return err
	})

	// Then
	require.ErrorIs(t, waiting, context.DeadlineExceeded)
	require.NoError(t, afterCommit)
}
