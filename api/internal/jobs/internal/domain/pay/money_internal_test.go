package pay

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

func TestParseMinorUnits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		text     string
		decimals int
		expected int64
	}{
		{name: "decimal amount", text: "20000.50", decimals: 2, expected: 2000050},
		{name: "one decimal digit", text: "20000.5", decimals: 2, expected: 2000050},
		{name: "whole amount", text: "5", decimals: 2, expected: 500},
		{name: "smallest amount", text: "0.01", decimals: 2, expected: 1},
		{name: "zero decimals written out", text: "5.00", decimals: 2, expected: 500},
		{name: "leading zeros", text: "007", decimals: 2, expected: 700},
		{name: "leading zeros beyond the ceiling's length", text: "0000000100", decimals: 2, expected: 10000},
		{name: "ceiling with two decimals", text: "100000000", decimals: 2, expected: 10000000000},
		{name: "ceiling written with decimals", text: "100000000.00", decimals: 2, expected: 10000000000},
		{name: "no decimals", text: "5", decimals: 0, expected: 5},
		{name: "ceiling with no decimals", text: "100000000", decimals: 0, expected: 100000000},
		{name: "three decimals", text: "1.5", decimals: 3, expected: 1500},
		{name: "smallest amount with three decimals", text: "0.001", decimals: 3, expected: 1},
		{name: "ceiling with three decimals", text: "100000000.000", decimals: 3, expected: 100000000000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problem := parseMinorUnits(tt.text, tt.decimals)

			// Then
			assert.Empty(t, problem)
			assert.Equal(t, tt.expected, actual, "parseMinorUnits(%q, %d)", tt.text, tt.decimals)
		})
	}
}

func TestParseMinorUnits_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		text         string
		decimals     int
		expectedCode string
	}{
		{name: "empty", text: "", decimals: 2, expectedCode: "required"},
		{name: "a dot alone", text: ".", decimals: 2, expectedCode: "invalid_format"},
		{name: "dot without digits before it", text: ".5", decimals: 2, expectedCode: "invalid_format"},
		{name: "dot without digits after it", text: "5.", decimals: 2, expectedCode: "invalid_format"},
		{name: "letters", text: "abc", decimals: 2, expectedCode: "invalid_format"},
		{name: "minus sign", text: "-5", decimals: 2, expectedCode: "invalid_format"},
		{name: "plus sign", text: "+5", decimals: 2, expectedCode: "invalid_format"},
		{name: "leading space", text: " 5", decimals: 2, expectedCode: "invalid_format"},
		{name: "trailing space", text: "5 ", decimals: 2, expectedCode: "invalid_format"},
		{name: "exponent", text: "1e3", decimals: 2, expectedCode: "invalid_format"},
		{name: "decimal comma", text: "1,5", decimals: 2, expectedCode: "invalid_format"},
		{name: "two dots", text: "1.2.3", decimals: 2, expectedCode: "invalid_format"},
		{name: "digit that is not ASCII", text: "٣", decimals: 2, expectedCode: "invalid_format"},
		{name: "NUL", text: "1\x00", decimals: 2, expectedCode: "invalid_format"},
		{name: "zero", text: "0", decimals: 2, expectedCode: "out_of_range"},
		{name: "zero with decimals", text: "0.00", decimals: 2, expectedCode: "out_of_range"},
		{name: "zeros only", text: "00", decimals: 2, expectedCode: "out_of_range"},
		{name: "zero with no decimals", text: "0", decimals: 0, expectedCode: "out_of_range"},
		{name: "one decimal too many", text: "1.234", decimals: 2, expectedCode: "out_of_range"},
		{name: "a decimal when there are none", text: "1.0", decimals: 0, expectedCode: "out_of_range"},
		{name: "one decimal too many with three", text: "1.0001", decimals: 3, expectedCode: "out_of_range"},
		{name: "one cent above the ceiling", text: "100000000.01", decimals: 2, expectedCode: "out_of_range"},
		{name: "above the ceiling with no decimals", text: "100000001", decimals: 0, expectedCode: "out_of_range"},
		{name: "above the ceiling with three decimals", text: "100000000.001", decimals: 3, expectedCode: "out_of_range"},
		{name: "ten digits", text: "1000000000", decimals: 2, expectedCode: "out_of_range"},
		{name: "digits that overflow int64", text: "99999999999999999999999999", decimals: 2, expectedCode: "out_of_range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problem := parseMinorUnits(tt.text, tt.decimals)

			// Then
			assert.Equal(t, tt.expectedCode, problem, "parseMinorUnits(%q, %d)", tt.text, tt.decimals)
			assert.Zero(t, actual)
		})
	}
}

func FuzzParseMinorUnits(f *testing.F) {
	f.Add("20000.50", 2)
	f.Add("", 2)
	f.Add("100000000", 0)
	f.Add("100000000.001", 3)
	f.Add("0000000100", 2)
	f.Add("0", 2)
	f.Add(".5", 2)
	f.Add("1e3", 2)
	f.Add("٣", 2)
	f.Add("99999999999999999999999999", 2)
	f.Add(strings.Repeat("9", 40)+".9", 3)

	f.Fuzz(func(t *testing.T, text string, decimals int) {
		decimals = (decimals%4 + 4) % 4

		actual, problem := parseMinorUnits(text, decimals)

		if problem != "" {
			if actual != 0 || (problem != validation.CodeRequired && problem != validation.CodeInvalidFormat && problem != validation.CodeOutOfRange) {
				t.Fatalf("refusing %q at %d gave %d and %q", text, decimals, actual, problem)
			}

			return
		}
		scale := int64(1)
		for range decimals {
			scale *= 10
		}
		if actual < 1 || actual > maxMajorUnits*scale {
			t.Fatalf("accepted %q at %d gave %d, out of range", text, decimals, actual)
		}
		formatted := fmt.Sprintf("%d", actual/scale)
		if decimals > 0 {
			formatted += fmt.Sprintf(".%0*d", decimals, actual%scale)
		}
		again, problem := parseMinorUnits(formatted, decimals)
		if problem != "" || again != actual {
			t.Fatalf("%d formatted as %q was read back as %d (%q)", actual, formatted, again, problem)
		}
	})
}

func FuzzFormatMinorUnits(f *testing.F) {
	f.Add(int64(2000050), 2)
	f.Add(int64(1), 2)
	f.Add(int64(10000000000), 2)
	f.Add(int64(1000000000), 2)
	f.Add(int64(5), 3)
	f.Add(int64(7), 0)

	f.Fuzz(func(t *testing.T, minorUnits int64, decimals int) {
		decimals = (decimals%4 + 4) % 4
		scale := int64(1)
		for range decimals {
			scale *= 10
		}
		// Keep the amount within what the domain accepts: 1 up to the ceiling.
		minorUnits = int64(uint64(minorUnits)%uint64(maxMajorUnits*scale)) + 1

		formatted := FormatMinorUnits(minorUnits, decimals)

		actual, problem := parseMinorUnits(formatted, decimals)
		if problem != "" || actual != minorUnits {
			t.Fatalf("%d at %d formatted as %q was read back as %d (%q)", minorUnits, decimals, formatted, actual, problem)
		}
	})
}
