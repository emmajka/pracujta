package usecase_test

import (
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
	jobPostingRepoMock *portoutMocks.JobPostingRepo
	uuidGenMock        *portoutMocks.UUIDGenerator
	publicIDGenMock    *portoutMocks.PublicIDGenerator

	target *usecase.CreateJobPosting
}

func newCreateJobPostingTestSetup(t *testing.T) createJobPostingTest {
	t.Helper()

	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	uuidGenMock := portoutMocks.NewUUIDGenerator(t)
	publicIDGenMock := portoutMocks.NewPublicIDGenerator(t)

	return createJobPostingTest{
		jobPostingRepoMock: jobPostingRepoMock,
		uuidGenMock:        uuidGenMock,
		publicIDGenMock:    publicIDGenMock,

		target: usecase.NewCreateJobPosting(jobPostingRepoMock, uuidGenMock, publicIDGenMock),
	}
}

func createJobPostingDraft(id, publicID string) *domain.JobPosting {
	return &domain.JobPosting{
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
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: "  Go developer "})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_SavesDraftWithEveryField(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		CompanyName:      new("Acme"),
		Description:      new("First line\nł"),
		Apply:            &domain.ApplyInput{Type: "link", Value: "https://example.com/apply"},
		WorkTime:         new("part_time"),
		WorkModels:       []string{"hybrid", "remote"},
		HybridAttendance: &domain.HybridAttendanceInput{Type: "schedule", Days: new(2), Period: "week"},
	}
	expected := &domain.JobPosting{
		ID:               "u1",
		PublicID:         "p1",
		Title:            createJobPostingValidTitle,
		Status:           "draft",
		CompanyName:      "Acme",
		Description:      "First line\nł",
		Apply:            domain.Apply{Kind: "link", Value: "https://example.com/apply"},
		WorkTime:         "part_time",
		WorkModels:       []domain.WorkModel{"hybrid", "remote"},
		HybridAttendance: domain.HybridAttendance{Kind: "schedule", Days: 2, Period: "week"},
	}
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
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
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, createJobPostingDraft("u1", "p1")).Return(taken).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, createJobPostingDraft("u2", "p2")).Return(taken).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()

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
			if tt.taken > 0 {
				ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(taken).Times(tt.taken)
			}
			if tt.expectedErr == nil {
				ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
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
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), in.CreateJobPostingCommand{Title: createJobPostingValidTitle})

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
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
