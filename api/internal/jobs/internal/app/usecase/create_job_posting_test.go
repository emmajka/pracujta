package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/app/port/in"
	"pracujta/internal/jobs/internal/app/port/out"
	portoutMocks "pracujta/internal/jobs/internal/app/port/out/mocks"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
)

const createJobPostingValidTitle = "Go developer"

type createJobPostingTest struct {
	txProviderMock     *portoutMocks.TxProvider
	jobPostingRepoMock *portoutMocks.JobPostingRepo
	uuidGenMock        *portoutMocks.UUIDGenerator
	publicIDGenMock    *portoutMocks.PublicIDGenerator

	target *usecase.CreateJobPosting
}

func newCreateJobPostingTestSetup(t *testing.T) createJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	uuidGenMock := portoutMocks.NewUUIDGenerator(t)
	publicIDGenMock := portoutMocks.NewPublicIDGenerator(t)

	return createJobPostingTest{
		txProviderMock:     txProviderMock,
		jobPostingRepoMock: jobPostingRepoMock,
		uuidGenMock:        uuidGenMock,
		publicIDGenMock:    publicIDGenMock,

		target: usecase.NewCreateJobPosting(txProviderMock, jobPostingRepoMock, uuidGenMock, publicIDGenMock),
	}
}

// createJobPostingRunInTx lets a mock TxProvider run its callback, like a real one that commits.
func createJobPostingRunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func createJobPostingDraft(id, publicID string) domain.JobPosting {
	return domain.JobPosting{
		ID:       domain.JobPostingID(id),
		PublicID: domain.JobPostingPublicID(publicID),
		Title:    createJobPostingValidTitle,
		Status:   "draft",
	}
}

func TestCreateJobPosting_SavesDraftWithGeneratedIDs(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	expected := createJobPostingDraft("11111111-1111-1111-1111-111111111111", "abcdefghjk")
	ts.uuidGenMock.EXPECT().NewUUID().Return("11111111-1111-1111-1111-111111111111", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("abcdefghjk").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, expected).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: "  Go developer "})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_SavesInsideTransaction(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	type txKey struct{}
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, txKey{}, "tx"))
		}).Once()
	inTransaction := mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(txKey{}) == "tx" })
	ts.jobPostingRepoMock.EXPECT().Save(inTransaction, createJobPostingDraft("u1", "p1")).Return(nil).Once()

	// When
	_, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: createJobPostingValidTitle})

	// Then
	require.NoError(t, err)
}

func TestCreateJobPosting_RetriesWithNewIDsWhenPublicIDTaken(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	taken := fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
	expected := createJobPostingDraft("u3", "p3")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u2", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u3", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p2").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p3").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Times(3)
	ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, createJobPostingDraft("u1", "p1")).Return(taken).Once()
	ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, createJobPostingDraft("u2", "p2")).Return(taken).Once()
	ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, expected).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: createJobPostingValidTitle})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_PublicIDRetryLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		taken            int
		expectedAttempts int
		expectedErr      error
	}{
		{name: "free on the first attempt", taken: 0, expectedAttempts: 1},
		{name: "free on the last attempt", taken: 4, expectedAttempts: 5},
		{name: "taken on every attempt", taken: 5, expectedAttempts: 5, expectedErr: out.ErrPublicIDTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newCreateJobPostingTestSetup(t)

			// Given
			taken := fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
			ts.uuidGenMock.EXPECT().NewUUID().Return("u", nil).Times(tt.expectedAttempts)
			ts.publicIDGenMock.EXPECT().NewPublicID().Return("p").Times(tt.expectedAttempts)
			ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Times(tt.expectedAttempts)
			if tt.taken > 0 {
				ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, mock.Anything).Return(taken).Times(tt.taken)
			}
			if tt.expectedErr == nil {
				ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Once()
			}

			// When
			_, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: createJobPostingValidTitle})

			// Then
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)

				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCreateJobPosting_DoesNotRetryOtherErrors(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Save(mock.Anything, mock.Anything).Return(boom).Once()

	// When
	_, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: createJobPostingValidTitle})

	// Then
	require.ErrorIs(t, err, boom)
}

func TestCreateJobPosting_ReturnsUUIDGeneratorError(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("", boom).Once()

	// When
	_, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: createJobPostingValidTitle})

	// Then
	require.ErrorIs(t, err, boom)
}

func TestCreateJobPosting_RejectsInvalidTitleWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	// The use case generates the IDs before it checks the title.
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	_, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: "   "})

	// Then
	var invalid *domain.ValidationError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []domain.FieldError{{Field: "title", Code: "required"}}, invalid.Fields)
}
