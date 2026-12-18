package category

import "pracujta/internal/jobs/internal/domain/validation"

// Code is the key of a category: a lowercase slug such as "backend".
type Code string

// maxCategories is one for now. A list over it is refused before any item is
// checked.
const maxCategories = 1

// Codes returns the codes that pass the code rules, in the order given. A
// list over the limit gives none: New rejects it.
func Codes(codes []string) []string {
	if len(codes) > maxCategories {
		return nil
	}

	var result []string
	for _, code := range codes {
		if validation.CheckCode(code) == "" {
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

	problem := validation.CheckCode(codes[0])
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
