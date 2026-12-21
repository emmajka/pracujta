package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	serviceMocks "pracujta/internal/jobs/internal/app/service/mocks"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
)

type getJobPostingTest struct {
	txProviderMock        *portoutMocks.TxProvider
	jobPostingReaderMock  *serviceMocks.JobPostingReader
	jobPostingLogRepoMock *portoutMocks.JobPostingLogRepo
	employerClientMock    *portoutMocks.EmployerClient

	target *usecase.GetJobPosting
}

func newGetJobPostingTestSetup(t *testing.T) getJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingReaderMock := serviceMocks.NewJobPostingReader(t)
	jobPostingLogRepoMock := portoutMocks.NewJobPostingLogRepo(t)
	employerClientMock := portoutMocks.NewEmployerClient(t)

	return getJobPostingTest{
		txProviderMock:        txProviderMock,
		jobPostingReaderMock:  jobPostingReaderMock,
		jobPostingLogRepoMock: jobPostingLogRepoMock,
		employerClientMock:    employerClientMock,

		target: usecase.NewGetJobPosting(txProviderMock, jobPostingReaderMock, jobPostingLogRepoMock, employerClientMock),
	}
}

// getJobPostingRunInReadTx stands in for a transaction that only runs fn.
func getJobPostingRunInReadTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type getJobPostingTxKey struct{}

func TestGetJobPosting_ReturnsPostingAndEmployer(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	const employerID = domain.EmployerID("0190a000-0000-7000-8000-00000000e001")
	expected := &domain.JobPostingView{
		Posting: &domain.JobPosting{
			ID:         id,
			PublicID:   "bbbbbbbbbb",
			Title:      "Go developer",
			Status:     "draft",
			EmployerID: employerID,
		},
		Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"},
	}
	insideTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(getJobPostingTxKey{}) != nil
	})
	outsideTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(getJobPostingTxKey{}) == nil
	})
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, getJobPostingTxKey{}, true))
		}).Once()
	ts.jobPostingReaderMock.EXPECT().Get(insideTx, domain.JobPostingPublicID("bbbbbbbbbb")).
		Return(expected.Posting, nil).Once()
	ts.jobPostingLogRepoMock.EXPECT().GetLatest(insideTx, id).Return(nil, nil).Once()
	ts.employerClientMock.EXPECT().GetByID(outsideTx, employerID).
		Return(domain.Employer{ID: employerID, PublicID: "cccccccccc", Name: "Acme ł"}, nil).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestGetJobPosting_ReturnsErrorWhenEmployerLookupFails(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	tests := []struct {
		name     string
		expected error
	}{
		{name: "employer not found", expected: domain.ErrEmployerNotFound},
		{name: "other client error", expected: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newGetJobPostingTestSetup(t)

			// Given
			const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
			const employerID = domain.EmployerID("0190a000-0000-7000-8000-00000000e001")
			stored := &domain.JobPosting{ID: id, PublicID: "bbbbbbbbbb", Title: "Go developer", EmployerID: employerID}
			ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
				RunAndReturn(getJobPostingRunInReadTx).Once()
			ts.jobPostingReaderMock.EXPECT().Get(mock.Anything, domain.JobPostingPublicID("bbbbbbbbbb")).
				Return(stored, nil).Once()
			ts.jobPostingLogRepoMock.EXPECT().GetLatest(mock.Anything, id).Return(nil, nil).Once()
			ts.employerClientMock.EXPECT().GetByID(mock.Anything, employerID).Return(domain.Employer{}, tt.expected).Once()

			// When
			actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

			// Then
			require.ErrorIs(t, err, tt.expected)
			require.NotErrorIs(t, err, domain.ErrJobPostingNotFound)
			assert.Nil(t, actual)
		})
	}
}

func TestGetJobPosting_ReturnsNotFound(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(getJobPostingRunInReadTx).Once()
	ts.jobPostingReaderMock.EXPECT().Get(mock.Anything, domain.JobPostingPublicID("zzzzzzzzzz")).
		Return(nil, domain.ErrJobPostingNotFound).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "zzzzzzzzzz")

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Nil(t, actual)
}

func TestGetJobPosting_ReturnsErrorWhenReaderFails(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	errBoom := errors.New("boom")
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(getJobPostingRunInReadTx).Once()
	ts.jobPostingReaderMock.EXPECT().Get(mock.Anything, domain.JobPostingPublicID("bbbbbbbbbb")).
		Return(nil, errBoom).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

	// Then
	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, actual)
}

func TestGetJobPosting_ReturnsErrorWhenTransactionFails(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	errBoom := errors.New("boom")
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).Return(errBoom).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

	// Then
	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, actual)
}

func TestGetJobPosting_ReturnsRejectionWhenLatestRowIsARejection(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	const employerID = domain.EmployerID("0190a000-0000-7000-8000-00000000e001")
	rejectedAt := time.Date(2026, 12, 21, 9, 30, 0, 0, time.UTC)
	stored := &domain.JobPosting{ID: id, PublicID: "bbbbbbbbbb", Title: "Go developer", EmployerID: employerID}
	expected := &domain.JobPostingView{
		Posting:   stored,
		Employer:  domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"},
		Rejection: &domain.Rejection{Reason: "The description is a placeholder.", RejectedAt: rejectedAt},
	}
	insideTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(getJobPostingTxKey{}) != nil
	})
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, getJobPostingTxKey{}, true))
		}).Once()
	ts.jobPostingReaderMock.EXPECT().Get(insideTx, domain.JobPostingPublicID("bbbbbbbbbb")).Return(stored, nil).Once()
	ts.jobPostingLogRepoMock.EXPECT().GetLatest(insideTx, id).Return(&domain.JobPostingLogRecord{
		Kind:      domain.LogKindRejected,
		Reason:    "The description is a placeholder.",
		CreatedAt: rejectedAt,
	}, nil).Once()
	ts.employerClientMock.EXPECT().GetByID(mock.Anything, employerID).
		Return(domain.Employer{ID: employerID, PublicID: "cccccccccc", Name: "Acme ł"}, nil).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestGetJobPosting_ReturnsNoRejectionWhenLatestRowIsAnotherMove(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		latest *domain.JobPostingLogRecord
	}{
		{name: "no rows", latest: nil},
		{name: "a submit", latest: &domain.JobPostingLogRecord{Kind: domain.LogKindSubmitted}},
		{name: "an approval", latest: &domain.JobPostingLogRecord{Kind: domain.LogKindApproved}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newGetJobPostingTestSetup(t)

			// Given
			const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
			const employerID = domain.EmployerID("0190a000-0000-7000-8000-00000000e001")
			stored := &domain.JobPosting{ID: id, PublicID: "bbbbbbbbbb", Title: "Go developer", EmployerID: employerID}
			ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
				RunAndReturn(getJobPostingRunInReadTx).Once()
			ts.jobPostingReaderMock.EXPECT().Get(mock.Anything, domain.JobPostingPublicID("bbbbbbbbbb")).
				Return(stored, nil).Once()
			ts.jobPostingLogRepoMock.EXPECT().GetLatest(mock.Anything, id).Return(tt.latest, nil).Once()
			ts.employerClientMock.EXPECT().GetByID(mock.Anything, employerID).
				Return(domain.Employer{ID: employerID, PublicID: "cccccccccc", Name: "Acme ł"}, nil).Once()

			// When
			actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

			// Then
			require.NoError(t, err)
			assert.Nil(t, actual.Rejection)
		})
	}
}

func TestGetJobPosting_ReturnsErrorWhenLogLookupFails(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	errBoom := errors.New("boom")
	stored := &domain.JobPosting{ID: id, PublicID: "bbbbbbbbbb", Title: "Go developer"}
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(getJobPostingRunInReadTx).Once()
	ts.jobPostingReaderMock.EXPECT().Get(mock.Anything, domain.JobPostingPublicID("bbbbbbbbbb")).
		Return(stored, nil).Once()
	ts.jobPostingLogRepoMock.EXPECT().GetLatest(mock.Anything, id).Return(nil, errBoom).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

	// Then
	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, actual)
}
