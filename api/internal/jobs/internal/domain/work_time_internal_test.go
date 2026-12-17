package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

func TestNewWorkTime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       *string
		expected WorkTime
	}{
		{name: "nil is absent", in: nil, expected: ""},
		{name: "full time", in: new("full_time"), expected: "full_time"},
		{name: "part time", in: new("part_time"), expected: "part_time"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newWorkTime(tt.in)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewWorkTime_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "empty string", in: ""},
		{name: "blank", in: "   "},
		{name: "capitals", in: "FULL_TIME"},
		{name: "one capital", in: "Full_time"},
		{name: "leading space", in: " full_time"},
		{name: "trailing space", in: "part_time "},
		{name: "trailing line break", in: "full_time\n"},
		{name: "trailing NUL", in: "full_time\x00"},
		{name: "hyphen", in: "full-time"},
		{name: "space between words", in: "full time"},
		{name: "one word", in: "fulltime"},
		{name: "Cyrillic look-alike letter", in: "p\u0430rt_time"},
		{name: "zero width space inside", in: "full\u200b_time"},
		{name: "both values", in: "full_time,part_time"},
		{name: "a contract type", in: "b2b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := []validation.FieldError{{Field: "workTime", Code: "unknown_value"}}

			// When
			actual, problems := newWorkTime(&tt.in)

			// Then
			assert.Equal(t, expected, problems)
			assert.Empty(t, actual)
		})
	}
}
