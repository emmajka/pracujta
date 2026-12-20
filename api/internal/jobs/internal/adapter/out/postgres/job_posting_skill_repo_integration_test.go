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
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const jobPostingSkillRepoPostingID = "0190a000-0000-7000-8000-000000000001"

type jobPostingSkillRepoTest struct {
	pool *pgxpool.Pool
	db   *pg.DB

	target *postgres.JobPostingSkillRepo
}

// newJobPostingSkillRepoTestSetup stores the posting and the skills that the
// skill rows point to.
func newJobPostingSkillRepoTestSetup(t *testing.T) jobPostingSkillRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	db := pg.NewDB(pool)
	_, err := pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ($1, 'aaaaaaaaaa', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')", jobPostingSkillRepoPostingID)
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('go'), ('java'), ('k8s')")
	require.NoError(t, err)

	return jobPostingSkillRepoTest{
		pool: pool,
		db:   db,

		target: postgres.NewJobPostingSkillRepo(db),
	}
}

func TestJobPostingSkillRepo_Create_StoresRowsInOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// Given
	skills := []skill.Code{"java", "go", "k8s"}
	type row struct {
		PostingID    string
		Position     int
		Code         string
		CreatedNow   bool
		NeverUpdated bool
	}
	id := "0190a000-0000-7000-8000-000000000001"
	expected := []row{
		{id, 0, "java", true, true},
		{id, 1, "go", true, true},
		{id, 2, "k8s", true, true},
	}

	// When
	err := ts.target.Create(t.Context(), jobPostingSkillRepoPostingID, skills)

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(), `SELECT job_posting_id::text, position, skill_code,
		created_at > now() - interval '1 minute', updated_at IS NULL
		FROM jobs.job_posting_skills ORDER BY position`)
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingSkillRepo_Create_Rejects(t *testing.T) {
	t.Parallel()

	// Each bad row follows a good one, so no rows means the good one was
	// rolled back too.
	tests := []struct {
		name               string
		skills             []skill.Code
		expectedCode       string
		expectedConstraint string
	}{
		{
			name:               "repeated skill",
			skills:             []skill.Code{"go", "java", "go"},
			expectedCode:       "23505",
			expectedConstraint: "job_posting_skills_skill_key",
		},
		{
			name:               "unknown code",
			skills:             []skill.Code{"go", "nope"},
			expectedCode:       "23503",
			expectedConstraint: "job_posting_skills_skill_code_fkey",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingSkillRepoTestSetup(t)

			// When
			actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
				return ts.target.Create(ctx, jobPostingSkillRepoPostingID, tt.skills)
			})

			// Then
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			pgErr, ok := errors.AsType[*pgconn.PgError](actual)
			require.True(t, ok)
			assert.Equal(t, tt.expectedCode, pgErr.Code)
			assert.Equal(t, tt.expectedConstraint, pgErr.ConstraintName)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_skills").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingSkillRepo_Create_StoresNothingWhenOneRowIsRejected(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// When
	actual := ts.target.Create(t.Context(), jobPostingSkillRepoPostingID, []skill.Code{"go", "java", "nope"})

	// Then
	require.Error(t, actual)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_skills").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingSkillRepo_Create_StoresTwentySkillsInOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(),
		"INSERT INTO jobs.skills (code) SELECT 'skill-' || n FROM generate_series(0, 19) AS n")
	require.NoError(t, err)
	skills := make([]skill.Code, 20)
	expected := make([]string, 20)
	for i := range skills {
		expected[i] = fmt.Sprintf("skill-%d", i)
		skills[i] = skill.Code(expected[i])
	}

	// When
	err = ts.target.Create(t.Context(), jobPostingSkillRepoPostingID, skills)

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(), "SELECT skill_code FROM jobs.job_posting_skills ORDER BY position")
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingSkillRepo_Create_RejectsTakenPosition(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(), jobPostingSkillRepoPostingID, []skill.Code{"go"}))

	// When
	actual := ts.target.Create(t.Context(), jobPostingSkillRepoPostingID, []skill.Code{"java"})

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "job_posting_skills_pkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_skills").Scan(&count))
	assert.Equal(t, 1, count)
}

func TestJobPostingSkillRepo_Create_RejectsUnknownPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// When
	actual := ts.target.Create(t.Context(), "0190a000-0000-7000-8000-0000000000ff", []skill.Code{"go"})

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23503", pgErr.Code)
	assert.Equal(t, "job_posting_skills_job_posting_id_fkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_skills").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingSkillRepo_Create_StoresSameSkillForAnotherPosting(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	skills := []skill.Code{"go"}
	require.NoError(t, ts.target.Create(t.Context(), jobPostingSkillRepoPostingID, skills))

	// When
	actual := ts.target.Create(t.Context(), "0190a000-0000-7000-8000-000000000002", skills)

	// Then
	require.NoError(t, actual)
}

func TestJobPostingSkillRepo_Create_StoresNothingWhenContextEnds(t *testing.T) {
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
			ts := newJobPostingSkillRepoTestSetup(t)

			// Given
			ctx := tt.newContext(t)

			// When
			actual := ts.target.Create(ctx, jobPostingSkillRepoPostingID, []skill.Code{"go"})

			// Then
			require.ErrorIs(t, actual, tt.expectedErr)
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_skills").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingSkillRepo_GetByJobPostingID_ReturnsCodesInPositionOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// Given
	// The rows are stored out of order, so only the query can put them right.
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_skills (
		job_posting_id, position, skill_code
	) VALUES ($1, 2, 'k8s'), ($1, 0, 'java'), ($1, 1, 'go')`, jobPostingSkillRepoPostingID)
	require.NoError(t, err)
	expected := []skill.Code{"java", "go", "k8s"}

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingSkillRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingSkillRepo_GetByJobPostingID_ReturnsNothingForPostingWithoutRows(t *testing.T) {
	t.Parallel()
	ts := newJobPostingSkillRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Other', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_posting_skills "+
		"(job_posting_id, position, skill_code) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 0, 'go')")
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingSkillRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Empty(t, actual)
}
