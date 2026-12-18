//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

type skillRepoTest struct {
	pool *pgxpool.Pool

	target *postgres.SkillRepo
}

func newSkillRepoTestSetup(t *testing.T) skillRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return skillRepoTest{
		pool: pool,

		target: postgres.NewSkillRepo(pg.NewDB(pool)),
	}
}

func TestSkillRepo_GetExistingCodes_ReturnsKnownCodes(t *testing.T) {
	t.Parallel()
	ts := newSkillRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('java'), ('go'), ('k8s')")
	require.NoError(t, err)
	expected := map[string]struct{}{"java": {}, "go": {}}

	// When
	actual, err := ts.target.GetExistingCodes(t.Context(), []string{"java", "go", "nope"})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestSkillRepo_GetExistingCodes_ReturnsEachCodeOnceWhenAskedTwice(t *testing.T) {
	t.Parallel()
	ts := newSkillRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('java'), ('go')")
	require.NoError(t, err)
	expected := map[string]struct{}{"java": {}}

	// When
	actual, err := ts.target.GetExistingCodes(t.Context(), []string{"java", "nope", "java", "nope"})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestSkillRepo_GetExistingCodes_ReturnsNoCodesWhenNoneIsKnown(t *testing.T) {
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
			ts := newSkillRepoTestSetup(t)

			// Given
			_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('java')")
			require.NoError(t, err)

			// When
			actual, err := ts.target.GetExistingCodes(t.Context(), tt.codes)

			// Then
			require.NoError(t, err)
			assert.Empty(t, actual)
		})
	}
}

func TestSkillRepo_GetExistingCodes_ReturnsErrorWhenContextEnds(t *testing.T) {
	t.Parallel()
	ts := newSkillRepoTestSetup(t)

	// Given
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// When
	_, actual := ts.target.GetExistingCodes(ctx, []string{"java"})

	// Then
	require.ErrorIs(t, actual, context.Canceled)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
}
