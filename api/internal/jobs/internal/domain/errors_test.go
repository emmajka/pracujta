package domain_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain"
)

type unavailableError struct{ unavailable bool }

func (e unavailableError) Error() string     { return "dependency unreachable" }
func (e unavailableError) Unavailable() bool { return e.unavailable }

type pointerUnavailableError struct{}

func (e *pointerUnavailableError) Error() string     { return "dependency unreachable" }
func (e *pointerUnavailableError) Unavailable() bool { return true }

func TestValidationError_FormatsFieldsInMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fields   []domain.FieldError
		expected string
	}{
		{
			name:     "one field",
			fields:   []domain.FieldError{{Field: "title", Code: "required"}},
			expected: "validation failed: title required",
		},
		{
			name:     "several fields are joined",
			fields:   []domain.FieldError{{Field: "title", Code: "required"}, {Field: "pay", Code: "too_long"}},
			expected: "validation failed: title required, pay too_long",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := (&domain.ValidationError{Fields: tt.fields}).Error()

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestIsUnavailable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{name: "no error", err: nil, expected: false},
		{name: "plain error", err: errors.New("boom"), expected: false},
		{name: "unavailable error", err: unavailableError{unavailable: true}, expected: true},
		{name: "unavailable error with a pointer receiver", err: &pointerUnavailableError{}, expected: true},
		{name: "wrapped unavailable error", err: fmt.Errorf("save: %w", unavailableError{unavailable: true}), expected: true},
		{name: "error that says it is available", err: unavailableError{unavailable: false}, expected: false},
		{name: "wrapped error that says it is available", err: fmt.Errorf("save: %w", unavailableError{unavailable: false}), expected: false},
		{name: "deadline exceeded", err: context.DeadlineExceeded, expected: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := domain.IsUnavailable(tt.err)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}
