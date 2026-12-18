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
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

type categoryRepoTest struct {
	pool *pgxpool.Pool

	target *postgres.CategoryRepo
}

func newCategoryRepoTestSetup(t *testing.T) categoryRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return categoryRepoTest{
		pool: pool,

		target: postgres.NewCategoryRepo(pg.NewDB(pool)),
	}
}

func TestCategoryRepo_GetLeafByCodes_ReturnsLeafFlags(t *testing.T) {
	t.Parallel()
	ts := newCategoryRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES "+
		"('it', NULL), ('backend', 'it'), ('data', 'it'), ('etl', 'data')")
	require.NoError(t, err)
	expected := map[string]bool{"it": false, "backend": true, "data": false, "etl": true}

	// When
	actual, err := ts.target.GetLeafByCodes(t.Context(), []string{"it", "backend", "data", "etl", "nope"})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCategoryRepo_GetLeafByCodes_ReturnsEachCodeOnceWhenAskedTwice(t *testing.T) {
	t.Parallel()
	ts := newCategoryRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code) VALUES ('backend'), ('frontend')")
	require.NoError(t, err)
	expected := map[string]bool{"backend": true}

	// When
	actual, err := ts.target.GetLeafByCodes(t.Context(), []string{"backend", "nope", "backend", "nope"})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestCategoryRepo_GetLeafByCodes_ReturnsNoCodesWhenNoneIsKnown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		codes []string
	}{
		{name: "no codes", codes: nil},
		{name: "only unknown codes", codes: []string{"nope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newCategoryRepoTestSetup(t)

			// Given
			_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code) VALUES ('backend')")
			require.NoError(t, err)

			// When
			actual, err := ts.target.GetLeafByCodes(t.Context(), tt.codes)

			// Then
			require.NoError(t, err)
			assert.Empty(t, actual)
		})
	}
}

func TestCategoryRepo_GetLeafByCodes_ReturnsErrorWhenContextEnds(t *testing.T) {
	t.Parallel()
	ts := newCategoryRepoTestSetup(t)

	// Given
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// When
	_, actual := ts.target.GetLeafByCodes(ctx, []string{"backend"})

	// Then
	require.ErrorIs(t, actual, context.Canceled)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
}

func TestCategoryRepo_SchemaRejectsUnknownParent(t *testing.T) {
	t.Parallel()
	ts := newCategoryRepoTestSetup(t)

	// When
	_, actual := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES ('backend', 'nope')")

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23503", pgErr.Code)
	assert.Equal(t, "categories_parent_code_fkey", pgErr.ConstraintName)
}

func TestCategoryRepo_SchemaRejectsDuplicateCode(t *testing.T) {
	t.Parallel()
	ts := newCategoryRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code) VALUES ('it')")
	require.NoError(t, err)

	// When
	_, actual := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code) VALUES ('it')")

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "categories_pkey", pgErr.ConstraintName)
}
