package publicid_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/platform/publicid"
)

func TestGenerator_ReturnsTenCharactersOfTheAlphabet(t *testing.T) {
	t.Parallel()

	// Given
	generator := publicid.NewGenerator()

	// When
	ids := make([]string, 1000)
	for i := range ids {
		ids[i] = generator.NewPublicID()
	}

	// Then
	for _, id := range ids {
		assert.Regexp(t, "^[0-9a-hjkmnp-tv-z]{10}$", id)
	}
}

func TestGenerator_UsesEveryCharacterOfTheAlphabet(t *testing.T) {
	t.Parallel()

	// Given
	generator := publicid.NewGenerator()

	// When
	seen := map[rune]bool{}
	for range 10_000 {
		for _, c := range generator.NewPublicID() {
			seen[c] = true
		}
	}

	// Then
	actual := string(slices.Sorted(maps.Keys(seen)))
	assert.Equal(t, "0123456789abcdefghjkmnpqrstvwxyz", actual)
}

func TestGenerator_ReturnsDistinctIDs(t *testing.T) {
	t.Parallel()

	// Given
	generator := publicid.NewGenerator()

	// When
	distinct := map[string]struct{}{}
	for range 1000 {
		distinct[generator.NewPublicID()] = struct{}{}
	}

	// Then
	assert.Len(t, distinct, 1000)
}
