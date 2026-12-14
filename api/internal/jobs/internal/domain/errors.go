package domain

import (
	"strings"
)

// The codes are part of the API: a client maps them to its own messages.
const (
	CodeRequired          = "required"
	CodeTooLong           = "too_long" // too many runes or list items
	CodeUnknownValue      = "unknown_value"
	CodeInvalidFormat     = "invalid_format"
	CodeInvalidCharacters = "invalid_characters" // free text: controls, bad UTF-8
	CodeOutOfRange        = "out_of_range"
	CodeNotAllowed        = "not_allowed" // contradicts another field
	CodeDuplicate         = "duplicate"
)

// FieldError is one broken rule. Field names the input, such as "apply.value".
type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists broken rules, at most one per field. A check that
// fails early can hide other problems.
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
