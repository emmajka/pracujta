package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/shared/validation"
)

func TestNewEmployer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		input        string
		expectedName string
	}{
		{name: "plain name", input: "Acme", expectedName: "Acme"},
		{name: "surrounding whitespace is trimmed", input: " \tAcme\n ", expectedName: "Acme"},
		{name: "inner spaces are kept", input: "Acme   Corp", expectedName: "Acme   Corp"},
		{name: "punctuation is kept", input: "Acme & Co. Ltd", expectedName: "Acme & Co. Ltd"},
		{name: "non-ASCII letters are kept", input: "Ł & Ó", expectedName: "Ł & Ó"},
		{name: "200 runes is the limit", input: strings.Repeat("a", 200), expectedName: strings.Repeat("a", 200)},
		{name: "runes are counted, not bytes", input: strings.Repeat("ł", 200), expectedName: strings.Repeat("ł", 200)},
		{
			name:         "whitespace is trimmed before counting",
			input:        " " + strings.Repeat("a", 200) + " ",
			expectedName: strings.Repeat("a", 200),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := &domain.Employer{ID: "employer-1", PublicID: "abcdefghjk", Name: tt.expectedName}

			// When
			actual, err := domain.NewEmployer("employer-1", "abcdefghjk", tt.input)

			// Then
			require.NoError(t, err)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestNewEmployer_RejectsName(t *testing.T) {
	t.Parallel()

	required := []validation.FieldError{{Field: "name", Code: "required"}}
	tooLong := []validation.FieldError{{Field: "name", Code: "too_long"}}
	invalidCharacters := []validation.FieldError{{Field: "name", Code: "invalid_characters"}}
	tests := []struct {
		name     string
		input    string
		expected []validation.FieldError
	}{
		{name: "empty name is required", input: "", expected: required},
		{name: "spaces only is required", input: "   ", expected: required},
		{name: "tab, newline and no-break space only is required", input: "\t\n\u00a0", expected: required},
		{name: "zero width space only is required", input: "\u200b", expected: required},
		{name: "byte order mark and spaces only is required", input: "\ufeff \u200b", expected: required},
		{name: "201 runes is too long", input: strings.Repeat("a", 201), expected: tooLong},
		{name: "201 multibyte runes is too long", input: strings.Repeat("ł", 201), expected: tooLong},
		{name: "line feed inside", input: "Acme\nCorp", expected: invalidCharacters},
		{name: "carriage return inside", input: "Acme\rCorp", expected: invalidCharacters},
		{name: "tab inside", input: "Acme\tCorp", expected: invalidCharacters},
		{name: "line separator inside", input: "Acme\u2028Corp", expected: invalidCharacters},
		{name: "NUL inside", input: "Acme\x00Corp", expected: invalidCharacters},
		{name: "bell control character inside", input: "Acme\x07Corp", expected: invalidCharacters},
		{name: "delete character inside", input: "Acme\x7fCorp", expected: invalidCharacters},
		{name: "invalid UTF-8 inside", input: "Acme\xffCorp", expected: invalidCharacters},
		{name: "right-to-left override inside", input: "Acme\u202eCorp", expected: invalidCharacters},
		{name: "zero width space inside", input: "Acme\u200bCorp", expected: invalidCharacters},
		{name: "zero width non-joiner inside", input: "Acme\u200cCorp", expected: invalidCharacters},
		{name: "zero width joiner inside", input: "Acme\u200dCorp", expected: invalidCharacters},
		{name: "byte order mark inside", input: "Acme\ufeffCorp", expected: invalidCharacters},
		{name: "soft hyphen inside", input: "Acme\u00adCorp", expected: invalidCharacters},
		{name: "zero width space at the end", input: "Acme\u200b", expected: invalidCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := domain.NewEmployer("employer-1", "abcdefghjk", tt.input)

			// Then
			var invalid *domain.ValidationError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields, "NewEmployer(%q)", tt.input)
			assert.Nil(t, actual)
		})
	}
}
