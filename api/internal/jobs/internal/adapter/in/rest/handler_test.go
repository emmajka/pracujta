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

	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/app/port/in"
	portinMocks "pracujta/internal/jobs/internal/app/port/in/mocks"
	"pracujta/internal/jobs/internal/domain"
)

const (
	handlerValidBody = `{"title":"Go developer"}`
	// handlerLeakMarker stands for a detail, such as a database host, that must
	// never reach a response.
	handlerLeakMarker = "secret-host"
)

// handlerUnavailableError is a dependency error that reports itself as
// unavailable, like a failed database connection.
type handlerUnavailableError struct{}

func (handlerUnavailableError) Error() string     { return "dependency unreachable" }
func (handlerUnavailableError) Unavailable() bool { return true }

type handlerTest struct {
	createJobPostingUseCaseMock *portinMocks.CreateJobPostingUseCase

	target *rest.Handler
}

func newHandlerTestSetup(t *testing.T) handlerTest {
	t.Helper()

	createJobPostingUseCaseMock := portinMocks.NewCreateJobPostingUseCase(t)

	return handlerTest{
		createJobPostingUseCaseMock: createJobPostingUseCaseMock,

		target: rest.NewHandler(createJobPostingUseCaseMock),
	}
}

func handlerCreateRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs", strings.NewReader(body))
}

func TestHandler_CreateJobPosting_Returns201WithPublicIDAndStatus(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, `{"title":"  Go developer "}`)
	created := domain.JobPosting{
		ID:       "11111111-1111-1111-1111-111111111111",
		PublicID: "abcdefghjk",
		Title:    "Go developer",
		Status:   "draft",
	}
	ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 201, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"id":"abcdefghjk","title":"Go developer","status":"draft"}`, rec.Body.String())
}

func TestHandler_CreateJobPosting_PassesRequestContextToUseCase(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)
	type ctxKey struct{}

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, handlerValidBody)
	req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, "request"))
	fromRequest := mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(ctxKey{}) == "request" })
	ts.createJobPostingUseCaseMock.EXPECT().Create(fromRequest, mock.Anything).Return(domain.JobPosting{}, nil).Once()

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 201, rec.Code)
}

func TestHandler_CreateJobPosting_MapsRequestToCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		expected in.CreateJobPostingCommand
	}{
		{
			name: "all fields",
			body: `{
				"title":"Go developer",
				"employerName":"Acme",
				"workplaceType":"remote",
				"locations":[{"country":"PL","city":"ł"},{"country":"DE","city":"Berlin"}],
				"seniority":"senior",
				"employmentType":["b2b","uop"],
				"pay":[
					{"contractType":"b2b","min":"20000","max":"30000","currency":"PLN","period":"month"},
					{"contractType":"uop","min":"15000","max":"22000","currency":"EUR","period":"year"}
				],
				"language":"pl",
				"tags":["go","sql"]
			}`,
			expected: in.CreateJobPostingCommand{
				Title:         "Go developer",
				EmployerName:  "Acme",
				WorkplaceType: "remote",
				Locations: []in.CreateJobPostingLocation{
					{Country: "PL", City: "ł"},
					{Country: "DE", City: "Berlin"},
				},
				Seniority:      "senior",
				EmploymentType: []string{"b2b", "uop"},
				Pay: []in.CreateJobPostingPay{
					{ContractType: "b2b", Min: "20000", Max: "30000", Currency: "PLN", Period: "month"},
					{ContractType: "uop", Min: "15000", Max: "22000", Currency: "EUR", Period: "year"},
				},
				Language: "pl",
				Tags:     []string{"go", "sql"},
			},
		},
		{
			name:     "title only",
			body:     handlerValidBody,
			expected: in.CreateJobPostingCommand{Title: "Go developer"},
		},
		{
			name:     "newline after the JSON is accepted",
			body:     handlerValidBody + "\n",
			expected: in.CreateJobPostingCommand{Title: "Go developer"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, tt.body)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, tt.expected).Return(domain.JobPosting{}, nil).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 201, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_RejectsInvalidBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `{"title":`},
		{name: "empty body", body: ``},
		{name: "unknown field", body: `{"title":"Go developer","salary":1}`},
		{name: "wrong type", body: `{"title":1}`},
		{name: "second JSON document", body: handlerValidBody + handlerValidBody},
		{name: "text after the JSON", body: handlerValidBody + ` x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, tt.body)

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 400, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_BodySizeLimit(t *testing.T) {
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
			req := handlerCreateRequest(t, `{"title":"`+strings.Repeat("a", tt.size-len(`{"title":""}`))+`"}`)
			if tt.expectedStatus == 201 {
				ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(domain.JobPosting{}, nil).Once()
			}

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_Returns422WithFieldErrors(t *testing.T) {
	t.Parallel()

	one := &domain.ValidationError{Fields: []domain.FieldError{{Field: "title", Code: "required"}}}
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "one field",
			err:      one,
			expected: `{"errors":[{"field":"title","code":"required"}]}`,
		},
		{
			name: "several fields keep their order",
			err: &domain.ValidationError{Fields: []domain.FieldError{
				{Field: "title", Code: "too_long"},
				{Field: "employerName", Code: "required"},
			}},
			expected: `{"errors":[{"field":"title","code":"too_long"},{"field":"employerName","code":"required"}]}`,
		},
		{
			name:     "wrapped validation error",
			err:      fmt.Errorf("create: %w", one),
			expected: `{"errors":[{"field":"title","code":"required"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(domain.JobPosting{}, tt.err).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 422, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}

func TestHandler_CreateJobPosting_MapsUseCaseErrorToStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{name: "unavailable", err: handlerUnavailableError{}, expected: 503},
		{name: "wrapped unavailable", err: fmt.Errorf("save: %w", handlerUnavailableError{}), expected: 503},
		{name: "deadline exceeded", err: context.DeadlineExceeded, expected: 504},
		{name: "wrapped deadline exceeded", err: fmt.Errorf("save: %w", context.DeadlineExceeded), expected: 504},
		{
			name:     "unavailable wins over deadline exceeded",
			err:      errors.Join(handlerUnavailableError{}, context.DeadlineExceeded),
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
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(domain.JobPosting{}, tt.err).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, tt.expected, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_WritesNothingWhenCanceled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "canceled", err: context.Canceled},
		{name: "wrapped canceled", err: fmt.Errorf("save: %w", context.Canceled)},
		{name: "canceled wins over unavailable", err: errors.Join(handlerUnavailableError{}, context.Canceled)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(domain.JobPosting{}, tt.err).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 200, rec.Code, "a recorder keeps 200 until the handler writes a status")
			assert.Empty(t, rec.Header())
			assert.Zero(t, rec.Body.Len())
		})
	}
}

func TestHandler_CreateJobPosting_DoesNotLeakErrorDetails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "unavailable", err: fmt.Errorf("%s: %w", handlerLeakMarker, handlerUnavailableError{})},
		{name: "deadline exceeded", err: fmt.Errorf("%s: %w", handlerLeakMarker, context.DeadlineExceeded)},
		{name: "other error", err: errors.New(handlerLeakMarker + " refused")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(domain.JobPosting{}, tt.err).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.NotContains(t, rec.Body.String(), handlerLeakMarker)
		})
	}
}
