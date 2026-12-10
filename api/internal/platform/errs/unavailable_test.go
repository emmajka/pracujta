package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/errs"
)

type unavailableCause struct{ secret string }

func (e *unavailableCause) Error() string { return "cause with " + e.secret }

func TestUnavailable_PrintsOnlyTheReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		reason   string
		expected string
	}{
		{name: "with a reason", reason: "connection refused", expected: "dependency unavailable: connection refused"},
		{name: "without a reason", reason: "", expected: "dependency unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			cause := &unavailableCause{secret: "password"}

			// When
			actual := errs.Unavailable(tt.reason, cause)

			// Then
			assert.Equal(t, tt.expected, actual.Error())
		})
	}
}

func TestUnavailable_KeepsTheSentinelAndTheCauseInTheChain(t *testing.T) {
	t.Parallel()

	// Given
	cause := &unavailableCause{secret: "password"}

	// When
	actual := fmt.Errorf("insert: %w", errs.Unavailable("refused", cause))

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
	require.ErrorIs(t, actual, cause)
	found, ok := errors.AsType[*unavailableCause](actual)
	require.True(t, ok)
	assert.Equal(t, "password", found.secret)
	assert.Equal(t, "insert: dependency unavailable: refused", actual.Error())
}
