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

func handlerRejectRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/reject",
		strings.NewReader(body))
	req.SetPathValue("id", "abcdefghjk")

	return req
}

func TestHandler_RejectJobPosting_Returns200WithStatus(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, domain.JobPostingPublicID("abcdefghjk"), 3, "Pay is missing.").
		Return(domain.Status("draft"), nil).Once()

	// When
	ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`))

	// Then
	assert.Equal(t, 200, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"draft"}`, rec.Body.String())
}

func TestHandler_RejectJobPosting_PassesZeroForMissingFields(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, domain.JobPostingPublicID("abcdefghjk"), 0, "").
		Return("", &validation.Error{Fields: []validation.FieldError{{Field: "rev", Code: "required"}}}).Once()

	// When
	ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{}`))

	// Then
	assert.Equal(t, 422, rec.Code)
	assert.JSONEq(t, `{"errors":[{"field":"rev","code":"required"}]}`, rec.Body.String())
}

func TestHandler_RejectJobPosting_PassesRequestContextToUseCase(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)
	type ctxKey struct{}

	// Given
	rec := httptest.NewRecorder()
	req := handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`)
	req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, "request"))
	fromRequest := mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(ctxKey{}) == "request" })
	ts.rejectJobPostingUseCaseMock.EXPECT().Reject(fromRequest, mock.Anything, mock.Anything, mock.Anything).
		Return(domain.Status("draft"), nil).Once()

	// When
	ts.target.RejectJobPosting(rec, req)

	// Then
	assert.Equal(t, 200, rec.Code)
}

func TestHandler_RejectJobPosting_RejectsABadBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ``},
		{name: "malformed JSON", body: `{"rev":`},
		{name: "an array", body: `[3]`},
		{name: "unknown field", body: `{"rev":3,"reason":"x","status":"draft"}`},
		{name: "rev as text", body: `{"rev":"3","reason":"x"}`},
		{name: "rev with a fraction", body: `{"rev":3.5,"reason":"x"}`},
		{name: "trailing data", body: `{"rev":3,"reason":"Pay is missing."} {}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()

			// When
			ts.target.RejectJobPosting(rec, handlerRejectRequest(t, tt.body))

			// Then
			assert.Equal(t, 400, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, `{"errors":[{"code":"invalid_body"}]}`, rec.Body.String())
		})
	}
}

func TestHandler_RejectJobPosting_Returns413ForABodyOverTheLimit(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`+strings.Repeat(" ", 1048576))

	// When
	ts.target.RejectJobPosting(rec, req)

	// Then
	assert.Equal(t, 413, rec.Code)
	assert.JSONEq(t, `{"errors":[{"code":"body_too_large"}]}`, rec.Body.String())
}

func TestHandler_RejectJobPosting_Returns404ForUnknownID(t *testing.T) {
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
			ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`))

			// Then
			assert.Equal(t, 404, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, `{"errors":[{"code":"not_found"}]}`, rec.Body.String())
		})
	}
}

func TestHandler_RejectJobPosting_Returns409WhenTheMoveIsRefused(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		err          error
		expectedBody string
	}{
		{
			name:         "invalid transition",
			err:          domain.ErrInvalidTransition,
			expectedBody: `{"errors":[{"code":"invalid_status"}]}`,
		},
		{
			name:         "wrapped invalid transition",
			err:          fmt.Errorf("reject: %w", domain.ErrInvalidTransition),
			expectedBody: `{"errors":[{"code":"invalid_status"}]}`,
		},
		{
			name:         "stale revision",
			err:          domain.ErrStaleRevision,
			expectedBody: `{"errors":[{"code":"stale_revision"}]}`,
		},
		{
			name:         "wrapped stale revision",
			err:          fmt.Errorf("reject: %w", domain.ErrStaleRevision),
			expectedBody: `{"errors":[{"code":"stale_revision"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`))

			// Then
			assert.Equal(t, 409, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}

func TestHandler_RejectJobPosting_Returns422WithFieldErrors(t *testing.T) {
	t.Parallel()

	one := &validation.Error{Fields: []validation.FieldError{{Field: "reason", Code: "required"}}}
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "one field",
			err:      one,
			expected: `{"errors":[{"field":"reason","code":"required"}]}`,
		},
		{
			name:     "wrapped validation error",
			err:      fmt.Errorf("reject: %w", one),
			expected: `{"errors":[{"field":"reason","code":"required"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`))

			// Then
			assert.Equal(t, 422, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}

func TestHandler_RejectJobPosting_MapsErrorsToStatus(t *testing.T) {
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
			ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return("", tt.err).Once()

			// When
			ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`))

			// Then
			assert.Equal(t, tt.expected, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
			assert.NotContains(t, rec.Body.String(), handlerLeakMarker)
		})
	}
}

func TestHandler_RejectJobPosting_WritesNothingWhenCanceled(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	ts.rejectJobPostingUseCaseMock.EXPECT().Reject(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return("", fmt.Errorf("reject: %w", context.Canceled)).Once()

	// When
	ts.target.RejectJobPosting(rec, handlerRejectRequest(t, `{"rev":3,"reason":"Pay is missing."}`))

	// Then
	assert.Equal(t, 200, rec.Code, "a recorder keeps 200 until the handler writes a status")
	assert.Empty(t, rec.Header())
	assert.Zero(t, rec.Body.Len())
}
