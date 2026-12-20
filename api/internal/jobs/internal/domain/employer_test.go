package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/shared/validation"
)

func TestNewEmployerPublicID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		expected domain.EmployerPublicID
	}{
		{name: "plain ID", raw: "abcdefghjk", expected: "abcdefghjk"},
		{name: "surrounding whitespace is trimmed", raw: " \tabcdefghjk\n ", expected: "abcdefghjk"},
		{name: "inner characters are kept", raw: "ab-ł_1", expected: "ab-ł_1"},
		{name: "64 runes is the limit", raw: strings.Repeat("ł", 64), expected: domain.EmployerPublicID(strings.Repeat("ł", 64))},
		{
			name:     "whitespace is trimmed before counting",
			raw:      " " + strings.Repeat("a", 64) + " ",
			expected: domain.EmployerPublicID(strings.Repeat("a", 64)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := domain.NewEmployerPublicID(tt.raw)

			// Then
			assert.Equal(t, tt.expected, actual, "NewEmployerPublicID(%q)", tt.raw)
			assert.Empty(t, problems)
		})
	}
}

func TestNewEmployerPublicID_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		expected string
	}{
		{name: "empty is required", raw: "", expected: "required"},
		{name: "spaces only is required", raw: "   ", expected: "required"},
		{name: "zero width space only is required", raw: "\u200b", expected: "required"},
		{name: "65 runes is too long", raw: strings.Repeat("ł", 65), expected: "too_long"},
		{name: "line break inside", raw: "ab\ncd", expected: "invalid_characters"},
		{name: "tab inside", raw: "ab\tcd", expected: "invalid_characters"},
		{name: "NUL", raw: "ab\x00cd", expected: "invalid_characters"},
		{name: "invalid UTF-8", raw: "ab\xffcd", expected: "invalid_characters"},
		{name: "right-to-left override inside", raw: "ab\u202ecd", expected: "invalid_characters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := []validation.FieldError{{Field: "employerId", Code: tt.expected}}

			// When
			actual, problems := domain.NewEmployerPublicID(tt.raw)

			// Then
			assert.Equal(t, expected, problems, "NewEmployerPublicID(%q)", tt.raw)
			assert.Empty(t, actual)
		})
	}
}
