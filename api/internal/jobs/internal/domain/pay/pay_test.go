package pay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/validation"
)

// payTestInput is a complete pay input, so a case sets only what it varies.
func payTestInput(lower, upper string) pay.Input {
	return pay.Input{Min: lower, Max: upper, Currency: "PLN", Period: "month", Basis: "gross"}
}

func TestNewPay(t *testing.T) {
	t.Parallel()

	pln := pay.Currency{Code: "PLN", Decimals: 2}
	tests := []struct {
		name     string
		in       pay.Input
		expected pay.Pay
	}{
		{
			name:     "a range",
			in:       payTestInput("20000.50", "25000"),
			expected: pay.Pay{Min: 2000050, Max: 2500000, Currency: pln, Period: "month", Basis: "gross"},
		},
		{
			name:     "equal minimum and maximum",
			in:       payTestInput("20000", "20000"),
			expected: pay.Pay{Min: 2000000, Max: 2000000, Currency: pln, Period: "month", Basis: "gross"},
		},
		{
			name:     "maximum one cent above the minimum",
			in:       payTestInput("100.00", "100.01"),
			expected: pay.Pay{Min: 10000, Max: 10001, Currency: pln, Period: "month", Basis: "gross"},
		},
		{
			name:     "period hour",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "hour", Basis: "gross"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pln, Period: "hour", Basis: "gross"},
		},
		{
			name:     "period day",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "day", Basis: "gross"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pln, Period: "day", Basis: "gross"},
		},
		{
			name:     "period week",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "week", Basis: "gross"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pln, Period: "week", Basis: "gross"},
		},
		{
			name:     "period year",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "year", Basis: "gross"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pln, Period: "year", Basis: "gross"},
		},
		{
			name:     "basis net",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month", Basis: "net"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pln, Period: "month", Basis: "net"},
		},
		{
			name:     "currency EUR",
			in:       pay.Input{Min: "1", Max: "2", Currency: "EUR", Period: "month", Basis: "net"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pay.Currency{Code: "EUR", Decimals: 2}, Period: "month", Basis: "net"},
		},
		{
			name:     "currency USD",
			in:       pay.Input{Min: "1", Max: "2", Currency: "USD", Period: "month", Basis: "net"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pay.Currency{Code: "USD", Decimals: 2}, Period: "month", Basis: "net"},
		},
		{
			name:     "currency GBP",
			in:       pay.Input{Min: "1", Max: "2", Currency: "GBP", Period: "month", Basis: "net"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pay.Currency{Code: "GBP", Decimals: 2}, Period: "month", Basis: "net"},
		},
		{
			name:     "currency CHF",
			in:       pay.Input{Min: "1", Max: "2", Currency: "CHF", Period: "month", Basis: "net"},
			expected: pay.Pay{Min: 100, Max: 200, Currency: pay.Currency{Code: "CHF", Decimals: 2}, Period: "month", Basis: "net"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := pay.New(tt.in, "o.pay")

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, &tt.expected, actual)
		})
	}
}

func TestNewPay_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       pay.Input
		expected []validation.FieldError
	}{
		{
			name: "nothing given",
			in:   pay.Input{},
			expected: []validation.FieldError{
				{Field: "o.pay.min", Code: "required"},
				{Field: "o.pay.max", Code: "required"},
				{Field: "o.pay.currency", Code: "required"},
				{Field: "o.pay.period", Code: "required"},
				{Field: "o.pay.basis", Code: "required"},
			},
		},
		{
			name: "minimum only",
			in:   pay.Input{Min: "20000"},
			expected: []validation.FieldError{
				{Field: "o.pay.max", Code: "required"},
				{Field: "o.pay.currency", Code: "required"},
				{Field: "o.pay.period", Code: "required"},
				{Field: "o.pay.basis", Code: "required"},
			},
		},
		{
			name:     "minimum missing",
			in:       payTestInput("", "100"),
			expected: []validation.FieldError{{Field: "o.pay.min", Code: "required"}},
		},
		{
			name:     "maximum missing",
			in:       payTestInput("100", ""),
			expected: []validation.FieldError{{Field: "o.pay.max", Code: "required"}},
		},
		{
			name:     "currency missing",
			in:       pay.Input{Min: "1", Max: "2", Period: "month", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.currency", Code: "required"}},
		},
		{
			name:     "period missing",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.period", Code: "required"}},
		},
		{
			name:     "basis missing",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month"},
			expected: []validation.FieldError{{Field: "o.pay.basis", Code: "required"}},
		},
		{
			name:     "currency not supported",
			in:       pay.Input{Min: "1", Max: "2", Currency: "JPY", Period: "month", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.currency", Code: "unknown_value"}},
		},
		{
			name:     "currency in lower case",
			in:       pay.Input{Min: "1", Max: "2", Currency: "pln", Period: "month", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.currency", Code: "unknown_value"}},
		},
		{
			name:     "currency with a space",
			in:       pay.Input{Min: "1", Max: "2", Currency: " PLN", Period: "month", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.currency", Code: "unknown_value"}},
		},
		{
			name:     "amounts are not read without a supported currency",
			in:       pay.Input{Min: "1.5", Max: "abc", Currency: "JPY", Period: "month", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.currency", Code: "unknown_value"}},
		},
		{
			name: "missing amounts are still reported without a supported currency",
			in:   pay.Input{Currency: "JPY", Period: "month", Basis: "gross"},
			expected: []validation.FieldError{
				{Field: "o.pay.min", Code: "required"},
				{Field: "o.pay.max", Code: "required"},
				{Field: "o.pay.currency", Code: "unknown_value"},
			},
		},
		{
			name:     "period not known",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "decade", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.period", Code: "unknown_value"}},
		},
		{
			name:     "period with a capital",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "Month", Basis: "gross"},
			expected: []validation.FieldError{{Field: "o.pay.period", Code: "unknown_value"}},
		},
		{
			name:     "basis not known",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month", Basis: "brutto"},
			expected: []validation.FieldError{{Field: "o.pay.basis", Code: "unknown_value"}},
		},
		{
			name:     "basis in capitals",
			in:       pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month", Basis: "NET"},
			expected: []validation.FieldError{{Field: "o.pay.basis", Code: "unknown_value"}},
		},
		{
			name:     "minimum is zero",
			in:       payTestInput("0", "100"),
			expected: []validation.FieldError{{Field: "o.pay.min", Code: "out_of_range"}},
		},
		{
			name:     "minimum has three decimals",
			in:       payTestInput("1.234", "100"),
			expected: []validation.FieldError{{Field: "o.pay.min", Code: "out_of_range"}},
		},
		{
			name:     "maximum above the ceiling",
			in:       payTestInput("1", "100000000.01"),
			expected: []validation.FieldError{{Field: "o.pay.max", Code: "out_of_range"}},
		},
		{
			name:     "minimum is not a number",
			in:       payTestInput("abc", "100"),
			expected: []validation.FieldError{{Field: "o.pay.min", Code: "invalid_format"}},
		},
		{
			name:     "maximum is not a number",
			in:       payTestInput("1", "abc"),
			expected: []validation.FieldError{{Field: "o.pay.max", Code: "invalid_format"}},
		},
		{
			name: "both amounts are bad",
			in:   payTestInput("0", "0"),
			expected: []validation.FieldError{
				{Field: "o.pay.min", Code: "out_of_range"},
				{Field: "o.pay.max", Code: "out_of_range"},
			},
		},
		{
			name:     "maximum below the minimum",
			in:       payTestInput("200", "100"),
			expected: []validation.FieldError{{Field: "o.pay.max", Code: "out_of_range"}},
		},
		{
			name:     "maximum one cent below the minimum",
			in:       payTestInput("100.01", "100.00"),
			expected: []validation.FieldError{{Field: "o.pay.max", Code: "out_of_range"}},
		},
		{
			name:     "the order is not checked when the minimum is bad",
			in:       payTestInput("0", "-5"),
			expected: []validation.FieldError{{Field: "o.pay.min", Code: "out_of_range"}, {Field: "o.pay.max", Code: "invalid_format"}},
		},
		{
			name:     "the order is not checked when the maximum is bad",
			in:       payTestInput("200", "abc"),
			expected: []validation.FieldError{{Field: "o.pay.max", Code: "invalid_format"}},
		},
		{
			name: "several fields are reported together in field order",
			in:   pay.Input{Min: "0", Max: "100", Currency: "PLN", Period: "decade"},
			expected: []validation.FieldError{
				{Field: "o.pay.min", Code: "out_of_range"},
				{Field: "o.pay.period", Code: "unknown_value"},
				{Field: "o.pay.basis", Code: "required"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := pay.New(tt.in, "o.pay")

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Nil(t, actual)
		})
	}
}
