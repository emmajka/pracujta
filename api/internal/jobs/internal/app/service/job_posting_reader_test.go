package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/app/service"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/skill"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
)

const (
	jobPostingReaderID       = domain.JobPostingID("0190a000-0000-7000-8000-000000000002")
	jobPostingReaderPublicID = domain.JobPostingPublicID("bbbbbbbbbb")
)

type jobPostingReaderTest struct {
	jobPostingRepoMock               *portoutMocks.JobPostingRepo
	jobPostingLocationRepoMock       *portoutMocks.JobPostingLocationRepo
	jobPostingContractOptionRepoMock *portoutMocks.JobPostingContractOptionRepo
	jobPostingSkillRepoMock          *portoutMocks.JobPostingSkillRepo
	jobPostingCategoryRepoMock       *portoutMocks.JobPostingCategoryRepo

	target service.JobPostingReader
}

func newJobPostingReaderTestSetup(t *testing.T) jobPostingReaderTest {
	t.Helper()

	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	jobPostingLocationRepoMock := portoutMocks.NewJobPostingLocationRepo(t)
	jobPostingContractOptionRepoMock := portoutMocks.NewJobPostingContractOptionRepo(t)
	jobPostingSkillRepoMock := portoutMocks.NewJobPostingSkillRepo(t)
	jobPostingCategoryRepoMock := portoutMocks.NewJobPostingCategoryRepo(t)

	return jobPostingReaderTest{
		jobPostingRepoMock:               jobPostingRepoMock,
		jobPostingLocationRepoMock:       jobPostingLocationRepoMock,
		jobPostingContractOptionRepoMock: jobPostingContractOptionRepoMock,
		jobPostingSkillRepoMock:          jobPostingSkillRepoMock,
		jobPostingCategoryRepoMock:       jobPostingCategoryRepoMock,

		target: service.NewJobPostingReader(
			jobPostingRepoMock,
			jobPostingLocationRepoMock,
			jobPostingContractOptionRepoMock,
			jobPostingSkillRepoMock,
			jobPostingCategoryRepoMock,
		),
	}
}

func TestJobPostingReader_ReturnsPostingWithLists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(ts jobPostingReaderTest, stored *domain.JobPosting) (*domain.JobPosting, error)
	}{
		{
			name: "get",
			call: func(ts jobPostingReaderTest, stored *domain.JobPosting) (*domain.JobPosting, error) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(stored, nil).Once()

				return ts.target.Get(t.Context(), jobPostingReaderPublicID)
			},
		},
		{
			name: "get for update",
			call: func(ts jobPostingReaderTest, stored *domain.JobPosting) (*domain.JobPosting, error) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, jobPostingReaderPublicID).
					Return(stored, nil).Once()

				return ts.target.GetForUpdate(t.Context(), jobPostingReaderPublicID)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingReaderTestSetup(t)

			// Given
			stored := &domain.JobPosting{
				ID:         jobPostingReaderID,
				PublicID:   jobPostingReaderPublicID,
				Title:      "Go developer",
				Status:     "draft",
				EmployerID: "0190a000-0000-7000-8000-00000000e001",
			}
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
				ID:              jobPostingReaderID,
				PublicID:        jobPostingReaderPublicID,
				Title:           "Go developer",
				Status:          "draft",
				EmployerID:      "0190a000-0000-7000-8000-00000000e001",
				Locations:       locations,
				ContractOptions: options,
				Skills:          skills,
				Categories:      categories,
			}
			ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
				Return(locations, nil).Once()
			ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
				Return(options, nil).Once()
			ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
				Return(skills, nil).Once()
			ts.jobPostingCategoryRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
				Return(categories, nil).Once()

			// When
			actual, err := tt.call(ts, stored)

			// Then
			require.NoError(t, err)
			assert.Equal(t, expected, actual)
			assert.Empty(t, stored.Locations)
			assert.Empty(t, stored.ContractOptions)
			assert.Empty(t, stored.Skills)
			assert.Empty(t, stored.Categories)
		})
	}
}

type jobPostingReaderCtxKey struct{}

func TestJobPostingReader_ReadsEverythingWithTheCallersContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(ctx context.Context, ts jobPostingReaderTest, ownCtx any) error
	}{
		{
			name: "get",
			call: func(ctx context.Context, ts jobPostingReaderTest, ownCtx any) error {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(ownCtx, jobPostingReaderPublicID).
					Return(&domain.JobPosting{ID: jobPostingReaderID}, nil).Once()
				_, err := ts.target.Get(ctx, jobPostingReaderPublicID)

				return err
			},
		},
		{
			name: "get for update",
			call: func(ctx context.Context, ts jobPostingReaderTest, ownCtx any) error {
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(ownCtx, jobPostingReaderPublicID).
					Return(&domain.JobPosting{ID: jobPostingReaderID}, nil).Once()
				_, err := ts.target.GetForUpdate(ctx, jobPostingReaderPublicID)

				return err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingReaderTestSetup(t)

			// Given
			ctx := context.WithValue(t.Context(), jobPostingReaderCtxKey{}, true)
			ownCtx := mock.MatchedBy(func(ctx context.Context) bool {
				return ctx.Value(jobPostingReaderCtxKey{}) != nil
			})
			ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(ownCtx, jobPostingReaderID).
				Return(nil, nil).Once()
			ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(ownCtx, jobPostingReaderID).
				Return(nil, nil).Once()
			ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(ownCtx, jobPostingReaderID).
				Return(nil, nil).Once()
			ts.jobPostingCategoryRepoMock.EXPECT().GetByJobPostingID(ownCtx, jobPostingReaderID).
				Return(nil, nil).Once()

			// When
			err := tt.call(ctx, ts, ownCtx)

			// Then
			require.NoError(t, err)
		})
	}
}

func TestJobPostingReader_ReturnsNotFoundWithoutReadingLists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(ts jobPostingReaderTest) (*domain.JobPosting, error)
	}{
		{
			name: "get",
			call: func(ts jobPostingReaderTest) (*domain.JobPosting, error) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(nil, domain.ErrJobPostingNotFound).Once()

				return ts.target.Get(t.Context(), jobPostingReaderPublicID)
			},
		},
		{
			name: "get for update",
			call: func(ts jobPostingReaderTest) (*domain.JobPosting, error) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicIDForUpdate(mock.Anything, jobPostingReaderPublicID).
					Return(nil, domain.ErrJobPostingNotFound).Once()

				return ts.target.GetForUpdate(t.Context(), jobPostingReaderPublicID)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingReaderTestSetup(t)

			// When
			actual, err := tt.call(ts)

			// Then
			require.ErrorIs(t, err, domain.ErrJobPostingNotFound)
			assert.Nil(t, actual)
		})
	}
}

func TestJobPostingReader_ReturnsErrorWhenARepoFails(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	tests := []struct {
		name  string
		given func(ts jobPostingReaderTest)
	}{
		{
			name: "posting",
			given: func(ts jobPostingReaderTest) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "locations",
			given: func(ts jobPostingReaderTest) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(&domain.JobPosting{ID: jobPostingReaderID, PublicID: jobPostingReaderPublicID}, nil).Once()
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "contract options",
			given: func(ts jobPostingReaderTest) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(&domain.JobPosting{ID: jobPostingReaderID, PublicID: jobPostingReaderPublicID}, nil).Once()
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "skills",
			given: func(ts jobPostingReaderTest) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(&domain.JobPosting{ID: jobPostingReaderID, PublicID: jobPostingReaderPublicID}, nil).Once()
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, nil).Once()
				ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, errBoom).Once()
			},
		},
		{
			name: "categories",
			given: func(ts jobPostingReaderTest) {
				ts.jobPostingRepoMock.EXPECT().GetByPublicID(mock.Anything, jobPostingReaderPublicID).
					Return(&domain.JobPosting{ID: jobPostingReaderID, PublicID: jobPostingReaderPublicID}, nil).Once()
				ts.jobPostingLocationRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, nil).Once()
				ts.jobPostingSkillRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, nil).Once()
				ts.jobPostingCategoryRepoMock.EXPECT().GetByJobPostingID(mock.Anything, jobPostingReaderID).
					Return(nil, errBoom).Once()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingReaderTestSetup(t)

			// Given
			tt.given(ts)

			// When
			actual, err := ts.target.Get(t.Context(), jobPostingReaderPublicID)

			// Then
			require.ErrorIs(t, err, errBoom)
			assert.Nil(t, actual)
		})
	}
}
