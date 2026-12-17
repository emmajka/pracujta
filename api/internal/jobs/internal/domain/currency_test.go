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
