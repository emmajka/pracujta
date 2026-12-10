package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain"
)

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
