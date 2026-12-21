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
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/port/in"
	portinMocks "pracujta/internal/jobs/internal/port/in/mocks"
	"pracujta/internal/platform/errs"
	"pracujta/internal/shared/validation"
)

const (
	handlerValidBody = `{"title":"Go developer"}`
	// handlerLeakMarker stands for a detail, such as a database host, that must
	// never reach a response.
	handlerLeakMarker = "secret-host"
)

type handlerTest struct {
	createJobPostingUseCaseMock  *portinMocks.CreateJobPostingUseCase
	getJobPostingUseCaseMock     *portinMocks.GetJobPostingUseCase
	submitJobPostingUseCaseMock  *portinMocks.SubmitJobPostingUseCase
	approveJobPostingUseCaseMock *portinMocks.ApproveJobPostingUseCase
	rejectJobPostingUseCaseMock  *portinMocks.RejectJobPostingUseCase

	target *rest.Handler
}

func newHandlerTestSetup(t *testing.T) handlerTest {
	t.Helper()

	createJobPostingUseCaseMock := portinMocks.NewCreateJobPostingUseCase(t)
	getJobPostingUseCaseMock := portinMocks.NewGetJobPostingUseCase(t)
	submitJobPostingUseCaseMock := portinMocks.NewSubmitJobPostingUseCase(t)
	approveJobPostingUseCaseMock := portinMocks.NewApproveJobPostingUseCase(t)
	rejectJobPostingUseCaseMock := portinMocks.NewRejectJobPostingUseCase(t)

	return handlerTest{
		createJobPostingUseCaseMock:  createJobPostingUseCaseMock,
		getJobPostingUseCaseMock:     getJobPostingUseCaseMock,
		submitJobPostingUseCaseMock:  submitJobPostingUseCaseMock,
		approveJobPostingUseCaseMock: approveJobPostingUseCaseMock,
		rejectJobPostingUseCaseMock:  rejectJobPostingUseCaseMock,

		target: rest.NewHandler(
			createJobPostingUseCaseMock,
			getJobPostingUseCaseMock,
			submitJobPostingUseCaseMock,
			approveJobPostingUseCaseMock,
			rejectJobPostingUseCaseMock,
		),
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
	created := &domain.JobPosting{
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
	ts.createJobPostingUseCaseMock.EXPECT().Create(fromRequest, mock.Anything).Return(&domain.JobPosting{}, nil).Once()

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
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, tt.expected).Return(&domain.JobPosting{}, nil).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 201, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_MapsScalarFieldsToCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		expected in.CreateJobPostingCommand
	}{
		{
			name: "all five fields",
			body: `{"title":"Go developer","employerId":"emp-1","description":"First line\nł",` +
				`"apply":{"type":"link","value":"https://example.com/apply"},"workTime":"part_time","seniority":"mid"}`,
			expected: in.CreateJobPostingCommand{
				Title:            "Go developer",
				EmployerPublicID: "emp-1",
				Description:      new("First line\nł"),
				Apply:            &domain.ApplyInput{Type: "link", Value: "https://example.com/apply"},
				WorkTime:         new("part_time"),
				Seniority:        new("mid"),
			},
		},
		{
			name:     "fields left out are nil",
			body:     `{"title":"Go developer","workTime":"full_time"}`,
			expected: in.CreateJobPostingCommand{Title: "Go developer", WorkTime: new("full_time")},
		},
		{
			name: "empty values are passed on",
			body: `{"title":"Go developer","employerId":"","description":"","apply":{},"workTime":"","seniority":""}`,
			expected: in.CreateJobPostingCommand{
				Title:            "Go developer",
				EmployerPublicID: "",
				Description:      new(""),
				Apply:            &domain.ApplyInput{},
				WorkTime:         new(""),
				Seniority:        new(""),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, tt.body)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, tt.expected).Return(&domain.JobPosting{}, nil).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 201, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_MapsLocationsToCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		expected in.CreateJobPostingCommand
	}{
		{
			name: "every field, in order",
			body: `{"title":"Go developer","locations":[` +
				`{"code":"gn-9002","workModel":"hybrid","streetAddress":"ł Street 1",` +
				`"hybridAttendance":{"minDays":1,"maxDays":2,"period":"week"}},` +
				`{"code":"PL","workModel":"remote"}]}`,
			expected: in.CreateJobPostingCommand{
				Title: "Go developer",
				Locations: []location.Input{
					{
						Code:          "gn-9002",
						WorkModel:     "hybrid",
						StreetAddress: new("ł Street 1"),
						HybridAttendance: &location.HybridAttendanceInput{
							MinDays: new(1),
							MaxDays: new(2),
							Period:  "week",
						},
					},
					{Code: "PL", WorkModel: "remote"},
				},
			},
		},
		{
			name: "a location with no fields",
			body: `{"title":"Go developer","locations":[{}]}`,
			expected: in.CreateJobPostingCommand{
				Title:     "Go developer",
				Locations: []location.Input{{}},
			},
		},
		{
			name: "empty values are passed on",
			body: `{"title":"Go developer","locations":[{"streetAddress":"","hybridAttendance":{}}]}`,
			expected: in.CreateJobPostingCommand{
				Title: "Go developer",
				Locations: []location.Input{
					{StreetAddress: new(""), HybridAttendance: &location.HybridAttendanceInput{}},
				},
			},
		},
		{
			name:     "no locations",
			body:     handlerValidBody,
			expected: in.CreateJobPostingCommand{Title: "Go developer"},
		},
		{
			name:     "empty list",
			body:     `{"title":"Go developer","locations":[]}`,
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
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, tt.expected).Return(&domain.JobPosting{}, nil).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 201, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_MapsContractOptionsToCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		expected in.CreateJobPostingCommand
	}{
		{
			name: "every field, in order",
			body: `{"title":"Go developer","contractOptions":[` +
				`{"type":"b2b","pay":{"min":"20000.50","max":"25000","currency":"PLN","period":"month","basis":"net"}},` +
				`{"type":"employment"}]}`,
			expected: in.CreateJobPostingCommand{
				Title: "Go developer",
				ContractOptions: []domain.ContractOptionInput{
					{
						Type: "b2b",
						Pay:  &pay.Input{Min: "20000.50", Max: "25000", Currency: "PLN", Period: "month", Basis: "net"},
					},
					{Type: "employment"},
				},
			},
		},
		{
			name: "an option with no fields",
			body: `{"title":"Go developer","contractOptions":[{}]}`,
			expected: in.CreateJobPostingCommand{
				Title:           "Go developer",
				ContractOptions: []domain.ContractOptionInput{{}},
			},
		},
		{
			name: "empty values are passed on",
			body: `{"title":"Go developer","contractOptions":[{"type":"","pay":{}}]}`,
			expected: in.CreateJobPostingCommand{
				Title:           "Go developer",
				ContractOptions: []domain.ContractOptionInput{{Pay: &pay.Input{}}},
			},
		},
		{
			name: "null pay means no pay",
			body: `{"title":"Go developer","contractOptions":[{"type":"b2b","pay":null}]}`,
			expected: in.CreateJobPostingCommand{
				Title:           "Go developer",
				ContractOptions: []domain.ContractOptionInput{{Type: "b2b"}},
			},
		},
		{
			name:     "no options",
			body:     handlerValidBody,
			expected: in.CreateJobPostingCommand{Title: "Go developer"},
		},
		{
			name:     "empty list",
			body:     `{"title":"Go developer","contractOptions":[]}`,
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
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, tt.expected).Return(&domain.JobPosting{}, nil).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 201, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_Returns422ForEmployerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		code     string
		expected string
	}{
		{name: "missing", code: "required", expected: `{"errors":[{"field":"employerId","code":"required"}]}`},
		{name: "too long", code: "too_long", expected: `{"errors":[{"field":"employerId","code":"too_long"}]}`},
		{
			name:     "control character",
			code:     "invalid_characters",
			expected: `{"errors":[{"field":"employerId","code":"invalid_characters"}]}`,
		},
		{name: "unknown employer", code: "unknown_value", expected: `{"errors":[{"field":"employerId","code":"unknown_value"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, `{"title":"Go developer","employerId":"emp-9"}`)
			err := &validation.Error{Fields: []validation.FieldError{{Field: "employerId", Code: tt.code}}}
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, err).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, 422, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expected, rec.Body.String())
		})
	}
}

func TestHandler_CreateJobPosting_Returns400ForCompanyName(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, `{"title":"Go developer","companyName":"Acme"}`)

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 400, rec.Code)
}

func TestHandler_CreateJobPosting_MapsSkillsToCommand(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, `{"title":"Go developer","skills":["java","go"]}`)
	expected := in.CreateJobPostingCommand{Title: "Go developer", Skills: []string{"java", "go"}}
	ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, expected).Return(&domain.JobPosting{}, nil).Once()

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 201, rec.Code)
}

func TestHandler_CreateJobPosting_Returns422ForBadSkills(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, `{"title":"Go developer","skills":["go","Java","go"]}`)
	err := &validation.Error{Fields: []validation.FieldError{
		{Field: "skills[1]", Code: "invalid_format"},
		{Field: "skills[2]", Code: "duplicate"},
	}}
	ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, err).Once()

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 422, rec.Code)
	assert.JSONEq(t,
		`{"errors":[{"field":"skills[1]","code":"invalid_format"},{"field":"skills[2]","code":"duplicate"}]}`,
		rec.Body.String())
}

func TestHandler_CreateJobPosting_MapsCategoriesToCommand(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, `{"title":"Go developer","categories":["backend"]}`)
	expected := in.CreateJobPostingCommand{Title: "Go developer", Categories: []string{"backend"}}
	ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, expected).Return(&domain.JobPosting{}, nil).Once()

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 201, rec.Code)
}

func TestHandler_CreateJobPosting_Returns422ForBadCategories(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, `{"title":"Go developer","categories":["it"]}`)
	err := &validation.Error{Fields: []validation.FieldError{{Field: "categories[0]", Code: "not_allowed"}}}
	ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, err).Once()

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 422, rec.Code)
	assert.JSONEq(t, `{"errors":[{"field":"categories[0]","code":"not_allowed"}]}`, rec.Body.String())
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
		{name: "unknown field in apply", body: `{"title":"Go developer","apply":{"type":"link","extra":1}}`},
		{name: "unknown field in a location", body: `{"title":"Go developer","locations":[{"code":"PL","extra":1}]}`},
		{
			name: "unknown field in hybrid attendance",
			body: `{"title":"Go developer","locations":[{"hybridAttendance":{"minDays":1,"extra":1}}]}`,
		},
		{name: "unknown field in a contract option", body: `{"title":"Go developer","contractOptions":[{"type":"b2b","extra":1}]}`},
		{name: "unknown field in pay", body: `{"title":"Go developer","contractOptions":[{"pay":{"extra":1}}]}`},
		{name: "wrong type", body: `{"title":1}`},
		{name: "JSON number as the pay minimum", body: `{"title":"Go developer","contractOptions":[{"pay":{"min":20000}}]}`},
		{name: "JSON number as the pay maximum", body: `{"title":"Go developer","contractOptions":[{"pay":{"max":25000.5}}]}`},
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
				ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(&domain.JobPosting{}, nil).Once()
			}

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}

func TestHandler_CreateJobPosting_BodySizeLimitCountsTrailingData(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	req := handlerCreateRequest(t, handlerValidBody+strings.Repeat(" ", 1048576))

	// When
	ts.target.CreateJobPosting(rec, req)

	// Then
	assert.Equal(t, 413, rec.Code)
}

func TestHandler_CreateJobPosting_Returns422WithFieldErrors(t *testing.T) {
	t.Parallel()

	one := &validation.Error{Fields: []validation.FieldError{{Field: "title", Code: "required"}}}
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
			err: &validation.Error{Fields: []validation.FieldError{
				{Field: "title", Code: "too_long"},
				{Field: "employerId", Code: "required"},
			}},
			expected: `{"errors":[{"field":"title","code":"too_long"},{"field":"employerId","code":"required"}]}`,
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
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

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
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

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
		{name: "canceled wins over unavailable", err: errors.Join(errs.ErrUnavailable, context.Canceled)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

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
			req := handlerCreateRequest(t, handlerValidBody)
			ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.NotContains(t, rec.Body.String(), handlerLeakMarker)
		})
	}
}

func TestHandler_CreateJobPosting_WritesErrorsAsJSONCodes(t *testing.T) {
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
			body:           `{"title":`,
			expectedStatus: 400,
			expectedBody:   `{"errors":[{"code":"invalid_body"}]}`,
		},
		{
			name:           "body over the limit",
			body:           `{"title":"` + strings.Repeat("a", 1048577-len(`{"title":""}`)) + `"}`,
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
			req := handlerCreateRequest(t, tt.body)
			if tt.useCaseErr != nil {
				ts.createJobPostingUseCaseMock.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, tt.useCaseErr).Once()
			}

			// When
			ts.target.CreateJobPosting(rec, req)

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}
