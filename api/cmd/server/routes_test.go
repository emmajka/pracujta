package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/employers"
	"pracujta/internal/jobs"
)

func TestRoutes_AnswersUnknownRoutesAsJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		expectedAllow  []string
		expectedBody   string
	}{
		{
			name:           "unknown path",
			method:         http.MethodGet,
			path:           "/nope",
			expectedStatus: 404,
			expectedBody:   `{"errors":[{"code":"not_found"}]}`,
		},
		{
			name:           "unknown path under the API",
			method:         http.MethodGet,
			path:           "/api/v1/nope",
			expectedStatus: 404,
			expectedBody:   `{"errors":[{"code":"not_found"}]}`,
		},
		{
			name:           "wrong method on a job path",
			method:         http.MethodDelete,
			path:           "/api/v1/jobs",
			expectedStatus: 405,
			expectedAllow:  []string{"POST"},
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
		{
			name:           "wrong method on a job posting path",
			method:         http.MethodPost,
			path:           "/api/v1/jobs/abcdefghjk",
			expectedStatus: 405,
			expectedAllow:  []string{"GET"},
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
		{
			name:           "wrong method on a submit path",
			method:         http.MethodGet,
			path:           "/api/v1/jobs/abcdefghjk/submit",
			expectedStatus: 405,
			expectedAllow:  []string{"POST"},
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
		{
			name:           "wrong method on an approve path",
			method:         http.MethodGet,
			path:           "/api/v1/jobs/abcdefghjk/approve",
			expectedStatus: 405,
			expectedAllow:  []string{"POST"},
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
		{
			name:           "wrong method on a reject path",
			method:         http.MethodGet,
			path:           "/api/v1/jobs/abcdefghjk/reject",
			expectedStatus: 405,
			expectedAllow:  []string{"POST"},
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
		{
			name:           "wrong method on an employer path",
			method:         http.MethodGet,
			path:           "/api/v1/employers",
			expectedStatus: 405,
			expectedAllow:  []string{"POST"},
			expectedBody:   `{"errors":[{"code":"method_not_allowed"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			noop := func(http.ResponseWriter, *http.Request) {}
			target := routes(
				jobs.Module{
					CreateJobPosting:  noop,
					GetJobPosting:     noop,
					SubmitJobPosting:  noop,
					ApproveJobPosting: noop,
					RejectJobPosting:  noop,
				},
				employers.Module{RegisterEmployer: noop},
			)
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)

			// When
			target.ServeHTTP(rec, req)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Equal(t, tt.expectedAllow, rec.Header().Values("Allow"))
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}
