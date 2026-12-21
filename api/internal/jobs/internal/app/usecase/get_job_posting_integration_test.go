//go:build integration

package usecase_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/service"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

type getJobPostingIntegrationTest struct {
	pool               *pgxpool.Pool
	db                 *pg.DB
	employerClientMock *portoutMocks.EmployerClient
	jobPostingReader   service.JobPostingReader
	jobPostingLogRepo  out.JobPostingLogRepo

	createTarget *usecase.CreateJobPosting
	submitTarget *usecase.SubmitJobPosting
	rejectTarget *usecase.RejectJobPosting
	target       *usecase.GetJobPosting

	command in.CreateJobPostingCommand
}

func newGetJobPostingIntegrationSetup(t *testing.T) getJobPostingIntegrationTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO jobs.locations (code, type) VALUES ('gn-1', 'city'), ('PL', 'country');
		INSERT INTO jobs.skills (code) VALUES ('go'), ('java');
		INSERT INTO jobs.categories (code, parent_code) VALUES ('it', NULL), ('backend', 'it')`)
	require.NoError(t, err)

	employerClientMock := portoutMocks.NewEmployerClient(t)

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

	return getJobPostingIntegrationTest{
		pool:               pool,
		db:                 db,
		employerClientMock: employerClientMock,
		jobPostingReader:   jobPostingReader,
		jobPostingLogRepo:  jobPostingLogRepo,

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
		submitTarget: usecase.NewSubmitJobPosting(db, jobPostingReader, jobPostingRepo, jobPostingLogRepo),
		rejectTarget: usecase.NewRejectJobPosting(db, jobPostingRepo, jobPostingLogRepo),
		target:       usecase.NewGetJobPosting(db, jobPostingReader, jobPostingLogRepo, employerClientMock),

		command: in.CreateJobPostingCommand{
			Title:            "Go developer",
			EmployerPublicID: "cccccccccc",
			Description:      new("First line\nł"),
			Apply:            &domain.ApplyInput{Type: "email", Value: "jobs@example.com"},
			WorkTime:         new("full_time"),
			Seniority:        new("lead"),
			Locations: []location.Input{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("ł Street 1")},
				{
					Code:             "gn-1",
					WorkModel:        "hybrid",
					HybridAttendance: &location.HybridAttendanceInput{MinDays: new(1), MaxDays: new(2), Period: "week"},
				},
				{Code: "PL", WorkModel: "remote"},
			},
			ContractOptions: []domain.ContractOptionInput{
				{
					Type: "employment",
					Pay:  &pay.Input{Min: "20000.50", Max: "25000.00", Currency: "PLN", Period: "month", Basis: "gross"},
				},
				{Type: "b2b"},
			},
			Skills:     []string{"java", "go"},
			Categories: []string{"backend"},
		},
	}
}

func TestGetJobPosting_Integration_ReturnsWhatCreateStored(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingIntegrationSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("cccccccccc")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Once()
	created, err := ts.createTarget.Create(t.Context(), ts.command)
	require.NoError(t, err)
	ts.employerClientMock.EXPECT().GetByID(mock.Anything, domain.EmployerID("0190a000-0000-7000-8000-00000000e001")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Once()
	expected := &domain.JobPostingView{
		Posting: &domain.JobPosting{
			ID:          created.ID,
			PublicID:    created.PublicID,
			Title:       "Go developer",
			Status:      "draft",
			Rev:         1,
			EmployerID:  "0190a000-0000-7000-8000-00000000e001",
			Description: "First line\nł",
			Apply:       domain.Apply{Kind: "email", Value: "jobs@example.com"},
			WorkTime:    "full_time",
			Seniority:   "lead",
			Locations: []location.PostingLocation{
				{Code: "gn-1", WorkModel: "office", StreetAddress: "ł Street 1"},
				{
					Code:             "gn-1",
					WorkModel:        "hybrid",
					HybridAttendance: location.HybridAttendance{MinDays: 1, MaxDays: 2, Period: "week"},
				},
				{Code: "PL", WorkModel: "remote"},
			},
			ContractOptions: []domain.ContractOption{
				{
					Type: "employment",
					Pay: &pay.Pay{
						Min:      2000050,
						Max:      2500000,
						Currency: pay.Currency{Code: "PLN", Decimals: 2},
						Period:   "month",
						Basis:    "gross",
					},
				},
				{Type: "b2b"},
			},
			Skills:     []skill.Code{"java", "go"},
			Categories: []category.Code{"backend"},
		},
		Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"},
	}

	// When
	actual, err := ts.target.Get(t.Context(), created.PublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestGetJobPosting_Integration_ReadsOneSnapshot(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingIntegrationSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("cccccccccc")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Once()
	draft, err := ts.createTarget.Create(t.Context(), ts.command)
	require.NoError(t, err)
	_, err = ts.submitTarget.Submit(t.Context(), draft.PublicID)
	require.NoError(t, err)
	ts.employerClientMock.EXPECT().GetByID(mock.Anything, domain.EmployerID("0190a000-0000-7000-8000-00000000e001")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Once()
	jobPostingLogRepoMock := portoutMocks.NewJobPostingLogRepo(t)
	jobPostingLogRepoMock.EXPECT().GetLatest(mock.Anything, draft.ID).
		RunAndReturn(func(ctx context.Context, id domain.JobPostingID) (*domain.JobPostingLogRecord, error) {
			// Another connection commits a rejection after the posting was read.
			_, rejectErr := ts.rejectTarget.Reject(t.Context(), draft.PublicID, 1, "Pay is missing.")
			if rejectErr != nil {
				return nil, rejectErr
			}

			return ts.jobPostingLogRepo.GetLatest(ctx, id)
		}).Once()
	target := usecase.NewGetJobPosting(ts.db, ts.jobPostingReader, jobPostingLogRepoMock, ts.employerClientMock)

	// When
	actual, err := target.Get(t.Context(), draft.PublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("pending_review"), actual.Posting.Status)
	assert.Equal(t, 1, actual.Posting.Rev)
	assert.Nil(t, actual.Rejection)
	var status string
	var rejections int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_log WHERE kind = 'rejected'").Scan(&rejections))
	assert.Equal(t, "draft", status)
	assert.Equal(t, 1, rejections)
}

func TestGetJobPosting_Integration_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingIntegrationSetup(t)

	// When
	actual, err := ts.target.Get(t.Context(), "zzzzzzzzzz")

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Nil(t, actual)
}
