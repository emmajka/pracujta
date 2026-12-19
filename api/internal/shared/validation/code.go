package validation

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxCodeRunes = 64

// CheckCode returns an error code, or "" when the code may be looked up.
func CheckCode(code string) string {
	switch {
	case code == "":
		return CodeRequired
	case utf8.RuneCountInString(code) > maxCodeRunes:
		return CodeTooLong
	case !utf8.ValidString(code) || strings.ContainsFunc(code, unicode.IsControl):
		return CodeInvalidCharacters
	case !isSlug(code):
		return CodeInvalidFormat
	default:
		return ""
	}
}

// isSlug accepts lowercase ASCII letters and digits in groups that are
// separated by single dashes.
func isSlug(code string) bool {
	previousDash := true // a leading dash is refused like a double one
	for i := range len(code) {
		c := code[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			previousDash = false
		case c == '-' && !previousDash:
			previousDash = true
		default:
			return false
		}
	}

	return !previousDash
}
