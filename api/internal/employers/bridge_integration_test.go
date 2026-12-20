//go:build integration

package employers_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

const (
	bridgeFirstID        = "0190a000-0000-7000-8000-000000000001"
	bridgeSecondID       = "0190a000-0000-7000-8000-000000000002"
	bridgeFirstPublicID  = "aaaaaaaaaa"
	bridgeSecondPublicID = "bbbbbbbbbb"
)

type bridgeTest struct {
	pool *pgxpool.Pool

	target *employers.Bridge
}

func newBridgeTestSetup(t *testing.T) bridgeTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return bridgeTest{
		pool: pool,

		target: employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge,
	}
}

func bridgeStoreEmployers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(t.Context(), "INSERT INTO employers.employers (id, public_id, name) VALUES "+
		"('"+bridgeFirstID+"', '"+bridgeFirstPublicID+"', 'Ł & Co'), "+
		"('"+bridgeSecondID+"', '"+bridgeSecondPublicID+"', 'Acme')")
	require.NoError(t, err)
}

func TestBridge_GetByPublicID_ReturnsEmployer(t *testing.T) {
	t.Parallel()
	ts := newBridgeTestSetup(t)

	// Given
	bridgeStoreEmployers(t, ts.pool)
	expected := employers.Employer{ID: bridgeFirstID, PublicID: bridgeFirstPublicID, Name: "Ł & Co"}

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), bridgeFirstPublicID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestBridge_GetByPublicID_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newBridgeTestSetup(t)

	// Given
	bridgeStoreEmployers(t, ts.pool)

	// When
	actual, err := ts.target.GetByPublicID(t.Context(), "zzzzzzzzzz")

	// Then
	require.ErrorIs(t, err, employers.ErrNotFound)
	assert.Equal(t, employers.Employer{}, actual)
}

func TestBridge_GetByID_ReturnsEmployer(t *testing.T) {
	t.Parallel()
	ts := newBridgeTestSetup(t)

	// Given
	bridgeStoreEmployers(t, ts.pool)
	expected := employers.Employer{ID: bridgeSecondID, PublicID: bridgeSecondPublicID, Name: "Acme"}

	// When
	actual, err := ts.target.GetByID(t.Context(), bridgeSecondID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestBridge_GetByID_ReturnsNotFoundForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newBridgeTestSetup(t)

	// Given
	bridgeStoreEmployers(t, ts.pool)

	// When
	actual, err := ts.target.GetByID(t.Context(), "0190a000-0000-7000-8000-0000000000ff")

	// Then
	require.ErrorIs(t, err, employers.ErrNotFound)
	assert.Equal(t, employers.Employer{}, actual)
}
