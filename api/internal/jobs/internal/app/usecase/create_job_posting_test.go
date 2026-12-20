package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/shared/validation"
)

const (
	createJobPostingValidTitle      = "Go developer"
	createJobPostingValidEmployerID = "emp-1"
)

type createJobPostingTest struct {
	txProviderMock                   *portoutMocks.TxProvider
	jobPostingRepoMock               *portoutMocks.JobPostingRepo
	jobPostingLocationRepoMock       *portoutMocks.JobPostingLocationRepo
	jobPostingContractOptionRepoMock *portoutMocks.JobPostingContractOptionRepo
	jobPostingSkillRepoMock          *portoutMocks.JobPostingSkillRepo
	jobPostingCategoryRepoMock       *portoutMocks.JobPostingCategoryRepo
	locationRepoMock                 *portoutMocks.LocationRepo
	skillRepoMock                    *portoutMocks.SkillRepo
	categoryRepoMock                 *portoutMocks.CategoryRepo
	employerClientMock               *portoutMocks.EmployerClient
	uuidGenMock                      *portoutMocks.UUIDGenerator
	publicIDGenMock                  *portoutMocks.PublicIDGenerator

	target *usecase.CreateJobPosting
}

func newCreateJobPostingTestSetup(t *testing.T) createJobPostingTest {
	t.Helper()

	txProviderMock := portoutMocks.NewTxProvider(t)
	jobPostingRepoMock := portoutMocks.NewJobPostingRepo(t)
	jobPostingLocationRepoMock := portoutMocks.NewJobPostingLocationRepo(t)
	jobPostingContractOptionRepoMock := portoutMocks.NewJobPostingContractOptionRepo(t)
	jobPostingSkillRepoMock := portoutMocks.NewJobPostingSkillRepo(t)
	jobPostingCategoryRepoMock := portoutMocks.NewJobPostingCategoryRepo(t)
	locationRepoMock := portoutMocks.NewLocationRepo(t)
	skillRepoMock := portoutMocks.NewSkillRepo(t)
	categoryRepoMock := portoutMocks.NewCategoryRepo(t)
	employerClientMock := portoutMocks.NewEmployerClient(t)
	uuidGenMock := portoutMocks.NewUUIDGenerator(t)
	publicIDGenMock := portoutMocks.NewPublicIDGenerator(t)

	return createJobPostingTest{
		txProviderMock:                   txProviderMock,
		jobPostingRepoMock:               jobPostingRepoMock,
		jobPostingLocationRepoMock:       jobPostingLocationRepoMock,
		jobPostingContractOptionRepoMock: jobPostingContractOptionRepoMock,
		jobPostingSkillRepoMock:          jobPostingSkillRepoMock,
		jobPostingCategoryRepoMock:       jobPostingCategoryRepoMock,
		locationRepoMock:                 locationRepoMock,
		skillRepoMock:                    skillRepoMock,
		categoryRepoMock:                 categoryRepoMock,
		employerClientMock:               employerClientMock,
		uuidGenMock:                      uuidGenMock,
		publicIDGenMock:                  publicIDGenMock,

		target: usecase.NewCreateJobPosting(
			txProviderMock,
			jobPostingRepoMock,
			jobPostingLocationRepoMock,
			jobPostingContractOptionRepoMock,
			jobPostingSkillRepoMock,
			jobPostingCategoryRepoMock,
			locationRepoMock,
			skillRepoMock,
			categoryRepoMock,
			employerClientMock,
			uuidGenMock,
			publicIDGenMock,
		),
	}
}

func createJobPostingDraft(id, publicID string) *domain.JobPosting {
	return &domain.JobPosting{
		ID:         domain.JobPostingID(id),
		PublicID:   domain.JobPostingPublicID(publicID),
		Title:      createJobPostingValidTitle,
		Status:     "draft",
		EmployerID: "employer-1",
	}
}

func createJobPostingEmployer() domain.Employer {
	return domain.Employer{ID: "employer-1", PublicID: "emp-1", Name: "Acme"}
}

// createJobPostingRunInTx stands in for a transaction that only runs fn.
func createJobPostingRunInTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestCreateJobPosting_SavesDraftWithGeneratedIDs(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            "  Go developer ",
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	expected := createJobPostingDraft("11111111-1111-1111-1111-111111111111", "abcdefghjk")
	ts.uuidGenMock.EXPECT().NewUUID().Return("11111111-1111-1111-1111-111111111111", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("abcdefghjk").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_SavesDraftWithEveryField(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: " emp-1 ",
		Description:      new("First line\nł"),
		Apply:            &domain.ApplyInput{Type: "link", Value: "https://example.com/apply"},
		WorkTime:         new("part_time"),
		Seniority:        new("senior"),
		Locations: []location.Input{
			{Code: "gn-2", WorkModel: "office"},
			{Code: "PL", WorkModel: "remote"},
			{Code: "gn-1", WorkModel: "hybrid"},
		},
	}
	expected := &domain.JobPosting{
		ID:          "u1",
		PublicID:    "p1",
		Title:       createJobPostingValidTitle,
		Status:      "draft",
		EmployerID:  "employer-1",
		Description: "First line\nł",
		Apply:       domain.Apply{Kind: "link", Value: "https://example.com/apply"},
		WorkTime:    "part_time",
		Seniority:   "senior",
		Locations: []location.PostingLocation{
			{Code: "gn-2", WorkModel: "office"},
			{Code: "PL", WorkModel: "remote"},
			{Code: "gn-1", WorkModel: "hybrid"},
		},
	}
	ts.locationRepoMock.EXPECT().GetTypesByCodes(mock.Anything, []string{"gn-2", "PL", "gn-1"}).
		Return(map[string]location.PlaceType{"gn-2": "city", "PL": "country", "gn-1": "city"}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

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
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	taken := fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
	expected := createJobPostingDraft("u3", "p3")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u2", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u3", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p2").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p3").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Times(3)
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, createJobPostingDraft("u1", "p1")).Return(taken).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, createJobPostingDraft("u2", "p2")).Return(taken).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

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
			cmd := in.CreateJobPostingCommand{
				Title:            createJobPostingValidTitle,
				EmployerPublicID: createJobPostingValidEmployerID,
			}
			ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
				Return(createJobPostingEmployer(), nil).Once()
			taken := fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
			ts.uuidGenMock.EXPECT().NewUUID().Return("u", nil).Times(tt.expectedAttempts)
			ts.publicIDGenMock.EXPECT().NewPublicID().Return("p").Times(tt.expectedAttempts)
			ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).
				Times(tt.expectedAttempts)
			if tt.taken > 0 {
				ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(taken).Times(tt.taken)
			}
			if tt.expectedErr == nil {
				ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
				ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
					Return(nil).Once()
				ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
					Return(nil).Once()
				ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
					Return(nil).Once()
				ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
			}

			// When
			_, err := ts.target.Create(t.Context(), cmd)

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
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_ReturnsUUIDGeneratorError(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("", boom).Once()

	// When
	_, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
}

func TestCreateJobPosting_RejectsInvalidTitleWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            "   ",
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	// The use case generates the IDs before it checks the title.
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	_, err := ts.target.Create(t.Context(), cmd)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "title", Code: "required"}}, invalid.Fields)
}

func TestCreateJobPosting_RejectsUnknownLocationWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Locations:        []location.Input{{Code: "gn-9", WorkModel: "office"}},
	}
	ts.locationRepoMock.EXPECT().GetTypesByCodes(mock.Anything, []string{"gn-9"}).
		Return(map[string]location.PlaceType{}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	_, err := ts.target.Create(t.Context(), cmd)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "locations[0].code", Code: "unknown_value"}}, invalid.Fields)
}

func TestCreateJobPosting_LooksUpLocationsOnce(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Locations:        []location.Input{{Code: "PL", WorkModel: "remote"}},
	}
	first := createJobPostingDraft("u1", "p1")
	first.Locations = []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}
	expected := createJobPostingDraft("u2", "p2")
	expected.Locations = []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}
	ts.locationRepoMock.EXPECT().GetTypesByCodes(mock.Anything, []string{"PL"}).
		Return(map[string]location.PlaceType{"PL": "country"}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u2", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p2").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Times(2)
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, first).
		Return(fmt.Errorf("execute: %w", out.ErrPublicIDTaken)).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_ReturnsLookupErrorWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Locations:        []location.Input{{Code: "PL", WorkModel: "remote"}},
	}
	boom := errors.New("boom")
	ts.locationRepoMock.EXPECT().GetTypesByCodes(mock.Anything, []string{"PL"}).Return(nil, boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

type createJobPostingTxKey struct{}

func TestCreateJobPosting_SavesLocationsInTheTransaction(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Locations:        []location.Input{{Code: "PL", WorkModel: "remote"}},
	}
	expected := createJobPostingDraft("u1", "p1")
	expected.Locations = []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}
	inTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(createJobPostingTxKey{}) != nil
	})
	ts.locationRepoMock.EXPECT().GetTypesByCodes(mock.Anything, []string{"PL"}).
		Return(map[string]location.PlaceType{"PL": "country"}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, createJobPostingTxKey{}, true))
		}).Once()
	// The location rows refer to the posting, so it must be saved first.
	savePosting := ts.jobPostingRepoMock.EXPECT().Create(inTx, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(inTx, expected.ID, expected.Locations).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(inTx, expected.ID, expected.ContractOptions).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingSkillRepoMock.EXPECT().Create(inTx, expected.ID, expected.Skills).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_ReturnsLocationSaveError(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_RetriesInANewTransaction(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	var txResults []error
	expected := createJobPostingDraft("u2", "p2")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u2", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p2").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			err := fn(ctx)
			txResults = append(txResults, err)

			return err
		}).Times(2)
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, createJobPostingDraft("u1", "p1")).
		Return(fmt.Errorf("execute: %w", out.ErrPublicIDTaken)).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	_, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	require.Len(t, txResults, 2)
	require.ErrorIs(t, txResults[0], out.ErrPublicIDTaken)
	require.NoError(t, txResults[1])
}

func TestCreateJobPosting_StoresContractOptions(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Locations:        []location.Input{{Code: "PL", WorkModel: "remote"}},
		ContractOptions: []domain.ContractOptionInput{
			{
				Type: "b2b",
				Pay:  &pay.Input{Min: "20000.50", Max: "25000", Currency: "PLN", Period: "month", Basis: "net"},
			},
			{Type: "employment"},
		},
	}
	expected := createJobPostingDraft("u1", "p1")
	expected.Locations = []location.PostingLocation{{Code: "PL", WorkModel: "remote"}}
	expected.ContractOptions = []domain.ContractOption{
		{
			Type: "b2b",
			Pay: &pay.Pay{
				Min:      2000050,
				Max:      2500000,
				Currency: pay.Currency{Code: "PLN", Decimals: 2},
				Period:   "month",
				Basis:    "net",
			},
		},
		{Type: "employment"},
	}
	inTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(createJobPostingTxKey{}) != nil
	})
	ts.locationRepoMock.EXPECT().GetTypesByCodes(mock.Anything, []string{"PL"}).
		Return(map[string]location.PlaceType{"PL": "country"}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, createJobPostingTxKey{}, true))
		}).Once()
	savePosting := ts.jobPostingRepoMock.EXPECT().Create(inTx, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(inTx, expected.ID, expected.Locations).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(inTx, expected.ID, expected.ContractOptions).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingSkillRepoMock.EXPECT().Create(inTx, expected.ID, expected.Skills).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_RollsBackWhenOptionsFail(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	var txResult error
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			txResult = fn(ctx)

			return txResult
		}).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
		Return(boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
	require.ErrorIs(t, txResult, boom)
}

func TestCreateJobPosting_SavesSkills(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Skills:           []string{"go", "java"},
	}
	expected := createJobPostingDraft("u1", "p1")
	expected.Skills = []skill.Code{"go", "java"}
	inTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(createJobPostingTxKey{}) != nil
	})
	ts.skillRepoMock.EXPECT().GetExistingCodes(mock.Anything, []string{"go", "java"}).
		Return(map[string]struct{}{"go": {}, "java": {}}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, createJobPostingTxKey{}, true))
		}).Once()
	// The skill rows refer to the posting, so it must be saved first.
	savePosting := ts.jobPostingRepoMock.EXPECT().Create(inTx, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(inTx, expected.ID, expected.Locations).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(inTx, expected.ID, expected.ContractOptions).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingSkillRepoMock.EXPECT().Create(inTx, expected.ID, []skill.Code{"go", "java"}).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_UnknownSkill(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Skills:           []string{"nope"},
	}
	ts.skillRepoMock.EXPECT().GetExistingCodes(mock.Anything, []string{"nope"}).
		Return(map[string]struct{}{}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "skills[0]", Code: "unknown_value"}}, invalid.Fields)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_SkillsFail_RollsBack(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	var txResult error
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Skills:           []string{"go"},
	}
	ts.skillRepoMock.EXPECT().GetExistingCodes(mock.Anything, []string{"go"}).
		Return(map[string]struct{}{"go": {}}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			txResult = fn(ctx)

			return txResult
		}).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
	require.ErrorIs(t, txResult, boom)
}

func TestCreateJobPosting_LooksUpSkillsOnce(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Skills:           []string{"go"},
	}
	first := createJobPostingDraft("u1", "p1")
	first.Skills = []skill.Code{"go"}
	expected := createJobPostingDraft("u2", "p2")
	expected.Skills = []skill.Code{"go"}
	ts.skillRepoMock.EXPECT().GetExistingCodes(mock.Anything, []string{"go"}).
		Return(map[string]struct{}{"go": {}}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u2", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p2").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Times(2)
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, first).
		Return(fmt.Errorf("execute: %w", out.ErrPublicIDTaken)).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_ReturnsSkillLookupErrorWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Skills:           []string{"go"},
	}
	ts.skillRepoMock.EXPECT().GetExistingCodes(mock.Anything, []string{"go"}).Return(nil, boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_SavesCategories(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Categories:       []string{"backend"},
	}
	expected := createJobPostingDraft("u1", "p1")
	expected.Categories = []category.Code{"backend"}
	inTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(createJobPostingTxKey{}) != nil
	})
	ts.categoryRepoMock.EXPECT().GetLeafByCodes(mock.Anything, []string{"backend"}).
		Return(map[string]bool{"backend": true}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, createJobPostingTxKey{}, true))
		}).Once()
	// The category rows refer to the posting, so it must be saved first.
	savePosting := ts.jobPostingRepoMock.EXPECT().Create(inTx, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(inTx, expected.ID, expected.Locations).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(inTx, expected.ID, expected.ContractOptions).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingSkillRepoMock.EXPECT().Create(inTx, expected.ID, expected.Skills).
		Return(nil).Once().NotBefore(savePosting)
	ts.jobPostingCategoryRepoMock.EXPECT().Create(inTx, expected.ID, []category.Code{"backend"}).
		Return(nil).Once().NotBefore(savePosting)

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_NonLeafCategory(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Categories:       []string{"it"},
	}
	ts.categoryRepoMock.EXPECT().GetLeafByCodes(mock.Anything, []string{"it"}).
		Return(map[string]bool{"it": false}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "categories[0]", Code: "not_allowed"}}, invalid.Fields)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_UnknownCategory(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Categories:       []string{"nope"},
	}
	ts.categoryRepoMock.EXPECT().GetLeafByCodes(mock.Anything, []string{"nope"}).
		Return(map[string]bool{}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "categories[0]", Code: "unknown_value"}}, invalid.Fields)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_CategoriesFail_RollsBack(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	var txResult error
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Categories:       []string{"backend"},
	}
	ts.categoryRepoMock.EXPECT().GetLeafByCodes(mock.Anything, []string{"backend"}).
		Return(map[string]bool{"backend": true}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			txResult = fn(ctx)

			return txResult
		}).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
	require.ErrorIs(t, txResult, boom)
}

func TestCreateJobPosting_LooksUpCategoriesOnce(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Categories:       []string{"backend"},
	}
	first := createJobPostingDraft("u1", "p1")
	first.Categories = []category.Code{"backend"}
	expected := createJobPostingDraft("u2", "p2")
	expected.Categories = []category.Code{"backend"}
	ts.categoryRepoMock.EXPECT().GetLeafByCodes(mock.Anything, []string{"backend"}).
		Return(map[string]bool{"backend": true}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u2", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p2").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Times(2)
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, first).
		Return(fmt.Errorf("execute: %w", out.ErrPublicIDTaken)).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).
		Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_ReturnsCategoryLookupErrorWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	boom := errors.New("boom")
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
		Categories:       []string{"backend"},
	}
	ts.categoryRepoMock.EXPECT().GetLeafByCodes(mock.Anything, []string{"backend"}).Return(nil, boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_StoresEmployerUUID(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{Title: createJobPostingValidTitle, EmployerPublicID: " \temp-9\n "}
	expected := createJobPostingDraft("u1", "p1")
	expected.EmployerID = "0190a000-0000-7000-8000-000000000009"
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-9")).
		Return(domain.Employer{ID: expected.EmployerID, PublicID: "emp-9", Name: "Beta"}, nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(createJobPostingRunInTx).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCreateJobPosting_UnknownEmployer(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{Title: createJobPostingValidTitle, EmployerPublicID: "emp-9"}
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-9")).
		Return(domain.Employer{}, domain.ErrEmployerNotFound).Once()
	// The use case generates the IDs before it checks the fields.
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []validation.FieldError{{Field: "employerId", Code: "unknown_value"}}, invalid.Fields)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_ReturnsEmployerLookupErrorWithoutSaving(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	boom := errors.New("boom")
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("emp-1")).
		Return(domain.Employer{}, boom).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.ErrorIs(t, err, boom)
	var invalid *validation.Error
	assert.NotErrorAs(t, err, &invalid)
	assert.Nil(t, actual)
}

func TestCreateJobPosting_SkipsLookupForInvalidEmployerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		employerPublicID string
		expected         []validation.FieldError
	}{
		{
			name:             "control character",
			employerPublicID: "emp\x001",
			expected:         []validation.FieldError{{Field: "employerId", Code: "invalid_characters"}},
		},
		{
			name:             "blank",
			employerPublicID: "  ",
			expected:         []validation.FieldError{{Field: "employerId", Code: "required"}},
		},
		{
			name:             "65 runes",
			employerPublicID: strings.Repeat("ł", 65),
			expected:         []validation.FieldError{{Field: "employerId", Code: "too_long"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newCreateJobPostingTestSetup(t)

			// Given
			cmd := in.CreateJobPostingCommand{Title: createJobPostingValidTitle, EmployerPublicID: tt.employerPublicID}
			// The use case generates the IDs before it checks the fields.
			ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
			ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

			// When
			actual, err := ts.target.Create(t.Context(), cmd)

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestCreateJobPosting_LooksUpEmployerOutsideTransaction(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingTestSetup(t)

	// Given
	cmd := in.CreateJobPostingCommand{
		Title:            createJobPostingValidTitle,
		EmployerPublicID: createJobPostingValidEmployerID,
	}
	expected := createJobPostingDraft("u1", "p1")
	outsideTx := mock.MatchedBy(func(ctx context.Context) bool {
		return ctx.Value(createJobPostingTxKey{}) == nil
	})
	ts.employerClientMock.EXPECT().GetByPublicID(outsideTx, domain.EmployerPublicID("emp-1")).
		Return(createJobPostingEmployer(), nil).Once()
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.txProviderMock.EXPECT().InTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, createJobPostingTxKey{}, true))
		}).Once()
	ts.jobPostingRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()
	ts.jobPostingLocationRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Locations).Return(nil).Once()
	ts.jobPostingContractOptionRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.ContractOptions).
		Return(nil).Once()
	ts.jobPostingSkillRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Skills).Return(nil).Once()
	ts.jobPostingCategoryRepoMock.EXPECT().Create(mock.Anything, expected.ID, expected.Categories).Return(nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), cmd)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}
