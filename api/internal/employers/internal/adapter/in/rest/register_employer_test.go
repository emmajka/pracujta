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

	"pracujta/internal/employers/internal/adapter/in/rest"
	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	portinMocks "pracujta/internal/employers/internal/port/in/mocks"
	"pracujta/internal/platform/errs"
	"pracujta/internal/shared/validation"
)

const (
	handlerValidBody = `{"name":"Acme"}`
	// handlerLeakMarker stands for a detail, such as a database host, that must
	// never reach a response.
	handlerLeakMarker = "secret-host"
)

type handlerTest struct {
	registerEmployerUseCaseMock *portinMocks.RegisterEmployerUseCase

	target *rest.Handler
}

func newHandlerTestSetup(t *testing.T) handlerTest {
	t.Helper()

	registerEmployerUseCaseMock := portinMocks.NewRegisterEmployerUseCase(t)

	return handlerTest{
		registerEmployerUseCaseMock: registerEmployerUseCaseMock,

		target: rest.NewHandler(registerEmployerUseCaseMock),
	}
}

func handlerRegisterRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/employers", strings.NewReader(body))
}

func TestHandler_RegisterEmployer_Returns201WithPublicIDAndName(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerRegisterRequest(t, `{"name":"  Acme "}`)
	registered := &domain.Employer{
		ID:       "11111111-1111-1111-1111-111111111111",
		PublicID: "abcdefghjk",
		Name:     "Acme",
	}
	ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(registered, nil).Once()

	// When
	ts.target.RegisterEmployer(rec, req)

	// Then
	assert.Equal(t, 201, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"id":"abcdefghjk","name":"Acme"}`, rec.Body.String())
}

func TestHandler_RegisterEmployer_PassesRequestContextToUseCase(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)
	type ctxKey struct{}

	// Given
	rec := httptest.NewRecorder()
	req := handlerRegisterRequest(t, handlerValidBody)
	req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, "request"))
	fromRequest := mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(ctxKey{}) == "request" })
	ts.registerEmployerUseCaseMock.EXPECT().Register(fromRequest, mock.Anything).Return(&domain.Employer{}, nil).Once()

	// When
	ts.target.RegisterEmployer(rec, req)

	// Then
	assert.Equal(t, 201, rec.Code)
}

func TestHandler_RegisterEmployer_MapsRequestToCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		expected in.RegisterEmployerCommand
	}{
		{name: "name is passed unchanged", body: `{"name":"  Acme "}`, expected: in.RegisterEmployerCommand{Name: "  Acme "}},
		{name: "non-ASCII name", body: `{"name":"Ł & Ó"}`, expected: in.RegisterEmployerCommand{Name: "Ł & Ó"}},
		{name: "missing name is empty", body: `{}`, expected: in.RegisterEmployerCommand{}},
		{name: "null name is empty", body: `{"name":null}`, expected: in.RegisterEmployerCommand{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, tt.body)
			ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, tt.expected).Return(&domain.Employer{}, nil).Once()

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, 201, rec.Code)
		})
	}
}

func TestHandler_RegisterEmployer_Returns422PerRule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "required",
			err:      &validation.Error{Fields: []validation.FieldError{{Field: "name", Code: "required"}}},
			expected: `{"errors":[{"field":"name","code":"required"}]}`,
		},
		{
			name:     "too long",
			err:      &validation.Error{Fields: []validation.FieldError{{Field: "name", Code: "too_long"}}},
			expected: `{"errors":[{"field":"name","code":"too_long"}]}`,
		},
		{
			name:     "invalid characters",
			err:      &validation.Error{Fields: []validation.FieldError{{Field: "name", Code: "invalid_characters"}}},
			expected: `{"errors":[{"field":"name","code":"invalid_characters"}]}`,
		},
		{
			name: "wrapped validation error",
			err: fmt.Errorf("new employer: %w",
				&validation.Error{Fields: []validation.FieldError{{Field: "name", Code: "required"}}}),
			expected: `{"errors":[{"field":"name","code":"required"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, handlerValidBody)
			ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, 422, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}

func TestHandler_RegisterEmployer_Returns400(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `{"name":`},
		{name: "empty body", body: ``},
		{name: "unknown field", body: `{"name":"Acme","industry":"x"}`},
		{name: "wrong type", body: `{"name":1}`},
		{name: "second JSON document", body: handlerValidBody + handlerValidBody},
		{name: "text after the JSON", body: handlerValidBody + ` x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, tt.body)

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, 400, rec.Code)
		})
	}
}

func TestHandler_RegisterEmployer_BodySizeLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		size           int
		expectedStatus int
	}{
		{name: "exactly 1 MiB is accepted", size: 1048576, expectedStatus: 201},
		{name: "one byte over 1 MiB is too large", size: 1048577, expectedStatus: 413},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, `{"name":"`+strings.Repeat("a", tt.size-len(`{"name":""}`))+`"}`)
			if tt.expectedStatus == 201 {
				ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(&domain.Employer{}, nil).Once()
			}

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}

func TestHandler_RegisterEmployer_BodySizeLimitCountsTrailingData(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerRegisterRequest(t, handlerValidBody+strings.Repeat(" ", 1048576))

	// When
	ts.target.RegisterEmployer(rec, req)

	// Then
	assert.Equal(t, 413, rec.Code)
}

func TestHandler_RegisterEmployer_MapsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{name: "unavailable", err: errs.ErrUnavailable, expected: 503},
		{name: "wrapped unavailable", err: fmt.Errorf("save: %w", errs.ErrUnavailable), expected: 503},
		{name: "deadline exceeded", err: context.DeadlineExceeded, expected: 504},
		{name: "wrapped deadline exceeded", err: fmt.Errorf("save: %w", context.DeadlineExceeded), expected: 504},
		{
			name:     "unavailable wins over deadline exceeded",
			err:      errors.Join(errs.ErrUnavailable, context.DeadlineExceeded),
			expected: 503,
		},
		{name: "other error", err: errors.New("boom"), expected: 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, handlerValidBody)
			ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, tt.expected, rec.Code)
		})
	}
}

func TestHandler_RegisterEmployer_WritesNothingWhenCanceled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "canceled", err: context.Canceled},
		{name: "wrapped canceled", err: fmt.Errorf("save: %w", context.Canceled)},
		{name: "canceled wins over unavailable", err: errors.Join(errs.ErrUnavailable, context.Canceled)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, handlerValidBody)
			ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, 200, rec.Code, "a recorder keeps 200 until the handler writes a status")
			assert.Empty(t, rec.Header())
			assert.Zero(t, rec.Body.Len())
		})
	}
}

func TestHandler_RegisterEmployer_DoesNotLeakErrorDetails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "unavailable", err: fmt.Errorf("%s: %w", handlerLeakMarker, errs.ErrUnavailable)},
		{name: "deadline exceeded", err: fmt.Errorf("%s: %w", handlerLeakMarker, context.DeadlineExceeded)},
		{name: "other error", err: errors.New(handlerLeakMarker + " refused")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, handlerValidBody)
			ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.NotContains(t, rec.Body.String(), handlerLeakMarker)
		})
	}
}

func TestHandler_RegisterEmployer_WritesErrorsAsJSONCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		body           string
		useCaseErr     error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "malformed JSON",
			body:           `{"name":`,
			expectedStatus: 400,
			expectedBody:   `{"errors":[{"code":"invalid_body"}]}`,
		},
		{
			name:           "body over the limit",
			body:           `{"name":"` + strings.Repeat("a", 1048577-len(`{"name":""}`)) + `"}`,
			expectedStatus: 413,
			expectedBody:   `{"errors":[{"code":"body_too_large"}]}`,
		},
		{
			name:           "unavailable",
			body:           handlerValidBody,
			useCaseErr:     errs.ErrUnavailable,
			expectedStatus: 503,
			expectedBody:   `{"errors":[{"code":"unavailable"}]}`,
		},
		{
			name:           "deadline exceeded",
			body:           handlerValidBody,
			useCaseErr:     context.DeadlineExceeded,
			expectedStatus: 504,
			expectedBody:   `{"errors":[{"code":"timeout"}]}`,
		},
		{
			name:           "other error",
			body:           handlerValidBody,
			useCaseErr:     errors.New("boom"),
			expectedStatus: 500,
			expectedBody:   `{"errors":[{"code":"internal_error"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerRegisterRequest(t, tt.body)
			if tt.useCaseErr != nil {
				ts.registerEmployerUseCaseMock.EXPECT().Register(mock.Anything, mock.Anything).Return(nil, tt.useCaseErr).Once()
			}

			// When
			ts.target.RegisterEmployer(rec, req)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}
