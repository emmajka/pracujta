package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/shared/validation"
)

// submitCompletePosting is a draft with the eight fields a submit requires.
// Each test gets its own copy, so a case may change it.
func submitCompletePosting() *domain.JobPosting {
	return &domain.JobPosting{
		ID:          "job-1",
		PublicID:    "abcdefghjk",
		Title:       "Go developer",
		Status:      domain.StatusDraft,
		EmployerID:  "employer-1",
		Description: "Build the backend.",
		Apply:       domain.Apply{Kind: domain.ApplyKindLink, Value: "https://example.com/jobs/1"},
		WorkTime:    domain.WorkTimeFull,
		Seniority:   domain.SeniorityJunior,
		Locations: []location.PostingLocation{
			{Code: "gn-1", WorkModel: location.WorkModelOffice},
		},
		ContractOptions: []domain.ContractOption{
			{
				Type: domain.ContractTypeEmployment,
				Pay: &pay.Pay{
					Min:      1000000,
					Max:      2000000,
					Currency: pay.Currency{Code: "PLN", Decimals: 2},
					Period:   pay.PeriodMonth,
					Basis:    pay.BasisGross,
				},
			},
		},
		Skills:     []skill.Code{"go"},
		Categories: []category.Code{"backend"},
	}
}

// submitTitleOnlyPosting is a draft with only what create requires.
func submitTitleOnlyPosting() *domain.JobPosting {
	return &domain.JobPosting{
		ID:         "job-1",
		PublicID:   "abcdefghjk",
		Title:      "Go developer",
		Status:     domain.StatusDraft,
		EmployerID: "employer-1",
	}
}

// submitAllMissing is what a submit reports for submitTitleOnlyPosting.
func submitAllMissing() []validation.FieldError {
	return []validation.FieldError{
		{Field: "description", Code: "required"},
		{Field: "apply", Code: "required"},
		{Field: "workTime", Code: "required"},
		{Field: "seniority", Code: "required"},
		{Field: "locations", Code: "required"},
		{Field: "contractOptions", Code: "required"},
		{Field: "skills", Code: "required"},
		{Field: "categories", Code: "required"},
	}
}

func TestJobPosting_ValidateForSubmit_Complete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(p *domain.JobPosting)
	}{
		{name: "all eight fields set", mutate: func(*domain.JobPosting) {}},
		{
			name: "a contract option without pay",
			mutate: func(p *domain.JobPosting) {
				p.ContractOptions = []domain.ContractOption{{Type: domain.ContractTypeB2B}}
			},
		},
		{
			name: "a hybrid site without days",
			mutate: func(p *domain.JobPosting) {
				p.Locations = []location.PostingLocation{{Code: "gn-1", WorkModel: location.WorkModelHybrid}}
			},
		},
		{
			name: "only a remote row",
			mutate: func(p *domain.JobPosting) {
				p.Locations = []location.PostingLocation{{Code: "PL", WorkModel: location.WorkModelRemote}}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := submitCompletePosting()
			tt.mutate(posting)

			// When
			actual := posting.ValidateForSubmit()

			// Then
			assert.Empty(t, actual)
		})
	}
}

func TestJobPosting_ValidateForSubmit_Missing(t *testing.T) {
	t.Parallel()

	// Given
	posting := submitTitleOnlyPosting()
	expected := submitAllMissing()

	// When
	actual := posting.ValidateForSubmit()

	// Then
	assert.ElementsMatch(t, expected, actual)
}

func TestJobPosting_ValidateForSubmit_OneMissing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		mutate        func(p *domain.JobPosting)
		expectedField string
	}{
		{"description is empty", func(p *domain.JobPosting) { p.Description = "" }, "description"},
		{"apply is empty", func(p *domain.JobPosting) { p.Apply = domain.Apply{} }, "apply"},
		{"apply has no value", func(p *domain.JobPosting) { p.Apply.Value = "" }, "apply"},
		{"apply has no type", func(p *domain.JobPosting) { p.Apply.Kind = "" }, "apply"},
		{"work time is empty", func(p *domain.JobPosting) { p.WorkTime = "" }, "workTime"},
		{"seniority is empty", func(p *domain.JobPosting) { p.Seniority = "" }, "seniority"},
		{"locations is nil", func(p *domain.JobPosting) { p.Locations = nil }, "locations"},
		{
			"locations is an empty list",
			func(p *domain.JobPosting) { p.Locations = []location.PostingLocation{} },
			"locations",
		},
		{"contract options is nil", func(p *domain.JobPosting) { p.ContractOptions = nil }, "contractOptions"},
		{
			"contract options is an empty list",
			func(p *domain.JobPosting) { p.ContractOptions = []domain.ContractOption{} },
			"contractOptions",
		},
		{"skills is nil", func(p *domain.JobPosting) { p.Skills = nil }, "skills"},
		{"skills is an empty list", func(p *domain.JobPosting) { p.Skills = []skill.Code{} }, "skills"},
		{"categories is nil", func(p *domain.JobPosting) { p.Categories = nil }, "categories"},
		{
			"categories is an empty list",
			func(p *domain.JobPosting) { p.Categories = []category.Code{} },
			"categories",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := submitCompletePosting()
			tt.mutate(posting)
			expected := []validation.FieldError{{Field: tt.expectedField, Code: "required"}}

			// When
			actual := posting.ValidateForSubmit()

			// Then
			assert.Equal(t, expected, actual)
		})
	}
}

func TestJobPosting_Submit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		posting         *domain.JobPosting
		expectedStatus  domain.Status
		expectedChanged bool
	}{
		{
			name:            "a complete draft becomes pending review",
			posting:         submitCompletePosting(),
			expectedStatus:  "pending_review",
			expectedChanged: true,
		},
		{
			name: "a pending posting changes nothing",
			posting: func() *domain.JobPosting {
				p := submitCompletePosting()
				p.Status = domain.StatusPendingReview

				return p
			}(),
			expectedStatus:  "pending_review",
			expectedChanged: false,
		},
		{
			name: "a pending posting changes nothing even with missing fields",
			posting: func() *domain.JobPosting {
				p := submitTitleOnlyPosting()
				p.Status = domain.StatusPendingReview

				return p
			}(),
			expectedStatus:  "pending_review",
			expectedChanged: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, actualChanged, err := tt.posting.Submit()

			// Then
			require.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, actual)
			assert.Equal(t, tt.expectedChanged, actualChanged)
		})
	}
}

func TestJobPosting_Submit_RejectsIncompleteDraft(t *testing.T) {
	t.Parallel()

	// Given
	posting := submitTitleOnlyPosting()
	expected := submitAllMissing()

	// When
	actual, actualChanged, err := posting.Submit()

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.ElementsMatch(t, expected, invalid.Fields)
	assert.Equal(t, domain.Status("draft"), actual)
	assert.False(t, actualChanged)
}

func TestJobPosting_Submit_RejectsStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status domain.Status
	}{
		{name: "approved", status: "approved"},
		{name: "rejected", status: "rejected"},
		{name: "published", status: "published"},
		{name: "no status", status: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := submitCompletePosting()
			posting.Status = tt.status

			// When
			actual, actualChanged, err := posting.Submit()

			// Then
			require.ErrorIs(t, err, domain.ErrInvalidTransition)
			assert.Equal(t, tt.status, actual)
			assert.False(t, actualChanged)
		})
	}
}

func TestJobPosting_Submit_DoesNotChangeThePosting(t *testing.T) {
	t.Parallel()

	// Given
	posting := submitCompletePosting()

	// When
	_, _, err := posting.Submit()

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("draft"), posting.Status)
}
