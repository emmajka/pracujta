//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers/internal/adapter/out/postgres"
	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/out"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const (
	employerRepoMigrationsDir = "../../../../migrations"

	employerRepoFirstID        = "0190a000-0000-7000-8000-000000000001"
	employerRepoSecondID       = "0190a000-0000-7000-8000-000000000002"
	employerRepoFirstPublicID  = "aaaaaaaaaa"
	employerRepoSecondPublicID = "bbbbbbbbbb"
)

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, employerRepoMigrationsDir))
}

type employerRepoTest struct {
	pool *pgxpool.Pool

	target *postgres.EmployerRepo
}

func newEmployerRepoTestSetup(t *testing.T) employerRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return employerRepoTest{
		pool: pool,

		target: postgres.NewEmployerRepo(pg.NewDB(pool)),
	}
}

func employerRepoEmployer(id, publicID, name string) *domain.Employer {
	return &domain.Employer{
		ID:       domain.EmployerID(id),
		PublicID: domain.EmployerPublicID(publicID),
		Name:     name,
	}
}

func employerRepoCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM employers.employers").Scan(&count))

	return count
}

func TestEmployerRepo_Create_StoresEmployer(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	employer := employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Ł & Co")

	// When
	actual := ts.target.Create(t.Context(), employer)

	// Then
	require.NoError(t, actual)
	var id, publicID, name string
	var createdAt time.Time
	var updatedAt *time.Time
	require.NoError(t, ts.pool.QueryRow(
		t.Context(),
		"SELECT id::text, public_id, name, created_at, updated_at FROM employers.employers",
	).Scan(&id, &publicID, &name, &createdAt, &updatedAt))
	assert.Equal(t, "0190a000-0000-7000-8000-000000000001", id)
	assert.Equal(t, "aaaaaaaaaa", publicID)
	assert.Equal(t, "Ł & Co", name)
	assert.False(t, createdAt.IsZero())
	assert.Nil(t, updatedAt)
	assert.Equal(t, 1, employerRepoCount(t, ts.pool))
}

func TestEmployerRepo_Create_AcceptsEqualNames(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")))
	second := employerRepoEmployer(employerRepoSecondID, employerRepoSecondPublicID, "Acme")

	// When
	actual := ts.target.Create(t.Context(), second)

	// Then
	require.NoError(t, actual)
	var count int
	require.NoError(t, ts.pool.QueryRow(
		t.Context(),
		"SELECT count(*) FROM employers.employers WHERE name = 'Acme'",
	).Scan(&count))
	assert.Equal(t, 2, count)
}

func TestEmployerRepo_Create_ReturnsPublicIDTakenWhenPublicIDExists(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")))
	duplicate := employerRepoEmployer(employerRepoSecondID, employerRepoFirstPublicID, "Other")

	// When
	actual := ts.target.Create(t.Context(), duplicate)

	// Then
	require.ErrorIs(t, actual, out.ErrPublicIDTaken)
	assert.Equal(t, 1, employerRepoCount(t, ts.pool))
}

func TestEmployerRepo_Create_ReturnsPlainErrorWhenIDExists(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")))
	duplicate := employerRepoEmployer(employerRepoFirstID, employerRepoSecondPublicID, "Other")

	// When
	actual := ts.target.Create(t.Context(), duplicate)

	// Then
	require.NotErrorIs(t, actual, out.ErrPublicIDTaken)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "employers_pkey", pgErr.ConstraintName)
	assert.Equal(t, 1, employerRepoCount(t, ts.pool))
}

func TestEmployerRepo_Create_AllowsOnlyOneOfConcurrentEmployersWithTheSamePublicID(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	const attempts = 20
	start := make(chan struct{})
	results := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			<-start
			id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", i)
			results[i] = ts.target.Create(t.Context(), employerRepoEmployer(id, employerRepoFirstPublicID, "Acme"))
		})
	}

	// When
	close(start)
	wg.Wait()

	// Then
	var stored, taken int
	for _, err := range results {
		switch {
		case err == nil:
			stored++
		case errors.Is(err, out.ErrPublicIDTaken):
			taken++
		}
	}
	assert.Equal(t, 1, stored)
	assert.Equal(t, attempts-1, taken)
	assert.Equal(t, 1, employerRepoCount(t, ts.pool))
}

func TestEmployerRepo_Create_StoresNothingWhenContextEnds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		newContext  func(t *testing.T) context.Context
		expectedErr error
	}{
		{
			name: "canceled",
			newContext: func(t *testing.T) context.Context {
				t.Helper()
				ctx, cancel := context.WithCancel(t.Context())
				cancel()

				return ctx
			},
			expectedErr: context.Canceled,
		},
		{
			name: "deadline exceeded",
			newContext: func(t *testing.T) context.Context {
				t.Helper()
				ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
				t.Cleanup(cancel)

				return ctx
			},
			expectedErr: context.DeadlineExceeded,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newEmployerRepoTestSetup(t)

			// Given
			ctx := tt.newContext(t)
			employer := employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")

			// When
			actual := ts.target.Create(ctx, employer)

			// Then
			require.ErrorIs(t, actual, tt.expectedErr)
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			assert.Zero(t, employerRepoCount(t, ts.pool))
		})
	}
}

func TestEmployerRepo_GetByPublicID_ReturnsStoredEmployer(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Ł & Co")))
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoSecondID, employerRepoSecondPublicID, "Other")))
	expected := employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Ł & Co")

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), employerRepoFirstPublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestEmployerRepo_GetByPublicID_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")))

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), employerRepoSecondPublicID)

	// Then
	require.ErrorIs(t, err, domain.ErrEmployerNotFound)
	assert.Nil(t, actual)
}

func TestEmployerRepo_GetByID_ReturnsStoredEmployer(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")))
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoSecondID, employerRepoSecondPublicID, "Ł & Co")))
	expected := employerRepoEmployer(employerRepoSecondID, employerRepoSecondPublicID, "Ł & Co")

	// When
	actual, err := ts.target.GetByID(t.Context(), employerRepoSecondID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestEmployerRepo_GetByID_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newEmployerRepoTestSetup(t)

	// Given
	require.NoError(t, ts.target.Create(t.Context(),
		employerRepoEmployer(employerRepoFirstID, employerRepoFirstPublicID, "Acme")))

	// When
	actual, err := ts.target.GetByID(t.Context(), employerRepoSecondID)

	// Then
	require.ErrorIs(t, err, domain.ErrEmployerNotFound)
	assert.Nil(t, actual)
}
