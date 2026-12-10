package domain

import (
	"strings"
)

const (
	CodeRequired = "required"
	CodeTooLong  = "too_long"
)

type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists every rule that a value broke.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + " " + f.Code
	}

	return "validation failed: " + strings.Join(parts, ", ")
}
