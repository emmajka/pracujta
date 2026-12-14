package domain

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewWorkModels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		values   []string
		expected []WorkModel
	}{
		{name: "nil is absent", values: nil, expected: nil},
		{name: "empty list is absent", values: []string{}, expected: nil},
		{name: "remote", values: []string{"remote"}, expected: []WorkModel{"remote"}},
		{name: "hybrid", values: []string{"hybrid"}, expected: []WorkModel{"hybrid"}},
		{name: "office", values: []string{"office"}, expected: []WorkModel{"office"}},
		{name: "two models", values: []string{"remote", "office"}, expected: []WorkModel{"remote", "office"}},
		{name: "two models the other way round", values: []string{"office", "remote"}, expected: []WorkModel{"office", "remote"}},
		{name: "all three", values: []string{"remote", "hybrid", "office"}, expected: []WorkModel{"remote", "hybrid", "office"}},
		{name: "all three in another order", values: []string{"office", "remote", "hybrid"}, expected: []WorkModel{"office", "remote", "hybrid"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newWorkModels(tt.values)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewWorkModels_Rejects(t *testing.T) {
	t.Parallel()

	unknown := func(field string) FieldError { return FieldError{Field: field, Code: "unknown_value"} }
	duplicate := func(field string) FieldError { return FieldError{Field: field, Code: "duplicate"} }
	tooLong := []FieldError{{Field: "workModels", Code: "too_long"}}
	tests := []struct {
		name     string
		values   []string
		expected []FieldError
	}{
		{name: "empty item", values: []string{""}, expected: []FieldError{unknown("workModels[0]")}},
		{name: "outside the set", values: []string{"onsite"}, expected: []FieldError{unknown("workModels[0]")}},
		{name: "capitals", values: []string{"Remote"}, expected: []FieldError{unknown("workModels[0]")}},
		{name: "leading space", values: []string{" remote"}, expected: []FieldError{unknown("workModels[0]")}},
		{name: "trailing space", values: []string{"office "}, expected: []FieldError{unknown("workModels[0]")}},
		{name: "two values in one item", values: []string{"remote,hybrid"}, expected: []FieldError{unknown("workModels[0]")}},
		{name: "bad item after a good one", values: []string{"remote", "moon"}, expected: []FieldError{unknown("workModels[1]")}},
		{name: "every item bad", values: []string{"a", "b", "c"}, expected: []FieldError{unknown("workModels[0]"), unknown("workModels[1]"), unknown("workModels[2]")}},
		{name: "a repeated unknown value is unknown twice", values: []string{"moon", "moon"}, expected: []FieldError{unknown("workModels[0]"), unknown("workModels[1]")}},
		{name: "repeat", values: []string{"remote", "remote"}, expected: []FieldError{duplicate("workModels[1]")}},
		{name: "repeat that is not next to the first", values: []string{"hybrid", "office", "hybrid"}, expected: []FieldError{duplicate("workModels[2]")}},
		{name: "same value three times", values: []string{"office", "office", "office"}, expected: []FieldError{duplicate("workModels[1]"), duplicate("workModels[2]")}},
		{name: "unknown and repeat are told apart", values: []string{"remote", "moon", "remote"}, expected: []FieldError{unknown("workModels[1]"), duplicate("workModels[2]")}},
		{name: "four items", values: []string{"remote", "hybrid", "office", "remote"}, expected: tooLong},
		{name: "items of a long list are not checked", values: []string{"a", "b", "c", "d"}, expected: tooLong},
		{name: "very long list gives one error", values: slices.Repeat([]string{"remote"}, 10000), expected: tooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			_, problems := newWorkModels(tt.values)

			// Then
			assert.Equal(t, tt.expected, problems)
		})
	}
}
