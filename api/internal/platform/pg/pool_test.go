package pg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/pg"
)

func TestNewPool_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  string
	}{
		{name: "malformed url", url: "postgres://user@127.0.0.1:notaport/db"},
		{name: "server that refuses connections", url: "postgres://user@127.0.0.1:1/db?sslmode=disable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := pg.NewPool(t.Context(), tt.url)

			// Then
			require.Error(t, err)
			assert.Nil(t, actual)
		})
	}
}

func TestNewPool_DoesNotExposeThePasswordInTheError(t *testing.T) {
	t.Parallel()

	//nolint:gosec // A made-up password, to check that it never reaches the error.
	tests := []struct {
		name string
		url  string
	}{
		{name: "malformed url", url: "postgres://user:s3cret@127.0.0.1:notaport/db"},
		{name: "invalid sslmode", url: "postgres://user:s3cret@127.0.0.1:1/db?sslmode=bogus"},
		{name: "server that refuses connections", url: "postgres://user:s3cret@127.0.0.1:1/db?sslmode=disable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			_, err := pg.NewPool(t.Context(), tt.url)

			// Then
			require.Error(t, err)
			// The text is what gets logged, so it is checked here.
			assert.NotContains(t, err.Error(), "s3cret")
		})
	}
}
