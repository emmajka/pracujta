package httpresponse_test

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/platform/httpresponse"
	"pracujta/internal/shared/validation"
)

func TestValidationError_Writes422WithFieldErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fields   []validation.FieldError
		expected string
	}{
		{
			name:     "one field",
			fields:   []validation.FieldError{{Field: "name", Code: "required"}},
			expected: `{"errors":[{"field":"name","code":"required"}]}`,
		},
		{
			name: "several fields keep their order",
			fields: []validation.FieldError{
				{Field: "title", Code: "too_long"},
				{Field: "name", Code: "required"},
			},
			expected: `{"errors":[{"field":"title","code":"too_long"},{"field":"name","code":"required"}]}`,
		},
		{
			name:     "no fields gives an empty list",
			fields:   nil,
			expected: `{"errors":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			rec := httptest.NewRecorder()

			// When
			httpresponse.ValidationError(t.Context(), rec, &validation.Error{Fields: tt.fields})

			// Then
			assert.Equal(t, 422, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}
