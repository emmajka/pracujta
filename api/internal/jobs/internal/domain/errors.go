package domain

import (
	"strings"

	"pracujta/internal/jobs/internal/domain/validation"
)

// ValidationError lists broken rules, at most one per field. A check that
// fails early can hide other problems.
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
