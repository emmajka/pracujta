package domain

import (
	"errors"
	"strings"
)

// IsUnavailable reports whether err says a dependency could not be reached
// and nothing was changed, so a retry is safe. Such an error has an
// Unavailable method that returns true.
func IsUnavailable(err error) bool {
	u, ok := errors.AsType[interface {
		error
		Unavailable() bool
	}](err)

	return ok && u.Unavailable()
}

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
