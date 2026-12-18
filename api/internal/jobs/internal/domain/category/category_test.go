package category_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/validation"
)

func TestNew_AcceptsLeafOrNone(t *testing.T) {
	t.Parallel()

	sixtyFour := strings.Repeat("a", 64)
	tests := []struct {
		name     string
		in       []string
		known    map[string]bool
		expected []category.Code
	}{
		{name: "nil list passes", in: nil, known: nil, expected: nil},
		{name: "empty list passes", in: []string{}, known: nil, expected: nil},
		{name: "one leaf", in: []string{"backend"}, known: map[string]bool{"backend": true}, expected: []category.Code{"backend"}},
		{name: "dashes and digits", in: []string{"it-other2"}, known: map[string]bool{"it-other2": true}, expected: []category.Code{"it-other2"}},
		{name: "64 characters is the limit", in: []string{sixtyFour}, known: map[string]bool{sixtyFour: true}, expected: []category.Code{category.Code(sixtyFour)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := category.New(tt.in, tt.known)

			// Then
			assert.Equal(t, tt.expected, actual)
			assert.Empty(t, problems)
		})
	}
}

func TestNew_RejectsBadCode(t *testing.T) {
	t.Parallel()

	rejected := func(code string) []validation.FieldError {
		return []validation.FieldError{{Field: "categories[0]", Code: code}}
	}
	tests := []struct {
		name     string
		in       string
		expected []validation.FieldError
	}{
		{name: "empty code", in: "", expected: rejected("required")},
		{name: "code of 65 letters", in: strings.Repeat("a", 65), expected: rejected("too_long")},
		{name: "code of 65 runes", in: strings.Repeat("ł", 65), expected: rejected("too_long")},
		{name: "the length counts runes, not bytes", in: strings.Repeat("ł", 33), expected: rejected("invalid_format")},
		{name: "uppercase letter", in: "Backend", expected: rejected("invalid_format")},
		{name: "plus signs", in: "c++", expected: rejected("invalid_format")},
		{name: "leading dot", in: ".net", expected: rejected("invalid_format")},
		{name: "space inside", in: "back end", expected: rejected("invalid_format")},
		{name: "leading space", in: " backend", expected: rejected("invalid_format")},
		{name: "trailing space", in: "backend ", expected: rejected("invalid_format")},
		{name: "leading dash", in: "-backend", expected: rejected("invalid_format")},
		{name: "trailing dash", in: "backend-", expected: rejected("invalid_format")},
		{name: "double dash", in: "it--other", expected: rejected("invalid_format")},
		{name: "a letter outside ASCII", in: "ł", expected: rejected("invalid_format")},
		{name: "a NUL byte", in: "backend\x00", expected: rejected("invalid_characters")},
		{name: "invalid UTF-8", in: "backend\xff", expected: rejected("invalid_characters")},
		{name: "a line break", in: "backend\n", expected: rejected("invalid_characters")},
		{name: "a tab", in: "backend\t", expected: rejected("invalid_characters")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := category.New([]string{tt.in}, map[string]bool{"backend": true})

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, tt.expected, problems)
		})
	}
}

func TestNew_RejectsTooMany(t *testing.T) {
	t.Parallel()

	known := map[string]bool{"backend": true, "frontend": true}
	tests := []struct {
		name string
		in   []string
	}{
		{name: "two different leaves", in: []string{"backend", "frontend"}},
		{name: "the same code twice is too long, not a duplicate", in: []string{"backend", "backend"}},
		{name: "a malformed code gives only the list error", in: []string{"backend", "Frontend"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := []validation.FieldError{{Field: "categories", Code: "too_long"}}

			// When
			actual, problems := category.New(tt.in, known)

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, expected, problems)
		})
	}
}

func TestNew_RejectsUnknown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		known map[string]bool
	}{
		{name: "a code outside the known set", known: map[string]bool{"frontend": true}},
		{name: "no known codes at all", known: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := []validation.FieldError{{Field: "categories[0]", Code: "unknown_value"}}

			// When
			actual, problems := category.New([]string{"backend"}, tt.known)

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, expected, problems)
		})
	}
}

func TestNew_RejectsNonLeaf(t *testing.T) {
	t.Parallel()

	// Given
	known := map[string]bool{"it": false, "backend": true}
	expected := []validation.FieldError{{Field: "categories[0]", Code: "not_allowed"}}

	// When
	actual, problems := category.New([]string{"it"}, known)

	// Then
	assert.Nil(t, actual)
	assert.Equal(t, expected, problems)
}

func TestCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       []string
		expected []string
	}{
		{name: "nil gives none", in: nil, expected: nil},
		{name: "empty list gives none", in: []string{}, expected: nil},
		{name: "a well-formed code", in: []string{"backend"}, expected: []string{"backend"}},
		{name: "a code that no category has is still returned", in: []string{"nope"}, expected: []string{"nope"}},
		{name: "a malformed code is left out", in: []string{"Backend"}, expected: nil},
		{name: "two codes give none", in: []string{"backend", "frontend"}, expected: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := category.Codes(tt.in)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}
