package validation_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

func TestCheckCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "lowercase word", in: "go"},
		{name: "one character", in: "a"},
		{name: "digits only", in: "42"},
		{name: "letters and digits", in: "k8s"},
		{name: "groups separated by dashes", in: "apache-spark"},
		{name: "digit groups", in: "9-to-5"},
		{name: "code at the limit", in: strings.Repeat("a", 64)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := validation.CheckCode(tt.in)

			// Then
			assert.Empty(t, actual, "CheckCode(%q)", tt.in)
		})
	}
}

func TestCheckCode_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       string
		expected string
	}{
		{name: "empty code", in: "", expected: "required"},
		{name: "code of 65 letters", in: strings.Repeat("a", 65), expected: "too_long"},
		{name: "code of 65 runes", in: strings.Repeat("ł", 65), expected: "too_long"},
		{name: "length is checked before characters", in: strings.Repeat("a", 64) + "\x00", expected: "too_long"},
		{name: "the length counts runes, not bytes", in: strings.Repeat("ł", 33), expected: "invalid_format"},
		{name: "a NUL byte", in: "go\x00", expected: "invalid_characters"},
		{name: "invalid UTF-8", in: "go\xff", expected: "invalid_characters"},
		{name: "a line break", in: "go\n", expected: "invalid_characters"},
		{name: "a tab", in: "go\t", expected: "invalid_characters"},
		{name: "delete", in: "go\x7f", expected: "invalid_characters"},
		{name: "next line control", in: "go\u0085", expected: "invalid_characters"},
		{name: "uppercase letter", in: "Go", expected: "invalid_format"},
		{name: "plus signs", in: "c++", expected: "invalid_format"},
		{name: "leading dot", in: ".net", expected: "invalid_format"},
		{name: "space inside", in: "java script", expected: "invalid_format"},
		{name: "leading space", in: " go", expected: "invalid_format"},
		{name: "trailing space", in: "go ", expected: "invalid_format"},
		{name: "leading dash", in: "-go", expected: "invalid_format"},
		{name: "trailing dash", in: "go-", expected: "invalid_format"},
		{name: "double dash", in: "a--b", expected: "invalid_format"},
		{name: "a dash only", in: "-", expected: "invalid_format"},
		{name: "a letter outside ASCII", in: "ł", expected: "invalid_format"},
		{name: "a zero width space", in: "go\u200b", expected: "invalid_format"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := validation.CheckCode(tt.in)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}
