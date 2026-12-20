package httpresponse_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/platform/httpresponse"
)

func TestBodyError_MapsErrorToStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		err            error
		expectedStatus int
	}{
		{
			name:           "body over the limit",
			err:            &http.MaxBytesError{Limit: 1},
			expectedStatus: 413,
		},
		{
			name:           "wrapped body over the limit",
			err:            fmt.Errorf("decode: %w", &http.MaxBytesError{Limit: 1}),
			expectedStatus: 413,
		},
		{
			name:           "syntax error",
			err:            errors.New("invalid character"),
			expectedStatus: 400,
		},
		{
			name:           "end of input",
			err:            io.EOF,
			expectedStatus: 400,
		},
		{
			name:           "no error, such as a second JSON document",
			err:            nil,
			expectedStatus: 400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			rec := httptest.NewRecorder()

			// When
			httpresponse.BodyError(rec, tt.err)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}
