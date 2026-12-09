package uuid_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/uuid"
)

func TestGenerator_NewUUID_ReturnsCanonicalVersion7(t *testing.T) {
	t.Parallel()

	// Given
	generator := uuid.NewGenerator()

	// When
	actual, err := generator.NewUUID()

	// Then
	require.NoError(t, err)
	assert.Regexp(t, "^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$", actual)
}

func TestGenerator_NewUUID_ReturnsStrictlyIncreasingUUIDs(t *testing.T) {
	t.Parallel()

	// Given
	generator := uuid.NewGenerator()

	// When
	ids := make([]string, 1000)
	for i := range ids {
		id, err := generator.NewUUID()
		require.NoError(t, err)
		ids[i] = id
	}

	// Then
	for i := 1; i < len(ids); i++ {
		assert.Less(t, ids[i-1], ids[i])
	}
}
