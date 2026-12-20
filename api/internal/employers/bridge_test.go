package employers_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

func TestBridge_GetByPublicID_KeepsUnavailableInTheErrorChain(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge

	// When
	_, actual := target.GetByPublicID(t.Context(), "aaaaaaaaaa")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}

func TestBridge_GetByID_KeepsUnavailableInTheErrorChain(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge

	// When
	_, actual := target.GetByID(t.Context(), "0190a000-0000-7000-8000-000000000001")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
