//go:build integration

package usecase_test

import (
	"context"
	"errors"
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
)

type approveJobPostingIntegrationTest struct {
	pool *pgxpool.Pool

	createTarget *usecase.CreateJobPosting
	submitTarget *usecase.SubmitJobPosting
	target       *usecase.ApproveJobPosting

	command in.CreateJobPostingCommand
}

func newApproveJobPostingIntegrationSetup(t *testing.T) approveJobPostingIntegrationTest {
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
	jobPostingLogRepo := postgres.NewJobPostingLogRepo(db)
	jobPostingReader := service.NewJobPostingReader(
		jobPostingRepo,
		jobPostingLocationRepo,
		jobPostingContractOptionRepo,
		jobPostingSkillRepo,
		jobPostingCategoryRepo,
	)

	return approveJobPostingIntegrationTest{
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
		submitTarget: usecase.NewSubmitJobPosting(db, jobPostingReader, jobPostingRepo, jobPostingLogRepo),
		target:       usecase.NewApproveJobPosting(db, jobPostingRepo, jobPostingLogRepo),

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

func TestApproveJobPosting_Integration_TwoAtOnceOneSucceeds(t *testing.T) {
	t.Parallel()
	ts := newApproveJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.command)
	require.NoError(t, err)
	_, err = ts.submitTarget.Submit(t.Context(), draft.PublicID)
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
			statuses[i], errs[i] = ts.target.Approve(t.Context(), draft.PublicID, 1)
			done <- struct{}{}
		})
	}

	// When
	select {
	case <-done:
		require.FailNow(t, "an approve ended while another transaction held the row lock")
	case <-time.After(200 * time.Millisecond):
	}
	require.NoError(t, holder.Rollback(t.Context()))
	wg.Wait()

	// Then
	succeeded, refused := 0, 0
	for i := range attempts {
		switch {
		case errs[i] == nil:
			succeeded++
			assert.Equal(t, domain.StatusApproved, statuses[i])
		case errors.Is(errs[i], domain.ErrInvalidTransition):
			refused++
		default:
			require.FailNow(t, "unexpected error", errs[i].Error())
		}
	}
	assert.Equal(t, 1, succeeded)
	assert.Equal(t, 1, refused)
	var status string
	var approvedRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_log WHERE kind = 'approved'").Scan(&approvedRows))
	assert.Equal(t, "approved", status)
	assert.Equal(t, 1, approvedRows)
}

func TestApproveJobPosting_Integration_StaleRevisionStoresNothing(t *testing.T) {
	t.Parallel()
	ts := newApproveJobPostingIntegrationSetup(t)

	// Given
	draft, err := ts.createTarget.Create(t.Context(), ts.command)
	require.NoError(t, err)
	_, err = ts.submitTarget.Submit(t.Context(), draft.PublicID)
	require.NoError(t, err)

	// When
	actual, err := ts.target.Approve(t.Context(), draft.PublicID, 2)

	// Then
	require.ErrorIs(t, err, domain.ErrStaleRevision)
	assert.Empty(t, actual)
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "pending_review", status)
	assert.Equal(t, 1, logRows)
}
