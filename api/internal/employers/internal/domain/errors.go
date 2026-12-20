package domain

import (
	"strings"

	"pracujta/internal/shared/validation"
)

// ValidationError lists broken rules, at most one per field.
type ValidationError struct {
	Fields []validation.FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + " " + f.Code
	}

	return "validation failed: " + strings.Join(parts, ", ")
}
