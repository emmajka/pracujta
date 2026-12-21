package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/shared/validation"
)

const (
	rejectJobPostingID       = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	rejectJobPostingPublicID = domain.JobPostingPublicID("bbbbbbbbbb")
)

type rejectJobPostingTest struct {
	txProviderMock        *portoutMocks.TxProvider
	jobPostingRepoMock    *portoutMocks.JobPostingRepo
	jobPostingLogRepoMock *portoutMocks.JobPostingLogRepo

	target *usecase.RejectJobPosting
}

func newRejectJobPostingTestSetup(t *testing.T) rejectJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	jobPostingLogRepoMock := portoutMocks.NewJobPostingLogRepo(t)

	return rejectJobPostingTest{
		txProviderMock:        txProviderMock,
		jobPostingRepoMock:    jobPostingRepoMock,
		jobPostingLogRepoMock: jobPostingLogRepoMock,

		target: usecase.NewRejectJobPosting(txProviderMock, jobPostingRepoMock, jobPostingLogRepoMock),
	}
}

type rejectJobPostingTxKey struct{}

// rejectJobPostingRunInTx stands in for a transaction that only runs fn, with
// a context that shows it is inside one.
func rejectJobPostingRunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(context.WithValue(ctx, rejectJobPostingTxKey{}, true))
}

// rejectJobPostingInTx matches only a context that rejectJobPostingRunInTx
// made.
func rejectJobPostingInTx() any {
	return mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(rejectJobPostingTxKey{}) != nil
	})
}

func newRejectJobPostingStored(status domain.Status) *domain.JobPosting {
	return &domain.JobPosting{
		ID:       rejectJobPostingID,
		PublicID: rejectJobPostingPublicID,
		Title:    "Go developer",
		Status:   status,
		Rev:      3,
	}
}

func TestRejectJobPosting(t *testing.T) {
	t.Parallel()
	ts := newRejectJobPostingTestSetup(t)

	// Given
	inTx := rejectJobPostingInTx()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(inTx, rejectJobPostingPublicID).
		Return(newRejectJobPostingStored("pending_review"), nil).Once()
	ts.jobPostingRepoMock.EXPECT().
		UpdateStatus(inTx, rejectJobPostingID, domain.StatusPendingReview, domain.StatusDraft).
		Return(true, nil).Once()
	ts.jobPostingLogRepoMock.EXPECT().Create(inTx, domain.JobPostingLogEntry{
		JobPostingID: rejectJobPostingID,
		Kind:         "rejected",
		FromStatus:   "pending_review",
		ToStatus:     "draft",
		Reason:       "Pay is missing.\nAdd a range.",
	}).Return(nil).Once()

	// When
	actual, err := ts.target.Reject(t.Context(), rejectJobPostingPublicID, 3, "  Pay is missing.\nAdd a range.  ")

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.StatusDraft, actual)
}

func TestRejectJobPosting_WritesNothingAndReturnsError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		status   domain.Status
		rev      int
		expected error
	}{
		{name: "a draft", status: "draft", rev: 3, expected: domain.ErrInvalidTransition},
		{name: "an approved posting", status: "approved", rev: 3, expected: domain.ErrInvalidTransition},
		{name: "a stale revision", status: "pending_review", rev: 2, expected: domain.ErrStaleRevision},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newRejectJobPostingTestSetup(t)

			// Given
			ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
			ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
				Return(newRejectJobPostingStored(tt.status), nil).Once()

			// When
			actual, err := ts.target.Reject(t.Context(), rejectJobPostingPublicID, tt.rev, "Pay is missing.")

			// Then
			require.ErrorIs(t, err, tt.expected)
			assert.Empty(t, actual)
		})
	}
}

func TestRejectJobPosting_RejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rev      int
		reason   string
		expected []validation.FieldError
	}{
		{
			name:     "missing revision",
			rev:      0,
			reason:   "Pay is missing.",
			expected: []validation.FieldError{{Field: "rev", Code: "required"}},
		},
		{
			name:     "empty reason",
			rev:      3,
			reason:   "",
			expected: []validation.FieldError{{Field: "reason", Code: "required"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newRejectJobPostingTestSetup(t)

			// Given
			ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
			ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
				Return(newRejectJobPostingStored("pending_review"), nil).Once()

			// When
			actual, err := ts.target.Reject(t.Context(), rejectJobPostingPublicID, tt.rev, tt.reason)

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Empty(t, actual)
		})
	}
}

func TestRejectJobPosting_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newRejectJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
		Return(nil, domain.ErrJobPostingNotFound).Once()

	// When
	actual, err := ts.target.Reject(t.Context(), rejectJobPostingPublicID, 3, "Pay is missing.")

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestRejectJobPosting_ReturnsErrorWhenNoRowWasUpdated(t *testing.T) {
	t.Parallel()
	ts := newRejectJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
		Return(newRejectJobPostingStored("pending_review"), nil).Once()
	ts.jobPostingRepoMock.EXPECT().
		UpdateStatus(mock.Anything, rejectJobPostingID, domain.StatusPendingReview, domain.StatusDraft).
		Return(false, nil).Once()

	// When
	actual, err := ts.target.Reject(t.Context(), rejectJobPostingPublicID, 3, "Pay is missing.")

	// Then
	require.Error(t, err)
	require.NotErrorIs(t, err, domain.ErrInvalidTransition)
	require.NotErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestRejectJobPosting_ReturnsErrorWhenAStepFails(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	tests := []struct {
		name  string
		given func(ts rejectJobPostingTest)
	}{
		{
			name: "transaction",
			given: func(ts rejectJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).Return(errBoom).Once()
			},
		},
		{
			name: "posting read",
			given: func(ts rejectJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "status update",
			given: func(ts rejectJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
					Return(newRejectJobPostingStored("pending_review"), nil).Once()
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(mock.Anything, rejectJobPostingID, domain.StatusPendingReview, domain.StatusDraft).
					Return(false, errBoom).Once()
			},
		},
		{
			name: "log insert",
			given: func(ts rejectJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(rejectJobPostingRunInTx).Once()
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, rejectJobPostingPublicID).
					Return(newRejectJobPostingStored("pending_review"), nil).Once()
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(mock.Anything, rejectJobPostingID, domain.StatusPendingReview, domain.StatusDraft).
					Return(true, nil).Once()
				ts.jobPostingLogRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(errBoom).Once()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newRejectJobPostingTestSetup(t)

			// Given
			tt.given(ts)

			// When
			actual, err := ts.target.Reject(t.Context(), rejectJobPostingPublicID, 3, "Pay is missing.")

			// Then
			require.ErrorIs(t, err, errBoom)
			assert.Empty(t, actual)
		})
	}
}
