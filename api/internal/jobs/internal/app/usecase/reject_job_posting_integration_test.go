//go:build integration

package usecase_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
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
)

type rejectJobPostingIntegrationTest struct {
	pool *pgxpool.Pool

	createTarget  *usecase.CreateJobPosting
	submitTarget  *usecase.SubmitJobPosting
	target        *usecase.RejectJobPosting
	approveTarget *usecase.ApproveJobPosting
	getTarget     *usecase.GetJobPosting

	command in.CreateJobPostingCommand
}

func newRejectJobPostingIntegrationSetup(t *testing.T) rejectJobPostingIntegrationTest {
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
	employerClientMock.EXPECT().GetByID(mock.Anything, domain.EmployerID("0190a000-0000-7000-8000-00000000e001")).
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
	jobPostingLogRepo := postgres.NewJobPostingLogRepo(db)
	jobPostingReader := service.NewJobPostingReader(
		jobPostingRepo,
		jobPostingLocationRepo,
		jobPostingContractOptionRepo,
		jobPostingSkillRepo,
		jobPostingCategoryRepo,
	)

	return rejectJobPostingIntegrationTest{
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
		submitTarget:  usecase.NewSubmitJobPosting(db, jobPostingReader, jobPostingRepo, jobPostingLogRepo),
		target:        usecase.NewRejectJobPosting(db, jobPostingRepo, jobPostingLogRepo),
		approveTarget: usecase.NewApproveJobPosting(db, jobPostingRepo, jobPostingLogRepo),
		getTarget:     usecase.NewGetJobPosting(db, jobPostingReader, jobPostingLogRepo, employerClientMock),

		command: in.CreateJobPostingCommand{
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
	}
}

func TestRejectJobPosting_Integration_StoresDraftAndReason(t *testing.T) {
	t.Parallel()
	ts := newRejectJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.command)
	require.NoError(t, err)
	_, err = ts.submitTarget.Submit(t.Context(), draft.PublicID)
	require.NoError(t, err)

	// When
	actual, err := ts.target.Reject(t.Context(), draft.PublicID, 1, "Pay is missing.")

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.StatusDraft, actual)
	var status, reason string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT reason FROM jobs.job_posting_log WHERE kind = 'rejected'").Scan(&reason))
	assert.Equal(t, "draft", status)
	assert.Equal(t, "Pay is missing.", reason)
	view, err := ts.getTarget.Get(t.Context(), draft.PublicID)
	require.NoError(t, err)
	require.NotNil(t, view.Rejection)
	assert.Equal(t, "Pay is missing.", view.Rejection.Reason)
}

func TestRejectJobPosting_Integration_ApprovesAfterAResubmit(t *testing.T) {
	t.Parallel()
	ts := newRejectJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.command)
	require.NoError(t, err)
	_, err = ts.submitTarget.Submit(t.Context(), draft.PublicID)
	require.NoError(t, err)
	_, err = ts.target.Reject(t.Context(), draft.PublicID, 1, "Pay is missing.")
	require.NoError(t, err)

	// When
	_, err = ts.submitTarget.Submit(t.Context(), draft.PublicID)
	require.NoError(t, err)
	approved, err := ts.approveTarget.Approve(t.Context(), draft.PublicID, 1)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.StatusApproved, approved)
	view, err := ts.getTarget.Get(t.Context(), draft.PublicID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusApproved, view.Posting.Status)
	assert.Nil(t, view.Rejection)
	rows, err := ts.pool.Query(t.Context(), "SELECT kind FROM jobs.job_posting_log ORDER BY id")
	require.NoError(t, err)
	kinds, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, []string{"submitted", "rejected", "submitted", "approved"}, kinds)
}
