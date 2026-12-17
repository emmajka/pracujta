//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

type locationRepoTest struct {
	pool *pgxpool.Pool

	target *postgres.LocationRepo
}

func newLocationRepoTestSetup(t *testing.T) locationRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return locationRepoTest{
		pool: pool,

		target: postgres.NewLocationRepo(pg.NewDB(pool)),
	}
}

func TestLocationRepo_GetTypesByCodes_ReturnsTypesOfKnownCodes(t *testing.T) {
	t.Parallel()
	ts := newLocationRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.locations (code, type)
		VALUES ('gn-9002', 'city'), ('PL', 'country'), ('gn-9001', 'region'), ('EU', 'group')`)
	require.NoError(t, err)
	expected := map[string]location.PlaceType{"gn-9002": "city", "PL": "country"}

	// When
	actual, err := ts.target.GetTypesByCodes(t.Context(), []string{"gn-9002", "PL", "gn-9999"})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestLocationRepo_GetTypesByCodes_ReturnsNoTypesWhenNoCodeIsKnown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		codes []string
	}{
		{name: "no codes", codes: nil},
		{name: "only unknown codes", codes: []string{"gn-9999"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newLocationRepoTestSetup(t)

			// Given
			_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) VALUES ('PL', 'country')")
			require.NoError(t, err)

			// When
			actual, err := ts.target.GetTypesByCodes(t.Context(), tt.codes)

			// Then
			require.NoError(t, err)
			assert.Empty(t, actual)
		})
	}
}

func TestLocationRepo_GetTypesByCodes_ReturnsErrorWhenContextEnds(t *testing.T) {
	t.Parallel()
	ts := newLocationRepoTestSetup(t)

	// Given
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// When
	_, actual := ts.target.GetTypesByCodes(ctx, []string{"PL"})

	// Then
	require.ErrorIs(t, actual, context.Canceled)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
}

func TestLocationRepo_SchemaRejectsUnknownType(t *testing.T) {
	t.Parallel()
	ts := newLocationRepoTestSetup(t)

	// When
	_, actual := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) VALUES ('150', 'continent')")

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23514", pgErr.Code)
}
