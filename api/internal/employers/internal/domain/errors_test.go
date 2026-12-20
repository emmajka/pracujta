package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/shared/validation"
)

func TestValidationError_FormatsFieldsInMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fields   []validation.FieldError
		expected string
	}{
		{
			name:     "one field",
			fields:   []validation.FieldError{{Field: "name", Code: "required"}},
			expected: "validation failed: name required",
		},
		{
			name:     "several fields are joined",
			fields:   []validation.FieldError{{Field: "name", Code: "required"}, {Field: "other", Code: "too_long"}},
			expected: "validation failed: name required, other too_long",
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
