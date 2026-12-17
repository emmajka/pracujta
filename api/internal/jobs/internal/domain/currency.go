package domain

import "slices"

// Currency is an ISO 4217 code with the number of digits after the point in
// its major unit. Build one with NewCurrency.
type Currency struct {
	Code     string
	Decimals int
}

// SupportedCurrencies must match the pay_currency CHECK in the migrations.
func SupportedCurrencies() []Currency {
	return []Currency{
		{Code: "PLN", Decimals: 2},
		{Code: "EUR", Decimals: 2},
		{Code: "USD", Decimals: 2},
		{Code: "GBP", Decimals: 2},
		{Code: "CHF", Decimals: 2},
	}
}

// NewCurrency returns the zero Currency for a code that is not listed. Check
// the result with isSupported.
func NewCurrency(code string) Currency {
	for _, currency := range SupportedCurrencies() {
		if currency.Code == code {
			return currency
		}
	}

	return Currency{}
}

func (c Currency) isSupported() bool {
	return slices.Contains(SupportedCurrencies(), c)
}
