package usecase_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers/internal/app/usecase"
	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	"pracujta/internal/employers/internal/port/out"
	portoutMocks "pracujta/internal/employers/internal/port/out/mocks"
	"pracujta/internal/shared/validation"
)

const registerEmployerValidName = "Acme"

type registerEmployerTest struct {
	employerRepoMock *portoutMocks.EmployerRepo
	uuidGenMock      *portoutMocks.UUIDGenerator
	publicIDGenMock  *portoutMocks.PublicIDGenerator

	target *usecase.RegisterEmployer
}

func newRegisterEmployerTestSetup(t *testing.T) registerEmployerTest {
	t.Helper()

	employerRepoMock := portoutMocks.NewEmployerRepo(t)
	uuidGenMock := portoutMocks.NewUUIDGenerator(t)
	publicIDGenMock := portoutMocks.NewPublicIDGenerator(t)

	return registerEmployerTest{
		employerRepoMock: employerRepoMock,
		uuidGenMock:      uuidGenMock,
		publicIDGenMock:  publicIDGenMock,

		target: usecase.NewRegisterEmployer(employerRepoMock, uuidGenMock, publicIDGenMock),
	}
}

func registerEmployerEmployer(id, publicID string) *domain.Employer {
	return &domain.Employer{
		ID:       domain.EmployerID(id),
		PublicID: domain.EmployerPublicID(publicID),
		Name:     registerEmployerValidName,
	}
}

func TestRegisterEmployer_SavesEmployer(t *testing.T) {
	t.Parallel()
	ts := newRegisterEmployerTestSetup(t)

	// Given
	expected := &domain.Employer{
		ID:       "11111111-1111-1111-1111-111111111111",
		PublicID: "abcdefghjk",
		Name:     "Acme",
	}
	ts.uuidGenMock.EXPECT().NewUUID().Return("11111111-1111-1111-1111-111111111111", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("abcdefghjk").Once()
	ts.employerRepoMock.EXPECT().Create(mock.Anything, expected).Return(nil).Once()

	// When
	actual, err := ts.target.Register(t.Context(), in.RegisterEmployerCommand{Name: "  Acme "})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestRegisterEmployer_RetriesTakenPublicID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		taken            int
		expectedAttempts int
		expectedErr      error
	}{
		{name: "free on the first attempt", taken: 0, expectedAttempts: 1},
		{name: "free on the third attempt", taken: 2, expectedAttempts: 3},
		{name: "free on the last attempt", taken: 4, expectedAttempts: 5},
		{name: "taken on every attempt", taken: 5, expectedAttempts: 5, expectedErr: out.ErrPublicIDTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newRegisterEmployerTestSetup(t)

			// Given
			taken := fmt.Errorf("execute: %w", out.ErrPublicIDTaken)
			var expected *domain.Employer
			for attempt := 1; attempt <= tt.expectedAttempts; attempt++ {
				id := fmt.Sprintf("u%d", attempt)
				publicID := fmt.Sprintf("p%d", attempt)
				employer := registerEmployerEmployer(id, publicID)
				result := taken
				if attempt > tt.taken {
					result = nil
					expected = employer
				}
				ts.uuidGenMock.EXPECT().NewUUID().Return(id, nil).Once()
				ts.publicIDGenMock.EXPECT().NewPublicID().Return(publicID).Once()
				ts.employerRepoMock.EXPECT().Create(mock.Anything, employer).Return(result).Once()
			}

			// When
			actual, err := ts.target.Register(t.Context(), in.RegisterEmployerCommand{Name: registerEmployerValidName})

			// Then
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, actual)

				return
			}
			require.NoError(t, err)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestRegisterEmployer_DoesNotRetryOtherErrors(t *testing.T) {
	t.Parallel()
	ts := newRegisterEmployerTestSetup(t)

	// Given
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()
	ts.employerRepoMock.EXPECT().Create(mock.Anything, mock.Anything).Return(boom).Once()

	// When
	actual, err := ts.target.Register(t.Context(), in.RegisterEmployerCommand{Name: registerEmployerValidName})

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

func TestRegisterEmployer_ReturnsUUIDGeneratorError(t *testing.T) {
	t.Parallel()
	ts := newRegisterEmployerTestSetup(t)

	// Given
	boom := errors.New("boom")
	ts.uuidGenMock.EXPECT().NewUUID().Return("", boom).Once()

	// When
	actual, err := ts.target.Register(t.Context(), in.RegisterEmployerCommand{Name: registerEmployerValidName})

	// Then
	require.ErrorIs(t, err, boom)
	assert.Nil(t, actual)
}

func TestRegisterEmployer_DoesNotSaveInvalidName(t *testing.T) {
	t.Parallel()
	ts := newRegisterEmployerTestSetup(t)

	// Given
	expected := []validation.FieldError{{Field: "name", Code: "required"}}
	ts.uuidGenMock.EXPECT().NewUUID().Return("u1", nil).Once()
	ts.publicIDGenMock.EXPECT().NewPublicID().Return("p1").Once()

	// When
	actual, err := ts.target.Register(t.Context(), in.RegisterEmployerCommand{Name: "   "})

	// Then
	var invalid *domain.ValidationError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, expected, invalid.Fields)
	assert.Nil(t, actual)
}
