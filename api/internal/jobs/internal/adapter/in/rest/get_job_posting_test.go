package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/platform/errs"
)

func handlerGetRequest(t *testing.T) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/abcdefghjk", nil)
	req.SetPathValue("id", "abcdefghjk")

	return req
}

func TestHandler_GetJobPosting_Returns200WithEveryField(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	stored := &domain.JobPosting{
		ID:          "11111111-1111-1111-1111-111111111111",
		PublicID:    "abcdefghjk",
		Title:       "Go developer",
		Status:      "draft",
		Rev:         3,
		EmployerID:  "0190a000-0000-7000-8000-00000000e001",
		Description: "First line\nł",
		Apply:       domain.Apply{Kind: domain.ApplyKindLink, Value: "https://example.com/apply"},
		WorkTime:    domain.WorkTimeFull,
		Seniority:   domain.SenioritySenior,
		Locations: []location.PostingLocation{
			{
				Code:             "wroclaw",
				WorkModel:        location.WorkModelHybrid,
				StreetAddress:    "Rynek 1",
				HybridAttendance: location.HybridAttendance{MinDays: 2, MaxDays: 3, Period: location.HybridPeriodWeek},
			},
			{Code: "PL", WorkModel: location.WorkModelRemote},
		},
		ContractOptions: []domain.ContractOption{
			{
				Type: domain.ContractTypeB2B,
				Pay: &pay.Pay{
					Min:      2000050,
					Max:      3000000,
					Currency: pay.NewCurrency("PLN"),
					Period:   pay.PeriodMonth,
					Basis:    pay.BasisNet,
				},
			},
			{Type: domain.ContractTypeEmployment},
		},
		Skills:     []skill.Code{"java", "go"},
		Categories: []category.Code{"backend"},
	}
	ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, domain.JobPostingPublicID("abcdefghjk")).
		Return(&domain.JobPostingView{Posting: stored, Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"}}, nil).Once()

	// When
	ts.target.GetJobPosting(rec, handlerGetRequest(t))

	// Then
	assert.Equal(t, 200, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{
		"id": "abcdefghjk",
		"status": "draft",
		"rev": 3,
		"rejection": null,
		"title": "Go developer",
		"employer": {"id": "cccccccccc", "name": "Acme ł"},
		"description": "First line\nł",
		"apply": {"type": "link", "value": "https://example.com/apply"},
		"workTime": "full_time",
		"seniority": "senior",
		"locations": [
			{
				"code": "wroclaw",
				"workModel": "hybrid",
				"streetAddress": "Rynek 1",
				"hybridAttendance": {"minDays": 2, "maxDays": 3, "period": "week"}
			},
			{"code": "PL", "workModel": "remote", "streetAddress": null, "hybridAttendance": null}
		],
		"contractOptions": [
			{
				"type": "b2b",
				"pay": {"min": "20000.50", "max": "30000.00", "currency": "PLN", "period": "month", "basis": "net"}
			},
			{"type": "employment", "pay": null}
		],
		"skills": ["java", "go"],
		"categories": ["backend"]
	}`, rec.Body.String())
	assert.NotContains(t, rec.Body.String(), string(stored.ID))
}

func TestHandler_GetJobPosting_Returns200WithNulls(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	stored := &domain.JobPosting{
		PublicID: "abcdefghjk",
		Title:    "Go developer",
		Status:   "draft",
		Rev:      1,
	}
	ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(&domain.JobPostingView{Posting: stored, Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"}}, nil).Once()

	// When
	ts.target.GetJobPosting(rec, handlerGetRequest(t))

	// Then
	assert.Equal(t, 200, rec.Code)
	assert.JSONEq(t, `{
		"id": "abcdefghjk",
		"status": "draft",
		"rev": 1,
		"rejection": null,
		"title": "Go developer",
		"employer": {"id": "cccccccccc", "name": "Acme ł"},
		"description": null,
		"apply": null,
		"workTime": null,
		"seniority": null,
		"locations": [],
		"contractOptions": [],
		"skills": [],
		"categories": []
	}`, rec.Body.String())
}

func TestHandler_GetJobPosting_WritesHybridAttendanceAsSent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		attendance location.HybridAttendance
		expected   string
	}{
		{name: "to be agreed", expected: `null`},
		{
			name:       "one number",
			attendance: location.HybridAttendance{MinDays: 3, Period: location.HybridPeriodMonth},
			expected:   `{"minDays": 3, "maxDays": null, "period": "month"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			stored := &domain.JobPosting{
				PublicID: "abcdefghjk",
				Title:    "Go developer",
				Status:   "draft",
				Rev:      1,
				Locations: []location.PostingLocation{
					{Code: "wroclaw", WorkModel: location.WorkModelHybrid, HybridAttendance: tt.attendance},
				},
			}
			ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(&domain.JobPostingView{Posting: stored, Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"}}, nil).Once()

			// When
			ts.target.GetJobPosting(rec, handlerGetRequest(t))

			// Then
			assert.Equal(t, 200, rec.Code)
			assert.JSONEq(t, `{
				"id": "abcdefghjk",
				"status": "draft",
				"rev": 1,
				"rejection": null,
				"title": "Go developer",
				"employer": {"id": "cccccccccc", "name": "Acme ł"},
				"description": null,
				"apply": null,
				"workTime": null,
				"seniority": null,
				"locations": [{
					"code": "wroclaw",
					"workModel": "hybrid",
					"streetAddress": null,
					"hybridAttendance": `+tt.expected+`
				}],
				"contractOptions": [],
				"skills": [],
				"categories": []
			}`, rec.Body.String())
		})
	}
}

func TestHandler_GetJobPosting_PassesRequestContextToUseCase(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)
	type ctxKey struct{}

	// Given
	rec := httptest.NewRecorder()
	req := handlerGetRequest(t)
	req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, "request"))
	fromRequest := mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(ctxKey{}) == "request" })
	ts.getJobPostingUseCaseMock.EXPECT().Get(fromRequest, mock.Anything).Return(&domain.JobPostingView{Posting: &domain.JobPosting{}}, nil).Once()

	// When
	ts.target.GetJobPosting(rec, req)

	// Then
	assert.Equal(t, 200, rec.Code)
}

func TestHandler_GetJobPosting_Returns404ForUnknownID(t *testing.T) {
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
			ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.GetJobPosting(rec, handlerGetRequest(t))

			// Then
			assert.Equal(t, 404, rec.Code)
		})
	}
}

func TestHandler_GetJobPosting_MapsErrorsToStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{name: "unavailable", err: fmt.Errorf("%s: %w", handlerLeakMarker, errs.ErrUnavailable), expected: 503},
		{name: "deadline exceeded", err: fmt.Errorf("%s: %w", handlerLeakMarker, context.DeadlineExceeded), expected: 504},
		{
			name:     "unavailable wins over deadline exceeded",
			err:      errors.Join(errs.ErrUnavailable, context.DeadlineExceeded),
			expected: 503,
		},
		{name: "other error", err: errors.New(handlerLeakMarker + " refused"), expected: 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.GetJobPosting(rec, handlerGetRequest(t))

			// Then
			assert.Equal(t, tt.expected, rec.Code)
			assert.NotContains(t, rec.Body.String(), handlerLeakMarker)
		})
	}
}

func TestHandler_GetJobPosting_WritesNothingWhenCanceled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "canceled", err: context.Canceled},
		{name: "wrapped canceled", err: fmt.Errorf("get job posting: %w", context.Canceled)},
		{name: "canceled wins over unavailable", err: errors.Join(errs.ErrUnavailable, context.Canceled)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newHandlerTestSetup(t)

			// Given
			rec := httptest.NewRecorder()
			ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.GetJobPosting(rec, handlerGetRequest(t))

			// Then
			assert.Equal(t, 200, rec.Code, "a recorder keeps 200 until the handler writes a status")
			assert.Empty(t, rec.Header())
			assert.Zero(t, rec.Body.Len())
		})
	}
}

func TestHandler_GetJobPosting_WritesErrorsAsJSONCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		err            error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "not found",
			err:            domain.ErrJobPostingNotFound,
			expectedStatus: 404,
			expectedBody:   `{"errors":[{"code":"not_found"}]}`,
		},
		{
			name:           "unavailable",
			err:            errs.ErrUnavailable,
			expectedStatus: 503,
			expectedBody:   `{"errors":[{"code":"unavailable"}]}`,
		},
		{
			name:           "deadline exceeded",
			err:            context.DeadlineExceeded,
			expectedStatus: 504,
			expectedBody:   `{"errors":[{"code":"timeout"}]}`,
		},
		{
			name:           "other error",
			err:            errors.New("boom"),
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
			ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(nil, tt.err).Once()

			// When
			ts.target.GetJobPosting(rec, handlerGetRequest(t))

			// Then
			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}

func TestHandler_GetJobPosting_Returns200WithEmployer(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	stored := &domain.JobPosting{
		PublicID:   "abcdefghjk",
		Title:      "Go developer",
		Status:     "draft",
		EmployerID: "0190a000-0000-7000-8000-00000000e001",
	}
	ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(&domain.JobPostingView{Posting: stored, Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"}}, nil).Once()

	// When
	ts.target.GetJobPosting(rec, handlerGetRequest(t))

	// Then
	assert.Equal(t, 200, rec.Code)
	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.JSONEq(t, `{"id": "cccccccccc", "name": "Acme ł"}`, string(body["employer"]))
	assert.NotContains(t, body, "companyName")
	assert.NotContains(t, rec.Body.String(), "0190a000-0000-7000-8000-00000000e001")
}

func TestHandler_GetJobPosting_Returns200WithRejection(t *testing.T) {
	t.Parallel()
	ts := newHandlerTestSetup(t)

	// Given
	rec := httptest.NewRecorder()
	stored := &domain.JobPosting{PublicID: "abcdefghjk", Title: "Go developer", Status: "draft", Rev: 2}
	view := &domain.JobPostingView{
		Posting:  stored,
		Employer: domain.EmployerSummary{PublicID: "cccccccccc", Name: "Acme ł"},
		Rejection: &domain.Rejection{
			Reason:     "Pay is missing.\nAdd a range.",
			RejectedAt: time.Date(2026, 12, 21, 10, 30, 0, 0, time.FixedZone("CET", 3600)),
		},
	}
	ts.getJobPostingUseCaseMock.EXPECT().Get(mock.Anything, mock.Anything).Return(view, nil).Once()

	// When
	ts.target.GetJobPosting(rec, handlerGetRequest(t))

	// Then
	assert.Equal(t, 200, rec.Code)
	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.JSONEq(t, `2`, string(body["rev"]))
	assert.JSONEq(t, `{"reason": "Pay is missing.\nAdd a range.", "rejectedAt": "2026-12-21T09:30:00Z"}`,
		string(body["rejection"]))
}
