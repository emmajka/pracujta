package pay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/pay"
)

func TestFormatMinorUnits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		minorUnits int64
		decimals   int
		expected   string
	}{
		{name: "whole and fraction", minorUnits: 2000050, decimals: 2, expected: "20000.50"},
		{name: "below one unit", minorUnits: 5, decimals: 2, expected: "0.05"},
		{name: "one unit", minorUnits: 100, decimals: 2, expected: "1.00"},
		{name: "two digits", minorUnits: 99, decimals: 2, expected: "0.99"},
		{name: "ceiling", minorUnits: 10000000000, decimals: 2, expected: "100000000.00"},
		{name: "no decimals", minorUnits: 7, decimals: 0, expected: "7"},
		{name: "three decimals", minorUnits: 5, decimals: 3, expected: "0.005"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := pay.FormatMinorUnits(tt.minorUnits, tt.decimals)

			// Then
			assert.Equal(t, tt.expected, actual, "FormatMinorUnits(%d, %d)", tt.minorUnits, tt.decimals)
		})
	}
}
