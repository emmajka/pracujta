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
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/skill"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
)

type getJobPostingTest struct {
	txProviderMock                   *portoutMocks.TxProvider
	jobPostingRepoMock               *portoutMocks.JobPostingRepo
	jobPostingLocationRepoMock       *portoutMocks.JobPostingLocationRepo
	jobPostingContractOptionRepoMock *portoutMocks.JobPostingContractOptionRepo
	jobPostingSkillRepoMock          *portoutMocks.JobPostingSkillRepo
	jobPostingCategoryRepoMock       *portoutMocks.JobPostingCategoryRepo

	target *usecase.GetJobPosting
}

func newGetJobPostingTestSetup(t *testing.T) getJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	jobPostingLocationRepoMock := portoutMocks.NewJobPostingLocationRepo(t)
	jobPostingContractOptionRepoMock := portoutMocks.NewJobPostingContractOptionRepo(t)
	jobPostingSkillRepoMock := portoutMocks.NewJobPostingSkillRepo(t)
	jobPostingCategoryRepoMock := portoutMocks.NewJobPostingCategoryRepo(t)

	return getJobPostingTest{
		txProviderMock:                   txProviderMock,
		jobPostingRepoMock:               jobPostingRepoMock,
		jobPostingLocationRepoMock:       jobPostingLocationRepoMock,
		jobPostingContractOptionRepoMock: jobPostingContractOptionRepoMock,
		jobPostingSkillRepoMock:          jobPostingSkillRepoMock,
		jobPostingCategoryRepoMock:       jobPostingCategoryRepoMock,

		target: usecase.NewGetJobPosting(
			txProviderMock,
			jobPostingRepoMock,
			jobPostingLocationRepoMock,
			jobPostingContractOptionRepoMock,
			jobPostingSkillRepoMock,
			jobPostingCategoryRepoMock,
		),
	}
}

// getJobPostingRunInReadTx stands in for a transaction that only runs fn.
func getJobPostingRunInReadTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestGetJobPosting_ReturnsPostingWithChildRows(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	stored := &domain.JobPosting{ID: id, PublicID: "bbbbbbbbbb", Title: "Go developer", Status: "draft"}
	locations := []location.PostingLocation{{Code: "gn-9002", WorkModel: "office"}, {Code: "PL", WorkModel: "remote"}}
	options := []domain.ContractOption{
		{Type: "employment"},
		{Type: "b2b", Pay: &pay.Pay{
			Min:      100,
			Max:      200,
			Currency: pay.Currency{Code: "PLN", Decimals: 2},
			Period:   "month",
			Basis:    "net",
		}},
	}
	skills := []skill.Code{"java", "go"}
	categories := []category.Code{"backend"}
	expected := &domain.JobPosting{
		ID:              id,
		PublicID:        "bbbbbbbbbb",
		Title:           "Go developer",
		Status:          "draft",
		Locations:       locations,
		ContractOptions: options,
		Skills:          skills,
		Categories:      categories,
	}
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(getJobPostingRunInReadTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, domain.JobPostingPublicID("bbbbbbbbbb")).
		Return(stored, nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(locations, nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(options, nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(skills, nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(categories, nil).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestGetJobPosting_NotFoundSkipsChildRows(t *testing.T) {
	t.Parallel()
	ts := newGetJobPostingTestSetup(t)

	// Given
	ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
		RunAndReturn(getJobPostingRunInReadTx).Once()
	ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, domain.JobPostingPublicID("zzzzzzzzzz")).
		Return(nil, domain.ErrJobPostingNotFound).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "zzzzzzzzzz")

	// Then
	require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
	assert.Nil(t, actual)
}

func TestGetJobPosting_ReturnsErrorWhenChildRepoFails(t *testing.T) {
	t.Parallel()

	const id = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	errBoom := errors.New("boom")
	tests := []struct {
		name  string
		given func(ts getJobPostingTest)
	}{
		{
			name: "locations",
			given: func(ts getJobPostingTest) {
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "contract options",
			given: func(ts getJobPostingTest) {
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "skills",
			given: func(ts getJobPostingTest) {
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, nil).Once()
				ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, errBoom).Once()
			},
		},
		{
			name: "categories",
			given: func(ts getJobPostingTest) {
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, nil).Once()
				ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).Return(nil, nil).Once()
				ts.jobPostingCategoryRepoMock.EXPECT().GetByJobPostingID(mock.Anything, id).
					Return(nil, errBoom).Once()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newGetJobPostingTestSetup(t)

			// Given
			stored := &domain.JobPosting{ID: id, PublicID: "bbbbbbbbbb", Title: "Go developer", Status: "draft"}
			ts.txProviderMock.EXPECT().InReadTx(mock.Anything, mock.Anything).
				RunAndReturn(getJobPostingRunInReadTx).Once()
			ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, domain.JobPostingPublicID("bbbbbbbbbb")).
				Return(stored, nil).Once()
			tt.given(ts)

			// When
			actual, err := ts.target.Get(t.Context(), "bbbbbbbbbb")

			// Then
			require.ErrorIs(t, err, errBoom)
			assert.Nil(t, actual)
		})
	}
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
