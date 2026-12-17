package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/validation"
)

func TestNewContractOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       []ContractOptionInput
		expected []ContractOption
	}{
		{name: "nil is absent", in: nil, expected: nil},
		{name: "an empty list is absent", in: []ContractOptionInput{}, expected: nil},
		{
			name:     "options keep the order given",
			in:       []ContractOptionInput{{Type: "employment"}, {Type: "b2b"}},
			expected: []ContractOption{{Type: "employment"}, {Type: "b2b"}},
		},
		{
			name: "every contract type is known",
			in: []ContractOptionInput{
				{Type: "internship"}, {Type: "b2b"}, {Type: "specific_task"}, {Type: "employment"}, {Type: "mandate"},
			},
			expected: []ContractOption{
				{Type: "internship"}, {Type: "b2b"}, {Type: "specific_task"}, {Type: "employment"}, {Type: "mandate"},
			},
		},
		{
			name: "pay stays with its own option",
			in: []ContractOptionInput{
				{Type: "employment"},
				{Type: "b2b", Pay: &pay.Input{Min: "1.50", Max: "2", Currency: "EUR", Period: "hour", Basis: "net"}},
			},
			expected: []ContractOption{
				{Type: "employment"},
				{Type: "b2b", Pay: &pay.Pay{
					Min: 150, Max: 200, Currency: pay.Currency{Code: "EUR", Decimals: 2}, Period: "hour", Basis: "net",
				}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newContractOptions(tt.in)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewContractOptions_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       []ContractOptionInput
		expected []validation.FieldError
	}{
		{
			name: "more options than contract types",
			in: []ContractOptionInput{
				{Type: "b2b"}, {Type: "employment"}, {Type: "mandate"}, {Type: "specific_task"}, {Type: "internship"}, {Type: "b2b"},
			},
			expected: []validation.FieldError{{Field: "contractOptions", Code: "too_long"}},
		},
		{
			name:     "missing type",
			in:       []ContractOptionInput{{Type: ""}},
			expected: []validation.FieldError{{Field: "contractOptions[0].type", Code: "required"}},
		},
		{
			name:     "unknown type",
			in:       []ContractOptionInput{{Type: "freelance"}},
			expected: []validation.FieldError{{Field: "contractOptions[0].type", Code: "unknown_value"}},
		},
		{
			name:     "type in capitals",
			in:       []ContractOptionInput{{Type: "B2B"}},
			expected: []validation.FieldError{{Field: "contractOptions[0].type", Code: "unknown_value"}},
		},
		{
			name:     "repeated type is reported on the repeat",
			in:       []ContractOptionInput{{Type: "b2b"}, {Type: "employment"}, {Type: "b2b"}},
			expected: []validation.FieldError{{Field: "contractOptions[2].type", Code: "duplicate"}},
		},
		{
			name: "a type three times is reported on each repeat",
			in:   []ContractOptionInput{{Type: "b2b"}, {Type: "b2b"}, {Type: "b2b"}},
			expected: []validation.FieldError{
				{Field: "contractOptions[1].type", Code: "duplicate"},
				{Field: "contractOptions[2].type", Code: "duplicate"},
			},
		},
		{
			name: "an unknown type twice is unknown both times",
			in:   []ContractOptionInput{{Type: "freelance"}, {Type: "freelance"}},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].type", Code: "unknown_value"},
				{Field: "contractOptions[1].type", Code: "unknown_value"},
			},
		},
		{
			name: "a missing type twice is missing both times",
			in:   []ContractOptionInput{{Type: ""}, {Type: ""}},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].type", Code: "required"},
				{Field: "contractOptions[1].type", Code: "required"},
			},
		},
		{
			name: "a repeated type with different pay",
			in: []ContractOptionInput{
				{Type: "employment", Pay: &pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month", Basis: "gross"}},
				{Type: "employment"},
			},
			expected: []validation.FieldError{{Field: "contractOptions[1].type", Code: "duplicate"}},
		},
		{
			name: "pay errors name the option's own index",
			in: []ContractOptionInput{
				{Type: "employment", Pay: &pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month", Basis: "gross"}},
				{Type: "b2b", Pay: &pay.Input{Min: "0", Max: "2", Currency: "PLN", Period: "month", Basis: "net"}},
			},
			expected: []validation.FieldError{{Field: "contractOptions[1].pay.min", Code: "out_of_range"}},
		},
		{
			name: "a bad type and a bad pay are both reported",
			in: []ContractOptionInput{
				{Type: "freelance", Pay: &pay.Input{Min: "0", Max: "2", Currency: "PLN", Period: "month", Basis: "net"}},
			},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].type", Code: "unknown_value"},
				{Field: "contractOptions[0].pay.min", Code: "out_of_range"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newContractOptions(tt.in)

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Nil(t, actual)
		})
	}
}
