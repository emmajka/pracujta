//go:build integration

package usecase_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/service"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/port/in"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
	"pracujta/internal/shared/validation"
)

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, "../../../migrations"))
}

type submitJobPostingIntegrationTest struct {
	pool *pgxpool.Pool

	createTarget *usecase.CreateJobPosting
	target       *usecase.SubmitJobPosting

	completeCommand  in.CreateJobPostingCommand
	titleOnlyCommand in.CreateJobPostingCommand
}

func newSubmitJobPostingIntegrationSetup(t *testing.T) submitJobPostingIntegrationTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO jobs.locations (code, type) VALUES ('gn-1', 'city');
		INSERT INTO jobs.skills (code) VALUES ('go');
		INSERT INTO jobs.categories (code, parent_code) VALUES ('it', NULL), ('backend', 'it')`)
	require.NoError(t, err)

	employerClientMock := portoutMocks.NewEmployerClient(t)
	employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("cccccccccc")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Maybe()

	db := pg.NewDB(pool)
	jobPostingRepo := postgres.NewJobPostingRepo(db)
	jobPostingLocationRepo := postgres.NewJobPostingLocationRepo(db)
	jobPostingContractOptionRepo := postgres.NewJobPostingContractOptionRepo(db)
	jobPostingSkillRepo := postgres.NewJobPostingSkillRepo(db)
	jobPostingCategoryRepo := postgres.NewJobPostingCategoryRepo(db)

	return submitJobPostingIntegrationTest{
		pool: pool,

		createTarget: usecase.NewCreateJobPosting(
			db,
			jobPostingRepo,
			jobPostingLocationRepo,
			jobPostingContractOptionRepo,
			jobPostingSkillRepo,
			jobPostingCategoryRepo,
			postgres.NewLocationRepo(db),
			postgres.NewSkillRepo(db),
			postgres.NewCategoryRepo(db),
			employerClientMock,
			uuid.NewGenerator(),
			publicid.NewGenerator(),
		),
		target: usecase.NewSubmitJobPosting(
			db,
			service.NewJobPostingReader(
				jobPostingRepo,
				jobPostingLocationRepo,
				jobPostingContractOptionRepo,
				jobPostingSkillRepo,
				jobPostingCategoryRepo,
			),
			jobPostingRepo,
			postgres.NewJobPostingLogRepo(db),
		),

		completeCommand: in.CreateJobPostingCommand{
			Title:            "Go developer",
			EmployerPublicID: "cccccccccc",
			Description:      new("Build the backend."),
			Apply:            &domain.ApplyInput{Type: "link", Value: "https://example.com/jobs/1"},
			WorkTime:         new("full_time"),
			Seniority:        new("junior"),
			Locations:        []location.Input{{Code: "gn-1", WorkModel: "office"}},
			ContractOptions:  []domain.ContractOptionInput{{Type: "b2b"}},
			Skills:           []string{"go"},
			Categories:       []string{"backend"},
		},
		titleOnlyCommand: in.CreateJobPostingCommand{
			Title:            "Go developer",
			EmployerPublicID: "cccccccccc",
		},
	}
}

func TestSubmitJobPosting_Integration_StoresNothingWhenTheLogInsertFails(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.completeCommand)
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "DROP TABLE jobs.job_posting_log")
	require.NoError(t, err)

	// When
	actual, err := ts.target.Submit(t.Context(), draft.PublicID)

	// Then
	require.Error(t, err)
	assert.Empty(t, actual)
	var status string
	var updatedAtIsNull bool
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT status, updated_at IS NULL FROM jobs.job_postings").Scan(&status, &updatedAtIsNull))
	assert.Equal(t, "draft", status)
	assert.True(t, updatedAtIsNull)
}

func TestSubmitJobPosting_Integration_TwoSubmitsAtOnceBothSucceedWithOneLogRow(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.completeCommand)
	require.NoError(t, err)
	holder, err := ts.pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) })
	_, err = holder.Exec(t.Context(),
		"SELECT 1 FROM jobs.job_postings WHERE public_id = $1 FOR UPDATE", draft.PublicID)
	require.NoError(t, err)
	const attempts = 2
	statuses := make([]domain.Status, attempts)
	errs := make([]error, attempts)
	done := make(chan struct{}, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			statuses[i], errs[i] = ts.target.Submit(t.Context(), draft.PublicID)
			done <- struct{}{}
		})
	}

	// When
	select {
	case <-done:
		require.FailNow(t, "a submit ended while another transaction held the row lock")
	case <-time.After(200 * time.Millisecond):
	}
	require.NoError(t, holder.Rollback(t.Context()))
	wg.Wait()

	// Then
	for i := range attempts {
		require.NoError(t, errs[i])
		assert.Equal(t, domain.Status("pending_review"), statuses[i])
	}
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "pending_review", status)
	assert.Equal(t, 1, logRows)
}

func TestSubmitJobPosting_Integration_SubmitsADraftCreatedWithEveryField(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.completeCommand)
	require.NoError(t, err)

	// When
	actual, err := ts.target.Submit(t.Context(), draft.PublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("pending_review"), actual)
	var status string
	var kind, fromStatus, toStatus string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT kind, from_status, to_status FROM jobs.job_posting_log").Scan(&kind, &fromStatus, &toStatus))
	assert.Equal(t, "pending_review", status)
	assert.Equal(t, "submitted", kind)
	assert.Equal(t, "draft", fromStatus)
	assert.Equal(t, "pending_review", toStatus)
}

func TestSubmitJobPosting_Integration_RejectsADraftWithOnlyATitleAndAnEmployer(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.titleOnlyCommand)
	require.NoError(t, err)
	expected := []validation.FieldError{
		{Field: "description", Code: "required"},
		{Field: "apply", Code: "required"},
		{Field: "workTime", Code: "required"},
		{Field: "seniority", Code: "required"},
		{Field: "locations", Code: "required"},
		{Field: "contractOptions", Code: "required"},
		{Field: "skills", Code: "required"},
		{Field: "categories", Code: "required"},
	}

	// When
	actual, err := ts.target.Submit(t.Context(), draft.PublicID)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.ElementsMatch(t, expected, invalid.Fields)
	assert.Empty(t, actual)
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "draft", status)
	assert.Zero(t, logRows)
}

func TestSubmitJobPosting_Integration_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// When
	actual, err := ts.target.Submit(t.Context(), "zzzzzzzzzz")

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestSubmitJobPosting_Integration_SubmitsAgainWithoutANewLogRow(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.completeCommand)
	require.NoError(t, err)
	_, err = ts.target.Submit(t.Context(), draft.PublicID)
	require.NoError(t, err)

	// When
	actual, err := ts.target.Submit(t.Context(), draft.PublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("pending_review"), actual)
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, 1, logRows)
}

func TestSubmitJobPosting_Integration_LeavesAnotherDraftAlone(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingIntegrationSetup(t)

	// Given
	submitted, err := ts.createTarget.Create(t.Context(), ts.completeCommand)
	require.NoError(t, err)
	other, err := ts.createTarget.Create(t.Context(), ts.completeCommand)
	require.NoError(t, err)

	// When
	_, err = ts.target.Submit(t.Context(), submitted.PublicID)

	// Then
	require.NoError(t, err)
	var status string
	var updatedAtIsNull bool
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT status, updated_at IS NULL FROM jobs.job_postings WHERE public_id = $1",
		other.PublicID).Scan(&status, &updatedAtIsNull))
	assert.Equal(t, "draft", status)
	assert.True(t, updatedAtIsNull)
}
