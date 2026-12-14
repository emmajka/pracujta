package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxCompanyNameRunes = 200
	maxDescriptionRunes = 20000
)

// optionalText returns "" for nil and blank text. PostgreSQL rejects NUL and
// invalid UTF-8, so they are refused here.
func optionalText(field string, in *string, maxRunes int, allowLineBreaks bool) (string, []FieldError) {
	if in == nil {
		return "", nil
	}

	s := strings.TrimSpace(*in)
	if s == "" {
		return "", nil
	}
	if utf8.RuneCountInString(s) > maxRunes {
		return "", []FieldError{{Field: field, Code: CodeTooLong}}
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && (!allowLineBreaks || (r != '\n' && r != '\r' && r != '\t'))
	}) {
		return "", []FieldError{{Field: field, Code: CodeInvalidCharacters}}
	}

	return s, nil
}
