package validation

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// OptionalText returns "" for nil, blank text and text with nothing visible.
// It refuses what PostgreSQL rejects, and text that reorders or hides text.
func OptionalText(field string, in *string, maxRunes int, allowLineBreaks bool) (string, []FieldError) {
	if in == nil {
		return "", nil
	}

	s := strings.TrimSpace(*in)
	if s == "" || !strings.ContainsFunc(s, isVisible) {
		return "", nil
	}
	if utf8.RuneCountInString(s) > maxRunes {
		return "", []FieldError{{Field: field, Code: CodeTooLong}}
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool {
		return isRefused(r, allowLineBreaks)
	}) {
		return "", []FieldError{{Field: field, Code: CodeInvalidCharacters}}
	}

	return s, nil
}

// HasFormatCharacter reports whether s has a character that is not shown,
// such as a zero-width space or a direction control.
func HasFormatCharacter(s string) bool {
	return strings.ContainsFunc(s, isFormat)
}

func isFormat(r rune) bool {
	return unicode.Is(unicode.Cf, r)
}

func isVisible(r rune) bool {
	return !unicode.IsSpace(r) && !isFormat(r)
}

// Joiners and other format characters stay: emoji and some scripts need them.
func isRefused(r rune, allowLineBreaks bool) bool {
	allowed := allowLineBreaks && (r == '\n' || r == '\r' || r == '\t')

	return (unicode.IsControl(r) && !allowed) ||
		r == '\u2028' || r == '\u2029' ||
		unicode.Is(unicode.Bidi_Control, r) ||
		(r >= 0xE0000 && r <= 0xE007F)
}
