package category

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"pracujta/internal/jobs/internal/domain/validation"
)

// Code is the key of a category: a lowercase slug such as "backend".
type Code string

const (
	maxCodeRunes = 64
	// maxCategories is one for now. A list over it is refused before any
	// item is checked.
	maxCategories = 1
)

// Codes returns the codes that pass the code rules, in the order given. A
// list over the limit gives none: New rejects it.
func Codes(codes []string) []string {
	if len(codes) > maxCategories {
		return nil
	}

	var result []string
	for _, code := range codes {
		if checkCode(code) == "" {
			result = append(result, code)
		}
	}

	return result
}

// New takes known as code to leaf. A code missing from it is unknown, and a
// code that is not a leaf may not be used by a posting.
func New(codes []string, known map[string]bool) ([]Code, []validation.FieldError) {
	if len(codes) == 0 {
		return nil, nil
	}
	if len(codes) > maxCategories {
		return nil, []validation.FieldError{{Field: "categories", Code: validation.CodeTooLong}}
	}

	problem := checkCode(codes[0])
	if problem == "" {
		leaf, exists := known[codes[0]]
		switch {
		case !exists:
			problem = validation.CodeUnknownValue
		case !leaf:
			problem = validation.CodeNotAllowed
		}
	}
	if problem != "" {
		return nil, []validation.FieldError{{Field: "categories[0]", Code: problem}}
	}

	return []Code{Code(codes[0])}, nil
}

// checkCode returns an error code, or "" when the code may be looked up.
func checkCode(code string) string {
	switch {
	case code == "":
		return validation.CodeRequired
	case utf8.RuneCountInString(code) > maxCodeRunes:
		return validation.CodeTooLong
	case !utf8.ValidString(code) || strings.ContainsFunc(code, unicode.IsControl):
		return validation.CodeInvalidCharacters
	case !isSlug(code):
		return validation.CodeInvalidFormat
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
