package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
)

func TestSupportedCurrencies_HaveTwoDecimals(t *testing.T) {
	t.Parallel()

	// When
	actual := domain.SupportedCurrencies()

	// Then
	require.NotEmpty(t, actual)
	for _, currency := range actual {
		assert.Equal(t, 2, currency.Decimals, "decimals of %s", currency.Code)
	}
}

func TestNewCurrency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		code     string
		expected domain.Currency
	}{
		{name: "PLN", code: "PLN", expected: domain.Currency{Code: "PLN", Decimals: 2}},
		{name: "EUR", code: "EUR", expected: domain.Currency{Code: "EUR", Decimals: 2}},
		{name: "USD", code: "USD", expected: domain.Currency{Code: "USD", Decimals: 2}},
		{name: "GBP", code: "GBP", expected: domain.Currency{Code: "GBP", Decimals: 2}},
		{name: "CHF", code: "CHF", expected: domain.Currency{Code: "CHF", Decimals: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := domain.NewCurrency(tt.code)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewCurrency_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		code string
	}{
		{name: "empty", code: ""},
		{name: "lower case", code: "pln"},
		{name: "leading space", code: " PLN"},
		{name: "trailing space", code: "PLN "},
		{name: "not supported", code: "JPY"},
		{name: "too short", code: "PL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := domain.NewCurrency(tt.code)

			// Then
			assert.Equal(t, domain.Currency{}, actual)
		})
	}
}
