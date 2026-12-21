package httpresponse_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/platform/httpresponse"
)

func TestError_WritesStatusAndCodeAsJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		write          func(context.Context, http.ResponseWriter)
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "not found",
			write:          httpresponse.NotFound,
			expectedStatus: 404,
			expectedBody:   `{"errors":[{"code":"not_found"}]}`,
		},
		{
			name:           "invalid status",
			write:          httpresponse.InvalidStatus,
			expectedStatus: 409,
			expectedBody:   `{"errors":[{"code":"invalid_status"}]}`,
		},
		{
			name:           "stale revision",
			write:          httpresponse.StaleRevision,
			expectedStatus: 409,
			expectedBody:   `{"errors":[{"code":"stale_revision"}]}`,
		},
		{
			name:           "method not allowed",
			write:          httpresponse.MethodNotAllowed,
			expectedStatus: 405,
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
		{
			name:           "unavailable",
			write:          httpresponse.Unavailable,
			expectedStatus: 503,
			expectedBody:   `{"errors":[{"code":"unavailable"}]}`,
		},
		{
			name:           "timeout",
			write:          httpresponse.Timeout,
			expectedStatus: 504,
			expectedBody:   `{"errors":[{"code":"timeout"}]}`,
		},
		{
			name:           "internal",
			write:          httpresponse.Internal,
			expectedStatus: 500,
			expectedBody:   `{"errors":[{"code":"internal_error"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			rec := httptest.NewRecorder()

			// When
			tt.write(t.Context(), rec)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}
