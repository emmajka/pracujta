package usecase_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers/internal/app/usecase"
	"pracujta/internal/employers/internal/domain"
	portoutMocks "pracujta/internal/employers/internal/port/out/mocks"
	"pracujta/internal/platform/errs"
)

type getEmployerByIDTest struct {
	employerRepoMock *portoutMocks.EmployerRepo

	target *usecase.GetEmployerByID
}

func newGetEmployerByIDTestSetup(t *testing.T) getEmployerByIDTest {
	t.Helper()

	employerRepoMock := portoutMocks.NewEmployerRepo(t)

	return getEmployerByIDTest{
		employerRepoMock: employerRepoMock,

		target: usecase.NewGetEmployerByID(employerRepoMock),
	}
}

func TestGetEmployerByID_ReturnsEmployer(t *testing.T) {
	t.Parallel()
	ts := newGetEmployerByIDTestSetup(t)

	// Given
	expected := &domain.Employer{
		ID:       "11111111-1111-1111-1111-111111111111",
		PublicID: "abcdefghjk",
		Name:     "Acme",
	}
	ts.employerRepoMock.EXPECT().
		GetByID(t.Context(), domain.EmployerID("11111111-1111-1111-1111-111111111111")).
		Return(expected, nil).Once()

	// When
	actual, err := ts.target.Get(t.Context(), "11111111-1111-1111-1111-111111111111")

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestGetEmployerByID_KeepsRepoErrorInTheChain(t *testing.T) {
	t.Parallel()

	errOther := errors.New("other")
	tests := []struct {
		name        string
		repoErr     error
		expectedErr error
	}{
		{name: "not found", repoErr: domain.ErrEmployerNotFound, expectedErr: domain.ErrEmployerNotFound},
		{name: "unavailable", repoErr: errs.ErrUnavailable, expectedErr: errs.ErrUnavailable},
		{name: "other error", repoErr: errOther, expectedErr: errOther},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newGetEmployerByIDTestSetup(t)

			// Given
			ts.employerRepoMock.EXPECT().
				GetByID(t.Context(), domain.EmployerID("11111111-1111-1111-1111-111111111111")).
				Return(nil, tt.repoErr).Once()

			// When
			actual, err := ts.target.Get(t.Context(), "11111111-1111-1111-1111-111111111111")

			// Then
			require.ErrorIs(t, err, tt.expectedErr)
			assert.Nil(t, actual)
		})
	}
}
