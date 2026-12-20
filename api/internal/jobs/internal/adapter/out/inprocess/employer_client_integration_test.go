//go:build integration

package inprocess_test

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/jobs/internal/adapter/out/inprocess"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

const (
	employerClientFirstID        = "0190a000-0000-7000-8000-000000000001"
	employerClientSecondID       = "0190a000-0000-7000-8000-000000000002"
	employerClientFirstPublicID  = "aaaaaaaaaa"
	employerClientSecondPublicID = "bbbbbbbbbb"
)

// The adapter reads the employers schema, so it migrates that module.
func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, "../../../../../employers/migrations"))
}

type employerClientTest struct {
	pool *pgxpool.Pool

	target *inprocess.EmployerClient
}

func newEmployerClientTestSetup(t *testing.T) employerClientTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge

	return employerClientTest{
		pool: pool,

		target: inprocess.NewEmployerClient(bridge),
	}
}

func employerClientStoreEmployers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(t.Context(), "INSERT INTO employers.employers (id, public_id, name) VALUES "+
		"('"+employerClientFirstID+"', '"+employerClientFirstPublicID+"', 'Ł & Co'), "+
		"('"+employerClientSecondID+"', '"+employerClientSecondPublicID+"', 'Acme')")
	require.NoError(t, err)
}

func TestEmployerClient_GetByPublicID_ReturnsEmployer(t *testing.T) {
	t.Parallel()
	ts := newEmployerClientTestSetup(t)

	// Given
	employerClientStoreEmployers(t, ts.pool)
	expected := domain.Employer{
		ID:       employerClientFirstID,
		PublicID: employerClientFirstPublicID,
		Name:     "Ł & Co",
	}

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), employerClientFirstPublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestEmployerClient_GetByPublicID_ReturnsOwnNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newEmployerClientTestSetup(t)

	// Given
	employerClientStoreEmployers(t, ts.pool)

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), "cccccccccc")

	// Then
	require.ErrorIs(t, err, domain.ErrEmployerNotFound)
	require.NotErrorIs(t, err, employers.ErrNotFound)
	assert.Equal(t, domain.Employer{}, actual)
}

func TestEmployerClient_GetByID_ReturnsEmployer(t *testing.T) {
	t.Parallel()
	ts := newEmployerClientTestSetup(t)

	// Given
	employerClientStoreEmployers(t, ts.pool)
	expected := domain.Employer{
		ID:       employerClientSecondID,
		PublicID: employerClientSecondPublicID,
		Name:     "Acme",
	}

	// When
	actual, err := ts.target.GetByID(t.Context(), employerClientSecondID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestEmployerClient_GetByID_ReturnsOwnNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newEmployerClientTestSetup(t)

	// Given
	employerClientStoreEmployers(t, ts.pool)

	// When
	actual, err := ts.target.GetByID(t.Context(), "0190a000-0000-7000-8000-000000000003")

	// Then
	require.ErrorIs(t, err, domain.ErrEmployerNotFound)
	require.NotErrorIs(t, err, employers.ErrNotFound)
	assert.Equal(t, domain.Employer{}, actual)
}
