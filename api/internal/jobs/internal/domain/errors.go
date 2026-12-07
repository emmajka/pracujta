package domain

import (
	"errors"
	"strings"
)

// ErrUnavailable means a dependency of the operation could not be reached
// and nothing was changed, so a retry is safe.
var ErrUnavailable = errors.New("unavailable")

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
