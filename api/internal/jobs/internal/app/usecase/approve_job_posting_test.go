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
	approveJobPostingID       = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	approveJobPostingPublicID = domain.JobPostingPublicID("bbbbbbbbbb")
)

type approveJobPostingTest struct {
	txProviderMock        *portoutMocks.TxProvider
	jobPostingRepoMock    *portoutMocks.JobPostingRepo
	jobPostingLogRepoMock *portoutMocks.JobPostingLogRepo

	target *usecase.ApproveJobPosting
}

func newApproveJobPostingTestSetup(t *testing.T) approveJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	jobPostingLogRepoMock := portoutMocks.NewJobPostingLogRepo(t)

	return approveJobPostingTest{
		txProviderMock:        txProviderMock,
		jobPostingRepoMock:    jobPostingRepoMock,
		jobPostingLogRepoMock: jobPostingLogRepoMock,

		target: usecase.NewApproveJobPosting(txProviderMock, jobPostingRepoMock, jobPostingLogRepoMock),
	}
}

type approveJobPostingTxKey struct{}

// approveJobPostingRunInTx stands in for a transaction that only runs fn, with
// a context that shows it is inside one.
func approveJobPostingRunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(context.WithValue(ctx, approveJobPostingTxKey{}, true))
}

// approveJobPostingInTx matches only a context that approveJobPostingRunInTx
// made.
func approveJobPostingInTx() any {
	return mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(approveJobPostingTxKey{}) != nil
	})
}

func newApproveJobPostingStored(status domain.Status) *domain.JobPosting {
	return &domain.JobPosting{
		ID:       approveJobPostingID,
		PublicID: approveJobPostingPublicID,
		Title:    "Go developer",
		Status:   status,
		Rev:      3,
	}
}

func TestApproveJobPosting(t *testing.T) {
	t.Parallel()
	ts := newApproveJobPostingTestSetup(t)

	// Given
	inTx := approveJobPostingInTx()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(inTx, approveJobPostingPublicID).
		Return(newApproveJobPostingStored("pending_review"), nil).Once()
	ts.jobPostingRepoMock.EXPECT().
		UpdateStatus(inTx, approveJobPostingID, domain.StatusPendingReview, domain.StatusApproved).
		Return(true, nil).Once()
	ts.jobPostingLogRepoMock.EXPECT().Create(inTx, domain.JobPostingLogEntry{
		JobPostingID: approveJobPostingID,
		Kind:         "approved",
		FromStatus:   "pending_review",
		ToStatus:     "approved",
	}).Return(nil).Once()

	// When
	actual, err := ts.target.Approve(t.Context(), approveJobPostingPublicID, 3)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.StatusApproved, actual)
}

func TestApproveJobPosting_WritesNothingAndReturnsError(t *testing.T) {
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
			ts := newApproveJobPostingTestSetup(t)

			// Given
			ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
			ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
				Return(newApproveJobPostingStored(tt.status), nil).Once()

			// When
			actual, err := ts.target.Approve(t.Context(), approveJobPostingPublicID, tt.rev)

			// Then
			require.ErrorIs(t, err, tt.expected)
			assert.Empty(t, actual)
		})
	}
}

func TestApproveJobPosting_RejectsMissingRevision(t *testing.T) {
	t.Parallel()
	ts := newApproveJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
		Return(newApproveJobPostingStored("pending_review"), nil).Once()

	// When
	actual, err := ts.target.Approve(t.Context(), approveJobPostingPublicID, 0)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "rev", Code: "required"}}, invalid.Fields)
	assert.Empty(t, actual)
}

func TestApproveJobPosting_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newApproveJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
		Return(nil, domain.ErrJobPostingNotFound).Once()

	// When
	actual, err := ts.target.Approve(t.Context(), approveJobPostingPublicID, 3)

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestApproveJobPosting_ReturnsErrorWhenNoRowWasUpdated(t *testing.T) {
	t.Parallel()
	ts := newApproveJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
		Return(newApproveJobPostingStored("pending_review"), nil).Once()
	ts.jobPostingRepoMock.EXPECT().
		UpdateStatus(mock.Anything, approveJobPostingID, domain.StatusPendingReview, domain.StatusApproved).
		Return(false, nil).Once()

	// When
	actual, err := ts.target.Approve(t.Context(), approveJobPostingPublicID, 3)

	// Then
	require.Error(t, err)
	require.NotErrorIs(t, err, domain.ErrInvalidTransition)
	require.NotErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Empty(t, actual)
}

func TestApproveJobPosting_ReturnsErrorWhenAStepFails(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	tests := []struct {
		name  string
		given func(ts approveJobPostingTest)
	}{
		{
			name: "transaction",
			given: func(ts approveJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).Return(errBoom).Once()
			},
		},
		{
			name: "posting read",
			given: func(ts approveJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "status update",
			given: func(ts approveJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
					Return(newApproveJobPostingStored("pending_review"), nil).Once()
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(mock.Anything, approveJobPostingID, domain.StatusPendingReview, domain.StatusApproved).
					Return(false, errBoom).Once()
			},
		},
		{
			name: "log insert",
			given: func(ts approveJobPostingTest) {
				ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(approveJobPostingRunInTx).Once()
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, approveJobPostingPublicID).
					Return(newApproveJobPostingStored("pending_review"), nil).Once()
				ts.jobPostingRepoMock.EXPECT().
					UpdateStatus(mock.Anything, approveJobPostingID, domain.StatusPendingReview, domain.StatusApproved).
					Return(true, nil).Once()
				ts.jobPostingLogRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(errBoom).Once()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newApproveJobPostingTestSetup(t)

			// Given
			tt.given(ts)

			// When
			actual, err := ts.target.Approve(t.Context(), approveJobPostingPublicID, 3)

			// Then
			require.ErrorIs(t, err, errBoom)
			assert.Empty(t, actual)
		})
	}
}
