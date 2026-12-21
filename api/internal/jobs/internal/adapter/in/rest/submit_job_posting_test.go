package rest_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/errs"
	"pracujta/internal/shared/validation"
)

func handlerSubmitRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/submit",
		strings.NewReader(body))
	req.SetPathValue("id", "abcdefghjk")

	return req
}

func TestHandler_SubmitJobPosting_Returns200WithStatus(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, domain.JobPostingPublicID("abcdefghjk")).
		Return(domain.Status("pending_review"), nil).Once()

	// When
	ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, ""))

	// Then
	assert.Equal(t, 200, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"pending_review"}`, rec.Body.String())
}

func TestHandler_SubmitJobPosting_IgnoresRequestBody(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, domain.JobPostingPublicID("abcdefghjk")).
		Return(domain.Status("pending_review"), nil).Once()

	// When
	ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, `{"status": "approved", "rev":`))

	// Then
	assert.Equal(t, 200, rec.Code)
	assert.JSONEq(t, `{"status":"pending_review"}`, rec.Body.String())
}

func TestHandler_SubmitJobPosting_PassesRequestContextToUseCase(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)
	type ctxKey struct{}

	// Given
	rec := httptest.NewRecorder()
	req := handlerSubmitRequest(t, "")
	req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, "request"))
	fromRequest := mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(ctxKey{}) == "request" })
	ts.submitJobPostingUseCaseMock.EXPECT().Submit(fromRequest, mock.Anything).
		Return(domain.Status("pending_review"), nil).Once()

	// When
	ts.target.SubmitJobPosting(rec, req)

	// Then
	assert.Equal(t, 200, rec.Code)
}

func TestHandler_SubmitJobPosting_Returns404ForUnknownID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "not found", err: domain.ErrJobPostingNotFound},
		{name: "wrapped not found", err: fmt.Errorf("get job posting: %w", domain.ErrJobPostingNotFound)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, ""))

			// Then
			assert.Equal(t, 404, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, `{"errors":[{"code":"not_found"}]}`, rec.Body.String())
		})
	}
}

func TestHandler_SubmitJobPosting_Returns409ForAStatusThatCannotBeSubmitted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "invalid transition", err: domain.ErrInvalidTransition},
		{name: "wrapped invalid transition", err: fmt.Errorf("submit: %w", domain.ErrInvalidTransition)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, ""))

			// Then
			assert.Equal(t, 409, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, `{"errors":[{"code":"invalid_status"}]}`, rec.Body.String())
		})
	}
}

func TestHandler_SubmitJobPosting_Returns422WithFieldErrors(t *testing.T) {
	t.Parallel()

	one := &validation.Error{Fields: []validation.FieldError{{Field: "description", Code: "required"}}}
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "one field",
			err:      one,
			expected: `{"errors":[{"field":"description","code":"required"}]}`,
		},
		{
			name: "several fields keep their order",
			err: &validation.Error{Fields: []validation.FieldError{
				{Field: "apply", Code: "required"},
				{Field: "skills", Code: "required"},
			}},
			expected: `{"errors":[{"field":"apply","code":"required"},{"field":"skills","code":"required"}]}`,
		},
		{
			name:     "wrapped validation error",
			err:      fmt.Errorf("submit: %w", one),
			expected: `{"errors":[{"field":"description","code":"required"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, ""))

			// Then
			assert.Equal(t, 422, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}

func TestHandler_SubmitJobPosting_MapsErrorsToStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		err          error
		expected     int
		expectedBody string
	}{
		{
			name:         "unavailable",
			err:          fmt.Errorf("%s: %w", handlerLeakMarker, errs.ErrUnavailable),
			expected:     503,
			expectedBody: `{"errors":[{"code":"unavailable"}]}`,
		},
		{
			name:         "deadline exceeded",
			err:          fmt.Errorf("%s: %w", handlerLeakMarker, context.DeadlineExceeded),
			expected:     504,
			expectedBody: `{"errors":[{"code":"timeout"}]}`,
		},
		{
			name:         "unavailable wins over deadline exceeded",
			err:          errors.Join(errs.ErrUnavailable, context.DeadlineExceeded),
			expected:     503,
			expectedBody: `{"errors":[{"code":"unavailable"}]}`,
		},
		{
			name:         "other error",
			err:          errors.New(handlerLeakMarker + " refused"),
			expected:     500,
			expectedBody: `{"errors":[{"code":"internal_error"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, ""))

			// Then
			assert.Equal(t, tt.expected, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
			assert.NotContains(t, rec.Body.String(), handlerLeakMarker)
		})
	}
}

func TestHandler_SubmitJobPosting_WritesNothingWhenCanceled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "canceled", err: context.Canceled},
		{name: "wrapped canceled", err: fmt.Errorf("submit: %w", context.Canceled)},
		{name: "canceled wins over unavailable", err: errors.Join(errs.ErrUnavailable, context.Canceled)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.submitJobPostingUseCaseMock.EXPECT().Submit(mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.SubmitJobPosting(rec, handlerSubmitRequest(t, ""))

			// Then
			assert.Equal(t, 200, rec.Code, "a recorder keeps 200 until the handler writes a status")
			assert.Empty(t, rec.Header())
			assert.Zero(t, rec.Body.Len())
		})
	}
}
