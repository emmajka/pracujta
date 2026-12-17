package pg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/platform/pg"
)

func TestNullIfZero_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    string
		expected *string
	}{
		{name: "empty string is NULL", value: "", expected: nil},
		{name: "text is kept", value: "x", expected: new("x")},
		{name: "space is kept", value: " ", expected: new(" ")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := pg.NullIfZero(tt.value)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNullIfZero_Int(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    int
		expected *int
	}{
		{name: "zero is NULL", value: 0, expected: nil},
		{name: "positive is kept", value: 3, expected: new(3)},
		{name: "negative is kept", value: -1, expected: new(-1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := pg.NullIfZero(tt.value)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}
