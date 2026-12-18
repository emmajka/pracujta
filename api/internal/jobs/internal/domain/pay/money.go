package pay

import (
	"strconv"
	"strings"

	"pracujta/internal/jobs/internal/domain/validation"
)

// maxMajorUnits is the ceiling of an amount. It is a guess.
const maxMajorUnits = 100_000_000

// parseMinorUnits turns a plain decimal, such as "20000.50", into minor units.
// It returns an error code, or "". Empty text is required. Zero, a ceiling
// breach and more decimals than the currency has are out of range.
func parseMinorUnits(text string, decimals int) (int64, string) {
	if text == "" {
		return 0, validation.CodeRequired
	}

	whole, fraction, hasDot := strings.Cut(text, ".")
	if !isASCIIDigits(whole) || (hasDot && !isASCIIDigits(fraction)) {
		return 0, validation.CodeInvalidFormat
	}
	if len(fraction) > decimals {
		return 0, validation.CodeOutOfRange
	}

	whole = strings.TrimLeft(whole, "0")
	// The ceiling has 9 digits, so a longer number is over it and cannot overflow.
	if len(whole) > len(strconv.Itoa(maxMajorUnits)) {
		return 0, validation.CodeOutOfRange
	}

	var minorUnits int64
	scale := int64(1)
	for _, digit := range whole + fraction + strings.Repeat("0", decimals-len(fraction)) {
		minorUnits = minorUnits*10 + int64(digit-'0')
	}
	for range decimals {
		scale *= 10
	}
	if minorUnits == 0 || minorUnits > maxMajorUnits*scale {
		return 0, validation.CodeOutOfRange
	}

	return minorUnits, ""
}

// FormatMinorUnits writes an amount as a plain decimal, such as "20000.50". The
// caller passes a validated amount above zero and a Currency's decimals.
func FormatMinorUnits(minorUnits int64, decimals int) string {
	digits := strconv.FormatInt(minorUnits, 10)
	if decimals == 0 {
		return digits
	}
	if len(digits) <= decimals {
		digits = strings.Repeat("0", decimals-len(digits)+1) + digits
	}

	return digits[:len(digits)-decimals] + "." + digits[len(digits)-decimals:]
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}
