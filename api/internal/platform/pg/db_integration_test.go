//go:build integration

package pg_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const dbInsert = "INSERT INTO writes (id) VALUES ($1)"

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, "testdata/migrations"))
}

type dbTest struct {
	pool *pgxpool.Pool

	target *pg.DB
}

func newDBTestSetup(t *testing.T) dbTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return dbTest{
		pool: pool,

		target: pg.NewDB(pool),
	}
}

// dbCount counts the committed rows, from outside any transaction.
func dbCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM writes").Scan(&count))

	return count
}

func TestDB_Executor_RunsOnThePoolOutsideInTx(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// When
	_, err := ts.target.Executor(t.Context()).Exec(t.Context(), dbInsert, 1)

	// Then
	require.NoError(t, err)
	assert.Equal(t, 1, dbCount(t, ts.pool))
}

func TestDB_InTx_CommitsWritesOnlyWhenTheCallbackEnds(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	committedInside := -1

	// When
	actual := ts.target.InTx(t.Context(), func(ctx context.Context) error {
		if _, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1); err != nil {
			return err
		}
		committedInside = dbCount(t, ts.pool)

		return nil
	})

	// Then
	require.NoError(t, actual)
	assert.Zero(t, committedInside)
	assert.Equal(t, 1, dbCount(t, ts.pool))
}

func TestDB_InTx_RollsBackAndReturnsTheCallbackError(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	expected := errors.New("callback failed")

	// When
	actual := ts.target.InTx(t.Context(), func(ctx context.Context) error {
		if _, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1); err != nil {
			return err
		}

		return expected
	})

	// Then
	assert.Equal(t, expected, actual)
	assert.Zero(t, dbCount(t, ts.pool))
}

func TestDB_InTx_RollsBackWhenTheCallbackPanics(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	fn := func(ctx context.Context) error {
		_, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1)
		require.NoError(t, err)
		panic("boom")
	}

	// When
	actual := func() {
		_ = ts.target.InTx(t.Context(), fn)
	}

	// Then
	assert.PanicsWithValue(t, "boom", actual)
	assert.Zero(t, dbCount(t, ts.pool))
	assert.Zero(t, ts.pool.Stat().AcquiredConns())
}

func TestDB_InTx_RollsBackWhenTheContextIsCanceled(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	requestCtx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// When
	actual := ts.target.InTx(requestCtx, func(ctx context.Context) error {
		if _, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1); err != nil {
			return err
		}
		cancel()

		return nil
	})

	// Then
	require.ErrorIs(t, actual, context.Canceled)
	require.NotErrorIs(t, actual, errs.ErrUnavailable)
	assert.Zero(t, dbCount(t, ts.pool))
	var open int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM pg_stat_activity "+
		"WHERE datname = current_database() AND state LIKE 'idle in transaction%'").Scan(&open))
	assert.Zero(t, open)
}

func TestDB_InTx_KeepsTheConnectionWhenTheCallbackFailsAfterACancel(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	requestCtx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var usedInTx int

	// When
	actual := ts.target.InTx(requestCtx, func(ctx context.Context) error {
		if err := ts.target.Executor(ctx).QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&usedInTx); err != nil {
			return err
		}
		cancel()

		return ctx.Err()
	})

	// Then
	require.ErrorIs(t, actual, context.Canceled)
	// A rollback that could not run closes the connection, so the next query
	// would get a new one.
	var usedAfter int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT pg_backend_pid()").Scan(&usedAfter))
	assert.Equal(t, usedInTx, usedAfter)
}

func TestDB_InTx_FailsWhenTheCallbackIgnoresAFailedStatement(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// When
	actual := ts.target.InTx(t.Context(), func(ctx context.Context) error {
		if _, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1); err != nil {
			return err
		}
		_, ignored := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1)
		assert.Error(t, ignored)

		return nil
	})

	// Then
	require.ErrorIs(t, actual, pgx.ErrTxCommitRollback)
	assert.Zero(t, dbCount(t, ts.pool))
}

func TestDB_InTx_RejectsANestedCall(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	ran := false
	var actual error

	// When
	err := ts.target.InTx(t.Context(), func(ctx context.Context) error {
		actual = ts.target.InTx(ctx, func(context.Context) error {
			ran = true

			return nil
		})

		return nil
	})

	// Then
	require.NoError(t, err)
	require.ErrorIs(t, actual, pg.ErrNestedTx)
	assert.False(t, ran)
}

func TestDB_InTx_RunsAgainAfterAnEarlierCall(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	insert := func(id int) func(ctx context.Context) error {
		return func(ctx context.Context) error {
			_, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, id)

			return err
		}
	}
	require.NoError(t, ts.target.InTx(t.Context(), insert(1)))

	// When
	actual := ts.target.InTx(t.Context(), insert(2))

	// Then
	require.NoError(t, actual)
	assert.Equal(t, 2, dbCount(t, ts.pool))
}

func TestDB_InTx_IsNotJoinedByAnotherDB(t *testing.T) {
	t.Parallel()
	ts := newDBTestSetup(t)

	// Given
	other := pg.NewDB(ts.pool)
	seenByOther := -1
	var otherTag pgconn.CommandTag

	// When
	actual := ts.target.InTx(t.Context(), func(ctx context.Context) error {
		if _, err := ts.target.Executor(ctx).Exec(ctx, dbInsert, 1); err != nil {
			return err
		}
		if err := other.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM writes").Scan(&seenByOther); err != nil {
			return err
		}

		return other.InTx(ctx, func(ctx context.Context) error {
			var err error
			otherTag, err = other.Executor(ctx).Exec(ctx, dbInsert, 2)

			return err
		})
	})

	// Then
	require.NoError(t, actual)
	assert.Zero(t, seenByOther)
	assert.Equal(t, int64(1), otherTag.RowsAffected())
}
