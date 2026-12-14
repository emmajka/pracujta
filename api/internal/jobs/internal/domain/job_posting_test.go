package domain_test

import (
	"errors"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
)

// newDraftArgs holds the arguments of NewDraft that the cases vary.
type newDraftArgs struct {
	title            string
	companyName      *string
	description      *string
	apply            *domain.ApplyInput
	workTime         *string
	workModels       []string
	hybridAttendance *domain.HybridAttendanceInput
}

func newDraftFromArgs(t *testing.T, args newDraftArgs) (*domain.JobPosting, error) {
	t.Helper()

	return domain.NewDraft(
		"job-1", "abcdefghjk", args.title, args.companyName, args.description,
		args.apply, args.workTime, args.workModels, args.hybridAttendance,
	)
}

func TestNewDraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		title         string
		expectedTitle string
	}{
		{name: "plain title", title: "Go developer", expectedTitle: "Go developer"},
		{name: "surrounding whitespace is trimmed", title: " \tGo developer\n ", expectedTitle: "Go developer"},
		{name: "inner spaces are kept", title: "Go   developer", expectedTitle: "Go   developer"},
		{name: "200 runes is the limit", title: strings.Repeat("a", 200), expectedTitle: strings.Repeat("a", 200)},
		{name: "runes are counted, not bytes", title: strings.Repeat("ł", 200), expectedTitle: strings.Repeat("ł", 200)},
		{name: "whitespace is trimmed before counting", title: " " + strings.Repeat("a", 200) + " ", expectedTitle: strings.Repeat("a", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := &domain.JobPosting{ID: "job-1", PublicID: "abcdefghjk", Title: tt.expectedTitle, Status: "draft"}

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{title: tt.title})

			// Then
			require.NoError(t, err)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestNewDraft_Rejects(t *testing.T) {
	t.Parallel()

	required := []domain.FieldError{{Field: "title", Code: "required"}}
	tooLong := []domain.FieldError{{Field: "title", Code: "too_long"}}
	invalidCharacters := []domain.FieldError{{Field: "title", Code: "invalid_characters"}}
	tests := []struct {
		name     string
		title    string
		expected []domain.FieldError
	}{
		{name: "empty title is required", title: "", expected: required},
		{name: "spaces only is required", title: "   ", expected: required},
		{name: "tab, newline and no-break space only is required", title: "\t\n ", expected: required},
		{name: "201 runes is too long", title: strings.Repeat("a", 201), expected: tooLong},
		{name: "201 multibyte runes is too long", title: strings.Repeat("ł", 201), expected: tooLong},
		{name: "line break inside", title: "Go\ndeveloper", expected: invalidCharacters},
		{name: "tab inside", title: "Go\tdeveloper", expected: invalidCharacters},
		{name: "carriage return inside", title: "Go\rdeveloper", expected: invalidCharacters},
		{name: "NUL", title: "Go\x00developer", expected: invalidCharacters},
		{name: "delete character", title: "Go\x7fdeveloper", expected: invalidCharacters},
		{name: "invalid UTF-8", title: "Go\xffdeveloper", expected: invalidCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{title: tt.title})

			// Then
			var invalid *domain.ValidationError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_OptionalFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    newDraftArgs
		expected domain.JobPosting
	}{
		{name: "optional fields absent", input: newDraftArgs{}, expected: domain.JobPosting{}},
		{
			name: "all fields",
			input: newDraftArgs{
				companyName:      new(" Acme "),
				description:      new(" Build things.\nWork in a team. "),
				apply:            &domain.ApplyInput{Type: "link", Value: "https://example.com/jobs/1"},
				workTime:         new("full_time"),
				workModels:       []string{"remote", "hybrid"},
				hybridAttendance: &domain.HybridAttendanceInput{Type: "schedule", Days: new(2), Period: "week"},
			},
			expected: domain.JobPosting{
				CompanyName: "Acme",
				Description: "Build things.\nWork in a team.",
				Apply:       domain.Apply{Kind: "link", Value: "https://example.com/jobs/1"},
				WorkTime:    "full_time",
				WorkModels:  []domain.WorkModel{"remote", "hybrid"},
				HybridAttendance: domain.HybridAttendance{
					Kind: "schedule", Days: 2, Period: "week",
				},
			},
		},
		{
			name:     "blank optional text counts as absent",
			input:    newDraftArgs{companyName: new("  "), description: new("\n\t ")},
			expected: domain.JobPosting{},
		},
		{
			name:  "hybrid attendance without work models",
			input: newDraftArgs{hybridAttendance: &domain.HybridAttendanceInput{Type: "agreed"}},
			expected: domain.JobPosting{
				HybridAttendance: domain.HybridAttendance{Kind: "agreed"},
			},
		},
		{
			name:     "office work without hybrid attendance",
			input:    newDraftArgs{workModels: []string{"office"}},
			expected: domain.JobPosting{WorkModels: []domain.WorkModel{"office"}},
		},
		{
			name:     "company name of 200 runes is the limit",
			input:    newDraftArgs{companyName: new(strings.Repeat("ł", 200))},
			expected: domain.JobPosting{CompanyName: strings.Repeat("ł", 200)},
		},
		{
			name:     "description of 20000 runes is the limit",
			input:    newDraftArgs{description: new(strings.Repeat("ł", 20000))},
			expected: domain.JobPosting{Description: strings.Repeat("ł", 20000)},
		},
		{
			name:     "description keeps line breaks and tabs",
			input:    newDraftArgs{description: new("a\r\nb\tc")},
			expected: domain.JobPosting{Description: "a\r\nb\tc"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			input := tt.input
			input.title = "Go developer"
			expected := tt.expected
			expected.ID, expected.PublicID, expected.Title, expected.Status = "job-1", "abcdefghjk", "Go developer", "draft"

			// When
			actual, err := newDraftFromArgs(t, input)

			// Then
			require.NoError(t, err)
			assert.Equal(t, &expected, actual)
		})
	}
}

func TestNewDraft_RejectsOptionalFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    newDraftArgs
		expected []domain.FieldError
	}{
		{
			name: "hybrid attendance for office work only",
			input: newDraftArgs{
				workModels:       []string{"office"},
				hybridAttendance: &domain.HybridAttendanceInput{Type: "schedule", Days: new(2), Period: "week"},
			},
			expected: []domain.FieldError{{Field: "hybridAttendance", Code: "not_allowed"}},
		},
		{
			name: "hybrid attendance for remote and office work",
			input: newDraftArgs{
				workModels:       []string{"remote", "office"},
				hybridAttendance: &domain.HybridAttendanceInput{Type: "schedule", Days: new(2), Period: "week"},
			},
			expected: []domain.FieldError{{Field: "hybridAttendance", Code: "not_allowed"}},
		},
		{
			name: "agreed attendance for remote work only",
			input: newDraftArgs{
				workModels:       []string{"remote"},
				hybridAttendance: &domain.HybridAttendanceInput{Type: "agreed"},
			},
			expected: []domain.FieldError{{Field: "hybridAttendance", Code: "not_allowed"}},
		},
		{
			name: "attendance with a bad work model reports only the work model",
			input: newDraftArgs{
				workModels:       []string{"office", "moon"},
				hybridAttendance: &domain.HybridAttendanceInput{Type: "agreed"},
			},
			expected: []domain.FieldError{{Field: "workModels[1]", Code: "unknown_value"}},
		},
		{
			name: "attendance conflict is reported beside another broken field",
			input: newDraftArgs{
				companyName:      new(strings.Repeat("a", 201)),
				workModels:       []string{"office"},
				hybridAttendance: &domain.HybridAttendanceInput{Type: "agreed"},
			},
			expected: []domain.FieldError{
				{Field: "companyName", Code: "too_long"},
				{Field: "hybridAttendance", Code: "not_allowed"},
			},
		},
		{
			name:     "company name of 201 runes is too long",
			input:    newDraftArgs{companyName: new(strings.Repeat("ł", 201))},
			expected: []domain.FieldError{{Field: "companyName", Code: "too_long"}},
		},
		{
			name:     "company name with a line break",
			input:    newDraftArgs{companyName: new("Acme\nLtd")},
			expected: []domain.FieldError{{Field: "companyName", Code: "invalid_characters"}},
		},
		{
			name:     "company name with a tab",
			input:    newDraftArgs{companyName: new("Acme\tLtd")},
			expected: []domain.FieldError{{Field: "companyName", Code: "invalid_characters"}},
		},
		{
			name:     "description of 20001 runes is too long",
			input:    newDraftArgs{description: new(strings.Repeat("ł", 20001))},
			expected: []domain.FieldError{{Field: "description", Code: "too_long"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			input := tt.input
			input.title = "Go developer"

			// When
			actual, err := newDraftFromArgs(t, input)

			// Then
			var invalid *domain.ValidationError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_ReportsEveryBrokenRuleInFieldOrder(t *testing.T) {
	t.Parallel()

	// Given
	input := newDraftArgs{
		companyName:      new(strings.Repeat("a", 201)),
		description:      new("a\x00b"),
		apply:            &domain.ApplyInput{Type: "link", Value: "http://example.com"},
		workTime:         new("x"),
		workModels:       []string{"x"},
		hybridAttendance: &domain.HybridAttendanceInput{Type: "x"},
	}
	expected := []domain.FieldError{
		{Field: "title", Code: "required"},
		{Field: "companyName", Code: "too_long"},
		{Field: "description", Code: "invalid_characters"},
		{Field: "apply.value", Code: "invalid_format"},
		{Field: "workTime", Code: "unknown_value"},
		{Field: "workModels[0]", Code: "unknown_value"},
		{Field: "hybridAttendance.type", Code: "unknown_value"},
	}

	// When
	_, err := newDraftFromArgs(t, input)

	// Then
	var invalid *domain.ValidationError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, expected, invalid.Fields)
}

func FuzzNewDraft(f *testing.F) {
	f.Add("Go developer")
	f.Add(" \tGo developer\n ")
	f.Add("Go\ndeveloper")
	f.Add("Go\x00developer")
	f.Add("Go\xffdeveloper")
	f.Add("")
	f.Add(strings.Repeat("a", 201))

	f.Fuzz(func(t *testing.T, title string) {
		actual, err := newDraftFromArgs(t, newDraftArgs{title: title})

		if err != nil {
			invalid, ok := errors.AsType[*domain.ValidationError](err)
			if !ok || actual != nil || len(invalid.Fields) != 1 || invalid.Fields[0].Field != "title" {
				t.Fatalf("a refused %q gave %v and %v", title, actual, err)
			}

			return
		}
		if actual.Title == "" || actual.Title != strings.TrimSpace(title) {
			t.Fatalf("accepted title %q was stored as %q", title, actual.Title)
		}
		if !utf8.ValidString(actual.Title) || utf8.RuneCountInString(actual.Title) > 200 {
			t.Fatalf("accepted title is not valid UTF-8 within the limit: %q", actual.Title)
		}
		if strings.ContainsFunc(actual.Title, unicode.IsControl) {
			t.Fatalf("accepted title has a control character: %q", actual.Title)
		}
	})
}
