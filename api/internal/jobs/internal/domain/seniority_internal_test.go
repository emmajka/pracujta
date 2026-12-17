package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

func TestNewSeniority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       *string
		expected Seniority
	}{
		{name: "nil is absent", in: nil, expected: ""},
		{name: "intern", in: new("intern"), expected: "intern"},
		{name: "junior", in: new("junior"), expected: "junior"},
		{name: "mid", in: new("mid"), expected: "mid"},
		{name: "senior", in: new("senior"), expected: "senior"},
		{name: "lead", in: new("lead"), expected: "lead"},
		{name: "manager", in: new("manager"), expected: "manager"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newSeniority(tt.in)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewSeniority_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "empty string", in: ""},
		{name: "blank", in: "   "},
		{name: "capitals", in: "SENIOR"},
		{name: "one capital", in: "Senior"},
		{name: "leading space", in: " senior"},
		{name: "trailing space", in: "junior "},
		{name: "trailing line break", in: "mid\n"},
		{name: "unknown level", in: "principal"},
		{name: "another name for mid", in: "regular"},
		{name: "two levels", in: "mid,senior"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := []validation.FieldError{{Field: "seniority", Code: "unknown_value"}}

			// When
			actual, problems := newSeniority(&tt.in)

			// Then
			assert.Equal(t, expected, problems)
			assert.Empty(t, actual)
		})
	}
}
