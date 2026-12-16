package domain_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain"
)

func TestLocationCodes(t *testing.T) {
	t.Parallel()

	inputs := func(codes ...string) []domain.LocationInput {
		in := make([]domain.LocationInput, len(codes))
		for i, code := range codes {
			in[i] = domain.LocationInput{Code: code, WorkModel: "office"}
		}

		return in
	}
	eighty := make([]string, 80)
	for i := range eighty {
		eighty[i] = fmt.Sprintf("c%d", i)
	}
	tests := []struct {
		name     string
		in       []domain.LocationInput
		expected []string
	}{
		{name: "nil gives none", in: nil, expected: nil},
		{name: "empty list gives none", in: []domain.LocationInput{}, expected: nil},
		{name: "codes keep their order", in: inputs("gn-2", "PL", "gn-1"), expected: []string{"gn-2", "PL", "gn-1"}},
		{name: "a repeated code comes once", in: inputs("gn-1", "PL", "gn-1"), expected: []string{"gn-1", "PL"}},
		{name: "a code that no place has is still returned", in: inputs("gn-404"), expected: []string{"gn-404"}},
		{
			name:     "malformed codes are left out",
			in:       inputs("", strings.Repeat("a", 33), "gn\x001", "gn\xff", "gn\n1", "PL"),
			expected: []string{"PL"},
		},
		{
			name:     "32 runes is the limit, not 32 bytes",
			in:       inputs(strings.Repeat("ł", 32), strings.Repeat("ł", 33)),
			expected: []string{strings.Repeat("ł", 32)},
		},
		{name: "80 rows is the limit", in: inputs(eighty...), expected: eighty},
		{name: "81 rows give none", in: inputs(append(eighty, "gn-1")...), expected: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := domain.LocationCodes(tt.in)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}
