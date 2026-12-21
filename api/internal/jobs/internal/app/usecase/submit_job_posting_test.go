package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	serviceMocks "pracujta/internal/jobs/internal/app/service/mocks"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/skill"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/shared/validation"
)

const (
	submitJobPostingID       = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	submitJobPostingPublicID = domain.JobPostingPublicID("bbbbbbbbbb")
)

type submitJobPostingTest struct {
	txProviderMock        *portoutMocks.TxProvider
	jobPostingReaderMock  *serviceMocks.JobPostingReader
	jobPostingRepoMock    *portoutMocks.JobPostingRepo
	jobPostingLogRepoMock *portoutMocks.JobPostingLogRepo

	target *usecase.SubmitJobPosting
}

func newSubmitJobPostingTestSetup(t *testing.T) submitJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingReaderMock := serviceMocks.NewJobPostingReader(t)
	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	jobPostingLogRepoMock := portoutMocks.NewJobPostingLogRepo(t)

	return submitJobPostingTest{
		txProviderMock:        txProviderMock,
		jobPostingReaderMock:  jobPostingReaderMock,
		jobPostingRepoMock:    jobPostingRepoMock,
		jobPostingLogRepoMock: jobPostingLogRepoMock,

		target: usecase.NewSubmitJobPosting(
			txProviderMock,
			jobPostingReaderMock,
			jobPostingRepoMock,
			jobPostingLogRepoMock,
		),
	}
}

type submitJobPostingTxKey struct{}

// submitJobPostingRunInTx stands in for a transaction that only runs fn, with
// a context that shows it is inside one.
func submitJobPostingRunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(context.WithValue(ctx, submitJobPostingTxKey{}, true))
}

// submitJobPostingInTx matches only a context that submitJobPostingRunInTx
// made.
func submitJobPostingInTx() any {
	return mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(submitJobPostingTxKey{}) != nil
	})
}

func TestSubmitJobPosting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		status         domain.Status
		complete       bool
		expectedStatus domain.Status
		expectedWrites bool
	}{
		{
			name:           "a complete draft becomes pending review",
			status:         "draft",
			complete:       true,
			expectedStatus: "pending_review",
			expectedWrites: true,
		},
		{
			name:           "a pending posting changes nothing",
			status:         "pending_review",
			complete:       true,
			expectedStatus: "pending_review",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newSubmitJobPostingTestSetup(t)

			// Given
			inTx := submitJobPostingInTx()
			stored := &domain.JobPosting{
				ID:         submitJobPostingID,
				PublicID:   submitJobPostingPublicID,
				Title:      "Go developer",
				Status:     tt.status,
				EmployerID: "0190a000-0000-7000-8000-00000000e001",
			}
			if tt.complete {
				stored.Description = "Build the backend."
				stored.Apply = domain.Apply{Kind: "link", Value: "https://example.com/jobs/1"}
				stored.WorkTime = "full_time"
				stored.Seniority = "junior"
				stored.Locations = []location.PostingLocation{{Code: "gn-1", WorkModel: "office"}}
				stored.ContractOptions = []domain.ContractOption{{Type: "b2b"}}
				stored.Skills = []skill.Code{"go"}
				stored.Categories = []category.Code{"backend"}
			}
			ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
			ts.jobPostingReaderMock.EXPECT().GetForUpdate(inTx, submitJobPostingPublicID).Return(stored, nil).Once()
			if tt.expectedWrites {
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(inTx, submitJobPostingID, domain.StatusDraft, domain.StatusPendingReview).
					Return(true, nil).Once()
				ts.jobPostingLogRepoMock.EXPECT().Create(inTx, domain.JobPostingLogEntry{
					JobPostingID: submitJobPostingID,
					Kind:         "submitted",
					FromStatus:   "draft",
					ToStatus:     "pending_review",
				}).Return(nil).Once()
			}

			// When
			actual, err := ts.target.Submit(t.Context(), submitJobPostingPublicID)

			// Then
			require.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, actual)
		})
	}
}

func TestSubmitJobPosting_RejectsIncompleteDraft(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingTestSetup(t)

	// Given
	stored := &domain.JobPosting{
		ID:         submitJobPostingID,
		PublicID:   submitJobPostingPublicID,
		Title:      "Go developer",
		Status:     "draft",
		EmployerID: "0190a000-0000-7000-8000-00000000e001",
	}
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
	ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).Return(stored, nil).Once()

	// When
	actual, err := ts.target.Submit(t.Context(), submitJobPostingPublicID)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Contains(t, invalid.Fields, validation.FieldError{Field: "description", Code: "required"})
	assert.Empty(t, actual)
}

func TestSubmitJobPosting_RejectsOtherStatus(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingTestSetup(t)

	// Given
	stored := &domain.JobPosting{
		ID:         submitJobPostingID,
		PublicID:   submitJobPostingPublicID,
		Title:      "Go developer",
		Status:     "approved",
		EmployerID: "0190a000-0000-7000-8000-00000000e001",
	}
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
	ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).Return(stored, nil).Once()

	// When
	actual, err := ts.target.Submit(t.Context(), submitJobPostingPublicID)

	// Then
	require.ErrorIs(t, err, domain.ErrInvalidTransition)
	assert.Empty(t, actual)
}

func TestSubmitJobPosting_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
	ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).
		Return(nil, domain.ErrJobPostingNotFound).Once()

	// When
	actual, err := ts.target.Submit(t.Context(), submitJobPostingPublicID)

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestSubmitJobPosting_ReturnsErrorWhenNoDraftWasUpdated(t *testing.T) {
	t.Parallel()
	ts := newSubmitJobPostingTestSetup(t)

	// Given
	stored := &domain.JobPosting{
		ID:          submitJobPostingID,
		PublicID:    submitJobPostingPublicID,
		Title:       "Go developer",
		Status:      "draft",
		EmployerID:  "0190a000-0000-7000-8000-00000000e001",
		Description: "Build the backend.",
		Apply:       domain.Apply{Kind: "link", Value: "https://example.com/jobs/1"},
		WorkTime:    "full_time",
		Seniority:   "junior",

		Locations:       []location.PostingLocation{{Code: "gn-1", WorkModel: "office"}},
		ContractOptions: []domain.ContractOption{{Type: "b2b"}},
		Skills:          []skill.Code{"go"},
		Categories:      []category.Code{"backend"},
	}
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
	ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).Return(stored, nil).Once()
	ts.jobPostingRepoMock.EXPECT().
		UpdateStatus(mock.Anything, submitJobPostingID, domain.StatusDraft, domain.StatusPendingReview).
		Return(false, nil).Once()

	// When
	actual, err := ts.target.Submit(t.Context(), submitJobPostingPublicID)

	// Then
	require.Error(t, err)
	require.NotErrorIs(t, err, domain.ErrInvalidTransition)
	require.NotErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestSubmitJobPosting_ReturnsErrorWhenAStepFails(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	tests := []struct {
		name  string
		given func(ts submitJobPostingTest, stored *domain.JobPosting)
	}{
		{
			name: "transaction",
			given: func(ts submitJobPostingTest, _ *domain.JobPosting) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).Return(errBoom).Once()
			},
		},
		{
			name: "posting reader",
			given: func(ts submitJobPostingTest, _ *domain.JobPosting) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
				ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "status update",
			given: func(ts submitJobPostingTest, stored *domain.JobPosting) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
				ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).
					Return(stored, nil).Once()
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(mock.Anything, submitJobPostingID, domain.StatusDraft, domain.StatusPendingReview).
					Return(false, errBoom).Once()
			},
		},
		{
			name: "log insert",
			given: func(ts submitJobPostingTest, stored *domain.JobPosting) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(submitJobPostingRunInTx).Once()
				ts.jobPostingReaderMock.EXPECT().GetForUpdate(mock.Anything, submitJobPostingPublicID).
					Return(stored, nil).Once()
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(mock.Anything, submitJobPostingID, domain.StatusDraft, domain.StatusPendingReview).
					Return(true, nil).Once()
				ts.jobPostingLogRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(errBoom).Once()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newSubmitJobPostingTestSetup(t)

			// Given
			stored := &domain.JobPosting{
				ID:          submitJobPostingID,
				PublicID:    submitJobPostingPublicID,
				Title:       "Go developer",
				Status:      "draft",
				EmployerID:  "0190a000-0000-7000-8000-00000000e001",
				Description: "Build the backend.",
				Apply:       domain.Apply{Kind: "link", Value: "https://example.com/jobs/1"},
				WorkTime:    "full_time",
				Seniority:   "junior",

				Locations:       []location.PostingLocation{{Code: "gn-1", WorkModel: "office"}},
				ContractOptions: []domain.ContractOption{{Type: "b2b"}},
				Skills:          []skill.Code{"go"},
				Categories:      []category.Code{"backend"},
			}
			tt.given(ts, stored)

			// When
			actual, err := ts.target.Submit(t.Context(), submitJobPostingPublicID)

			// Then
			require.ErrorIs(t, err, errBoom)
			assert.Empty(t, actual)
		})
	}
}
