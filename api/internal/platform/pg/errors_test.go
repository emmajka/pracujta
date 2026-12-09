package pg_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/pg"
)

func isUnavailable(err error) bool {
	u, ok := errors.AsType[interface {
		error
		Unavailable() bool
	}](err)

	return ok && u.Unavailable()
}

func TestWrapError_MarksAFailedConnectionAsUnavailable(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	_, dialErr := pool.Exec(t.Context(), "SELECT 1")
	require.Error(t, dialErr)

	// When
	actual := pg.WrapError(fmt.Errorf("insert: %w", dialErr))

	// Then
	assert.True(t, isUnavailable(actual))
	require.ErrorIs(t, actual, dialErr)
}

func TestWrapError_ReturnsOtherErrorsUnchanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "no error", err: nil},
		{name: "plain error", err: errors.New("boom")},
		{name: "database error", err: &pgconn.PgError{Code: "23505"}},
		{name: "deadline exceeded", err: context.DeadlineExceeded},
		{name: "wrapped database error", err: fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := pg.WrapError(tt.err)

			// Then
			assert.Equal(t, tt.err, actual)
			assert.False(t, isUnavailable(actual))
		})
	}
}
