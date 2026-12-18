package skill

import (
	"fmt"

	"pracujta/internal/jobs/internal/domain/validation"
)

// Code is the key of a skill: a lowercase slug such as "apache-spark".
type Code string

// maxSkills stops a long list before any item is checked, so a large request
// cannot cause a huge error response.
const maxSkills = 20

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
		if validation.CheckCode(code) != "" || repeated {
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
		problem := validation.CheckCode(code)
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
