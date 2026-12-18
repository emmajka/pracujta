package skill

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"pracujta/internal/jobs/internal/domain/validation"
)

// Code is the key of a skill: a lowercase slug such as "apache-spark".
type Code string

const (
	maxCodeRunes = 64
	// maxSkills stops a long list before any item is checked, so a large
	// request cannot cause a huge error response.
	maxSkills = 20
)

// Codes returns each code that passes the code rules once, in the order
// given. A list over the limit gives none: New rejects it.
func Codes(codes []string) []string {
	if len(codes) > maxSkills {
		return nil
	}

	var result []string
	seen := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		_, repeated := seen[code]
		if checkCode(code) != "" || repeated {
			continue
		}
		seen[code] = struct{}{}
		result = append(result, code)
	}

	return result
}

// New keeps the order given. A code missing from known is unknown. Each item
// is judged on its own, and a repeat of a well-formed code is a duplicate.
func New(codes []string, known map[string]struct{}) ([]Code, []validation.FieldError) {
	if len(codes) == 0 {
		return nil, nil
	}
	if len(codes) > maxSkills {
		return nil, []validation.FieldError{{Field: "skills", Code: validation.CodeTooLong}}
	}

	skills := make([]Code, 0, len(codes))
	seen := make(map[string]struct{}, len(codes))
	var problems []validation.FieldError
	for i, code := range codes {
		problem := checkCode(code)
		if problem == "" {
			_, exists := known[code]
			_, repeated := seen[code]
			switch {
			case !exists:
				problem = validation.CodeUnknownValue
			case repeated:
				problem = validation.CodeDuplicate
			}
			seen[code] = struct{}{}
		}
		if problem != "" {
			problems = append(problems, validation.FieldError{Field: fmt.Sprintf("skills[%d]", i), Code: problem})

			continue
		}
		skills = append(skills, Code(code))
	}
	if len(problems) > 0 {
		return nil, problems
	}

	return skills, nil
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
