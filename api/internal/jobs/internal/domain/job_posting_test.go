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
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/shared/validation"
)

// newDraftArgs holds the arguments of NewDraft that the cases vary.
type newDraftArgs struct {
	title           string
	description     *string
	apply           *domain.ApplyInput
	workTime        *string
	seniority       *string
	locations       []location.Input
	placeTypeByCode map[string]location.PlaceType
	contractOptions []domain.ContractOptionInput
	skills          []string
	knownSkills     map[string]struct{}
	categories      []string
	leafByCode      map[string]bool

	// employerPublicID nil means a valid ID of an employer that exists. Then
	// employer is ignored.
	employerPublicID *string
	employer         *domain.Employer
}

// newDraftEmployer is the employer that a case gets when it names none.
func newDraftEmployer() *domain.Employer {
	return &domain.Employer{ID: "employer-1", PublicID: "emp-1", Name: "Acme"}
}

func newDraftFromArgs(t *testing.T, args newDraftArgs) (*domain.JobPosting, error) {
	t.Helper()

	employerPublicID, employer := "emp-1", newDraftEmployer()
	if args.employerPublicID != nil {
		employerPublicID, employer = *args.employerPublicID, args.employer
	}

	return domain.NewDraft(
		"job-1", "abcdefghjk", args.title, employerPublicID, employer, args.description,
		args.apply, args.workTime, args.seniority, args.locations, args.placeTypeByCode,
		args.contractOptions, args.skills, args.knownSkills, args.categories, args.leafByCode,
	)
}

// newDraftPay is a complete pay input, so a case sets only the amounts.
func newDraftPay(lower, upper string) *pay.Input {
	return &pay.Input{Min: lower, Max: upper, Currency: "PLN", Period: "month", Basis: "gross"}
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
			expected := &domain.JobPosting{ID: "job-1", PublicID: "abcdefghjk", Title: tt.expectedTitle, Status: "draft", EmployerID: "employer-1"}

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

	required := []validation.FieldError{{Field: "title", Code: "required"}}
	tooLong := []validation.FieldError{{Field: "title", Code: "too_long"}}
	invalidCharacters := []validation.FieldError{{Field: "title", Code: "invalid_characters"}}
	tests := []struct {
		name     string
		title    string
		expected []validation.FieldError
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
		{name: "zero width space only is required", title: "\u200b", expected: required},
		{name: "byte order mark and spaces only is required", title: "\ufeff \u200b", expected: required},
		{name: "right-to-left override inside", title: "Go\u202edeveloper", expected: invalidCharacters},
		{name: "line separator inside", title: "Go\u2028developer", expected: invalidCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{title: tt.title})

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_StoresEmployerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		employerPublicID string
	}{
		{name: "plain public ID", employerPublicID: "emp-1"},
		{name: "surrounding whitespace is not an error", employerPublicID: " \temp-1\n "},
		{name: "64 runes is the limit", employerPublicID: strings.Repeat("ł", 64)},
		{name: "whitespace is trimmed before counting", employerPublicID: " " + strings.Repeat("a", 64) + " "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			employer := &domain.Employer{ID: "employer-9", PublicID: "emp-9", Name: "Beta"}

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{
				title:            "Go developer",
				employerPublicID: &tt.employerPublicID,
				employer:         employer,
			})

			// Then
			require.NoError(t, err)
			assert.Equal(t, domain.EmployerID("employer-9"), actual.EmployerID, "NewDraft(%q)", tt.employerPublicID)
		})
	}
}

func TestNewDraft_RejectsEmployerID(t *testing.T) {
	t.Parallel()

	required := []validation.FieldError{{Field: "employerId", Code: "required"}}
	tooLong := []validation.FieldError{{Field: "employerId", Code: "too_long"}}
	invalidCharacters := []validation.FieldError{{Field: "employerId", Code: "invalid_characters"}}
	unknownValue := []validation.FieldError{{Field: "employerId", Code: "unknown_value"}}
	tests := []struct {
		name             string
		employerPublicID string
		employer         *domain.Employer
		expected         []validation.FieldError
	}{
		{name: "empty is required", employerPublicID: "", expected: required},
		{name: "spaces only is required", employerPublicID: "   ", expected: required},
		{name: "tab, newline and no-break space only is required", employerPublicID: "\t\n ", expected: required},
		{name: "zero width space only is required", employerPublicID: "\u200b", expected: required},
		{name: "65 runes is too long", employerPublicID: strings.Repeat("a", 65), expected: tooLong},
		{name: "65 multibyte runes is too long", employerPublicID: strings.Repeat("ł", 65), expected: tooLong},
		{name: "line break inside", employerPublicID: "emp\n1", expected: invalidCharacters},
		{name: "tab inside", employerPublicID: "emp\t1", expected: invalidCharacters},
		{name: "NUL", employerPublicID: "emp\x001", expected: invalidCharacters},
		{name: "invalid UTF-8", employerPublicID: "emp\xff1", expected: invalidCharacters},
		{name: "right-to-left override inside", employerPublicID: "emp\u202e1", expected: invalidCharacters},
		{name: "line separator inside", employerPublicID: "emp\u20281", expected: invalidCharacters},
		{name: "no employer found is unknown", employerPublicID: "emp-9", employer: nil, expected: unknownValue},
		{
			name:             "an employer given for a broken ID is not used",
			employerPublicID: "emp\n1",
			employer:         &domain.Employer{ID: "employer-9", PublicID: "emp-9", Name: "Beta"},
			expected:         invalidCharacters,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{
				title:            "Go developer",
				employerPublicID: &tt.employerPublicID,
				employer:         tt.employer,
			})

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields, "NewDraft(%q)", tt.employerPublicID)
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
				description: new(" Build things.\nWork in a team. "),
				apply:       &domain.ApplyInput{Type: "link", Value: "https://example.com/jobs/1"},
				workTime:    new("full_time"),
				seniority:   new("senior"),
				locations: []location.Input{
					{Code: "PL", WorkModel: "remote"},
					{
						Code: "gn-1", WorkModel: "hybrid", StreetAddress: new(" A Street 1 "),
						HybridAttendance: &location.HybridAttendanceInput{MinDays: new(1), MaxDays: new(2), Period: "week"},
					},
				},
				placeTypeByCode: map[string]location.PlaceType{"PL": "country", "gn-1": "city"},
			},
			expected: domain.JobPosting{
				Description: "Build things.\nWork in a team.",
				Apply:       domain.Apply{Kind: "link", Value: "https://example.com/jobs/1"},
				WorkTime:    "full_time",
				Seniority:   "senior",
				Locations: []location.PostingLocation{
					{Code: "PL", WorkModel: "remote"},
					{
						Code: "gn-1", WorkModel: "hybrid", StreetAddress: "A Street 1",
						HybridAttendance: location.HybridAttendance{MinDays: 1, MaxDays: 2, Period: "week"},
					},
				},
			},
		},
		{
			name:     "blank optional text counts as absent",
			input:    newDraftArgs{description: new("\n\t ")},
			expected: domain.JobPosting{},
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
			expected.EmployerID = "employer-1"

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
		expected []validation.FieldError
	}{
		{
			name: "a broken location is reported beside another broken field",
			input: newDraftArgs{
				description:     new(strings.Repeat("a", 20001)),
				locations:       []location.Input{{Code: "PL", WorkModel: "office"}},
				placeTypeByCode: map[string]location.PlaceType{"PL": "country"},
			},
			expected: []validation.FieldError{
				{Field: "description", Code: "too_long"},
				{Field: "locations[0].code", Code: "not_allowed"},
			},
		},
		{
			name:     "description with a line separator",
			input:    newDraftArgs{description: new("a\u2028b")},
			expected: []validation.FieldError{{Field: "description", Code: "invalid_characters"}},
		},
		{
			name:     "description of 20001 runes is too long",
			input:    newDraftArgs{description: new(strings.Repeat("ł", 20001))},
			expected: []validation.FieldError{{Field: "description", Code: "too_long"}},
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
			var invalid *validation.Error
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
		employerPublicID: new(strings.Repeat("a", 65)),
		description:      new("a\x00b"),
		apply:            &domain.ApplyInput{Type: "link", Value: "http://example.com"},
		workTime:         new("x"),
		seniority:        new("x"),
		locations:        []location.Input{{Code: "PL", WorkModel: "x"}},
		placeTypeByCode:  map[string]location.PlaceType{"PL": "country"},
		contractOptions:  []domain.ContractOptionInput{{Type: "x"}},
	}
	expected := []validation.FieldError{
		{Field: "title", Code: "required"},
		{Field: "employerId", Code: "too_long"},
		{Field: "description", Code: "invalid_characters"},
		{Field: "apply.value", Code: "invalid_format"},
		{Field: "workTime", Code: "unknown_value"},
		{Field: "seniority", Code: "unknown_value"},
		{Field: "locations[0].workModel", Code: "unknown_value"},
		{Field: "contractOptions[0].type", Code: "unknown_value"},
	}

	// When
	_, err := newDraftFromArgs(t, input)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, expected, invalid.Fields)
}

func TestNewDraft_KeepsOptionsWithoutPay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    []domain.ContractOptionInput
		expected []domain.ContractOption
	}{
		{
			name:     "two options keep the order given",
			input:    []domain.ContractOptionInput{{Type: "employment"}, {Type: "b2b"}},
			expected: []domain.ContractOption{{Type: "employment"}, {Type: "b2b"}},
		},
		{
			name: "every contract type is known",
			input: []domain.ContractOptionInput{
				{Type: "internship"}, {Type: "b2b"}, {Type: "specific_task"}, {Type: "employment"}, {Type: "mandate"},
			},
			expected: []domain.ContractOption{
				{Type: "internship"}, {Type: "b2b"}, {Type: "specific_task"}, {Type: "employment"}, {Type: "mandate"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{title: "Go developer", contractOptions: tt.input})

			// Then
			require.NoError(t, err)
			assert.Equal(t, tt.expected, actual.ContractOptions)
		})
	}
}

func TestNewDraft_ConvertsPayToMinorUnits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    pay.Input
		expected pay.Pay
	}{
		{
			name:     "decimal minimum and whole maximum",
			input:    pay.Input{Min: "20000.50", Max: "25000", Currency: "PLN", Period: "month", Basis: "gross"},
			expected: pay.Pay{Min: 2000050, Max: 2500000, Currency: pay.Currency{Code: "PLN", Decimals: 2}, Period: "month", Basis: "gross"},
		},
		{
			name:     "one decimal digit",
			input:    pay.Input{Min: "20000.5", Max: "25000.9", Currency: "EUR", Period: "hour", Basis: "net"},
			expected: pay.Pay{Min: 2000050, Max: 2500090, Currency: pay.Currency{Code: "EUR", Decimals: 2}, Period: "hour", Basis: "net"},
		},
		{
			name:     "smallest amount",
			input:    pay.Input{Min: "0.01", Max: "0.01", Currency: "USD", Period: "day", Basis: "gross"},
			expected: pay.Pay{Min: 1, Max: 1, Currency: pay.Currency{Code: "USD", Decimals: 2}, Period: "day", Basis: "gross"},
		},
		{
			name:     "zero decimals written out",
			input:    pay.Input{Min: "5.00", Max: "7.00", Currency: "GBP", Period: "week", Basis: "net"},
			expected: pay.Pay{Min: 500, Max: 700, Currency: pay.Currency{Code: "GBP", Decimals: 2}, Period: "week", Basis: "net"},
		},
		{
			name:     "leading zeros are ignored",
			input:    pay.Input{Min: "007", Max: "0010.50", Currency: "PLN", Period: "month", Basis: "gross"},
			expected: pay.Pay{Min: 700, Max: 1050, Currency: pay.Currency{Code: "PLN", Decimals: 2}, Period: "month", Basis: "gross"},
		},
		{
			name:     "the ceiling is allowed",
			input:    pay.Input{Min: "1", Max: "100000000.00", Currency: "CHF", Period: "year", Basis: "gross"},
			expected: pay.Pay{Min: 100, Max: 10000000000, Currency: pay.Currency{Code: "CHF", Decimals: 2}, Period: "year", Basis: "gross"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := []domain.ContractOption{{Type: "b2b", Pay: &tt.expected}}

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{
				title:           "Go developer",
				contractOptions: []domain.ContractOptionInput{{Type: "b2b", Pay: &tt.input}},
			})

			// Then
			require.NoError(t, err)
			assert.Equal(t, expected, actual.ContractOptions)
		})
	}
}

func TestNewDraft_AcceptsEqualMinAndMax(t *testing.T) {
	t.Parallel()

	// Given
	expected := []domain.ContractOption{
		{Type: "b2b", Pay: &pay.Pay{Min: 2000000, Max: 2000000, Currency: pay.Currency{Code: "PLN", Decimals: 2}, Period: "month", Basis: "gross"}},
	}

	// When
	actual, err := newDraftFromArgs(t, newDraftArgs{
		title:           "Go developer",
		contractOptions: []domain.ContractOptionInput{{Type: "b2b", Pay: newDraftPay("20000", "20000")}},
	})

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual.ContractOptions)
}

func TestNewDraft_RejectsIncompletePay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    []domain.ContractOptionInput
		expected []validation.FieldError
	}{
		{
			name:  "minimum only",
			input: []domain.ContractOptionInput{{Type: "b2b", Pay: &pay.Input{Min: "20000"}}},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].pay.max", Code: "required"},
				{Field: "contractOptions[0].pay.currency", Code: "required"},
				{Field: "contractOptions[0].pay.period", Code: "required"},
				{Field: "contractOptions[0].pay.basis", Code: "required"},
			},
		},
		{
			name:  "pay given with nothing in it",
			input: []domain.ContractOptionInput{{Type: "b2b", Pay: &pay.Input{}}},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].pay.min", Code: "required"},
				{Field: "contractOptions[0].pay.max", Code: "required"},
				{Field: "contractOptions[0].pay.currency", Code: "required"},
				{Field: "contractOptions[0].pay.period", Code: "required"},
				{Field: "contractOptions[0].pay.basis", Code: "required"},
			},
		},
		{
			name:  "maximum missing with a supported currency",
			input: []domain.ContractOptionInput{{Type: "b2b", Pay: &pay.Input{Min: "1", Currency: "PLN", Period: "hour", Basis: "net"}}},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].pay.max", Code: "required"},
			},
		},
		{
			name:  "everything but the basis",
			input: []domain.ContractOptionInput{{Type: "b2b", Pay: &pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "hour"}}},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].pay.basis", Code: "required"},
			},
		},
		{
			name: "the error names the option's own index",
			input: []domain.ContractOptionInput{
				{Type: "employment", Pay: newDraftPay("1", "2")},
				{Type: "b2b", Pay: &pay.Input{Min: "1", Max: "2", Currency: "PLN", Basis: "net"}},
			},
			expected: []validation.FieldError{
				{Field: "contractOptions[1].pay.period", Code: "required"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{title: "Go developer", contractOptions: tt.input})

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_RejectsBadAmounts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		lower    string
		upper    string
		expected []validation.FieldError
	}{
		{name: "zero minimum", lower: "0", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "out_of_range"}}},
		{name: "zero minimum with decimals", lower: "0.00", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "out_of_range"}}},
		{name: "three decimals in the minimum", lower: "1.234", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "out_of_range"}}},
		{name: "three decimals in the maximum", lower: "1", upper: "100.001", expected: []validation.FieldError{{Field: "contractOptions[0].pay.max", Code: "out_of_range"}}},
		{name: "minimum above the ceiling", lower: "100000000.01", upper: "100000000.01", expected: []validation.FieldError{
			{Field: "contractOptions[0].pay.min", Code: "out_of_range"},
			{Field: "contractOptions[0].pay.max", Code: "out_of_range"},
		}},
		{name: "maximum above the ceiling", lower: "1", upper: "100000000.01", expected: []validation.FieldError{{Field: "contractOptions[0].pay.max", Code: "out_of_range"}}},
		{name: "digits that overflow int64", lower: "99999999999999999999999999", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "out_of_range"}}},
		{name: "maximum below the minimum", lower: "200", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.max", Code: "out_of_range"}}},
		{name: "maximum one cent below the minimum", lower: "100.01", upper: "100.00", expected: []validation.FieldError{{Field: "contractOptions[0].pay.max", Code: "out_of_range"}}},
		{name: "letters in the minimum", lower: "abc", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "letters in the maximum", lower: "1", upper: "abc", expected: []validation.FieldError{{Field: "contractOptions[0].pay.max", Code: "invalid_format"}}},
		{name: "letters in both", lower: "abc", upper: "xyz", expected: []validation.FieldError{
			{Field: "contractOptions[0].pay.min", Code: "invalid_format"},
			{Field: "contractOptions[0].pay.max", Code: "invalid_format"},
		}},
		{name: "minus sign", lower: "-5", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "plus sign", lower: "+5", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "leading space", lower: " 5", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "trailing space", lower: "5", upper: "100 ", expected: []validation.FieldError{{Field: "contractOptions[0].pay.max", Code: "invalid_format"}}},
		{name: "space inside", lower: "1 000", upper: "2000", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "exponent", lower: "1e3", upper: "2000", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "decimal comma", lower: "1,5", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "thousands separator", lower: "1,000.50", upper: "2000", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "two dots", lower: "1.2.3", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "dot without digits after it", lower: "5.", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "dot without digits before it", lower: ".5", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "a dot alone", lower: ".", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "digit that is not ASCII", lower: "٣", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
		{name: "NUL", lower: "1\x00", upper: "100", expected: []validation.FieldError{{Field: "contractOptions[0].pay.min", Code: "invalid_format"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{
				title:           "Go developer",
				contractOptions: []domain.ContractOptionInput{{Type: "b2b", Pay: newDraftPay(tt.lower, tt.upper)}},
			})

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_RejectsBadOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    []domain.ContractOptionInput
		expected []validation.FieldError
	}{
		{
			name: "more options than contract types",
			input: []domain.ContractOptionInput{
				{Type: "b2b"}, {Type: "employment"}, {Type: "mandate"}, {Type: "specific_task"}, {Type: "internship"}, {Type: "b2b"},
			},
			expected: []validation.FieldError{{Field: "contractOptions", Code: "too_long"}},
		},
		{
			name:     "unknown type",
			input:    []domain.ContractOptionInput{{Type: "freelance"}},
			expected: []validation.FieldError{{Field: "contractOptions[0].type", Code: "unknown_value"}},
		},
		{
			name:     "type in capitals",
			input:    []domain.ContractOptionInput{{Type: "B2B"}},
			expected: []validation.FieldError{{Field: "contractOptions[0].type", Code: "unknown_value"}},
		},
		{
			name:     "missing type",
			input:    []domain.ContractOptionInput{{Type: ""}},
			expected: []validation.FieldError{{Field: "contractOptions[0].type", Code: "required"}},
		},
		{
			name:     "repeated type is reported on the repeat",
			input:    []domain.ContractOptionInput{{Type: "b2b"}, {Type: "employment"}, {Type: "b2b"}},
			expected: []validation.FieldError{{Field: "contractOptions[2].type", Code: "duplicate"}},
		},
		{
			name:     "repeated type with different pay",
			input:    []domain.ContractOptionInput{{Type: "employment", Pay: newDraftPay("1", "2")}, {Type: "employment"}},
			expected: []validation.FieldError{{Field: "contractOptions[1].type", Code: "duplicate"}},
		},
		{
			name: "unknown type beside a repeated type",
			input: []domain.ContractOptionInput{
				{Type: "x"}, {Type: "b2b"}, {Type: "b2b"},
			},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].type", Code: "unknown_value"},
				{Field: "contractOptions[2].type", Code: "duplicate"},
			},
		},
		{
			name: "unknown currency",
			input: []domain.ContractOptionInput{
				{Type: "b2b", Pay: &pay.Input{Min: "1", Max: "2", Currency: "JPY", Period: "month", Basis: "net"}},
			},
			expected: []validation.FieldError{{Field: "contractOptions[0].pay.currency", Code: "unknown_value"}},
		},
		{
			name: "amounts are not checked without a supported currency",
			input: []domain.ContractOptionInput{
				{Type: "b2b", Pay: &pay.Input{Min: "1.5", Max: "abc", Currency: "JPY", Period: "month", Basis: "net"}},
			},
			expected: []validation.FieldError{{Field: "contractOptions[0].pay.currency", Code: "unknown_value"}},
		},
		{
			name: "currency in lower case",
			input: []domain.ContractOptionInput{
				{Type: "b2b", Pay: &pay.Input{Min: "1", Max: "2", Currency: "pln", Period: "month", Basis: "net"}},
			},
			expected: []validation.FieldError{{Field: "contractOptions[0].pay.currency", Code: "unknown_value"}},
		},
		{
			name: "unknown period",
			input: []domain.ContractOptionInput{
				{Type: "b2b", Pay: &pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "decade", Basis: "net"}},
			},
			expected: []validation.FieldError{{Field: "contractOptions[0].pay.period", Code: "unknown_value"}},
		},
		{
			name: "unknown basis",
			input: []domain.ContractOptionInput{
				{Type: "b2b", Pay: &pay.Input{Min: "1", Max: "2", Currency: "PLN", Period: "month", Basis: "brutto"}},
			},
			expected: []validation.FieldError{{Field: "contractOptions[0].pay.basis", Code: "unknown_value"}},
		},
		{
			name: "a bad type and bad pay are both reported",
			input: []domain.ContractOptionInput{
				{Type: "x", Pay: &pay.Input{Min: "0", Max: "2", Currency: "PLN", Period: "month", Basis: "net"}},
			},
			expected: []validation.FieldError{
				{Field: "contractOptions[0].type", Code: "unknown_value"},
				{Field: "contractOptions[0].pay.min", Code: "out_of_range"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := newDraftFromArgs(t, newDraftArgs{title: "Go developer", contractOptions: tt.input})

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_KeepsSkillsInOrder(t *testing.T) {
	t.Parallel()

	// Given
	input := newDraftArgs{
		title:       "Go developer",
		skills:      []string{"java", "go"},
		knownSkills: map[string]struct{}{"go": {}, "java": {}},
	}
	expected := []skill.Code{"java", "go"}

	// When
	actual, err := newDraftFromArgs(t, input)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual.Skills)
}

func TestNewDraft_RejectsBadSkills(t *testing.T) {
	t.Parallel()

	// Given
	input := newDraftArgs{
		title:       "Go developer",
		skills:      []string{"go", "nope"},
		knownSkills: map[string]struct{}{"go": {}},
	}
	expected := []validation.FieldError{{Field: "skills[1]", Code: "unknown_value"}}

	// When
	actual, err := newDraftFromArgs(t, input)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, expected, invalid.Fields)
	assert.Nil(t, actual)
}

func TestNewDraft_ReportsSkillErrorsAfterContractOptions(t *testing.T) {
	t.Parallel()

	// Given
	input := newDraftArgs{
		title:           "Go developer",
		contractOptions: []domain.ContractOptionInput{{Type: "x"}},
		skills:          []string{"nope"},
	}
	expected := []validation.FieldError{
		{Field: "contractOptions[0].type", Code: "unknown_value"},
		{Field: "skills[0]", Code: "unknown_value"},
	}

	// When
	_, err := newDraftFromArgs(t, input)

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, expected, invalid.Fields)
}

func TestNewDraft_KeepsCategory(t *testing.T) {
	t.Parallel()

	// Given
	input := newDraftArgs{
		title:      "Go developer",
		categories: []string{"backend"},
		leafByCode: map[string]bool{"backend": true},
	}
	expected := []category.Code{"backend"}

	// When
	actual, err := newDraftFromArgs(t, input)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual.Categories)
}

func TestNewDraft_RejectsBadCategories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		categories []string
		expected   []validation.FieldError
	}{
		{name: "a root", categories: []string{"it"}, expected: []validation.FieldError{{Field: "categories[0]", Code: "not_allowed"}}},
		{name: "an unknown code", categories: []string{"nope"}, expected: []validation.FieldError{{Field: "categories[0]", Code: "unknown_value"}}},
		{name: "two categories", categories: []string{"backend", "frontend"}, expected: []validation.FieldError{{Field: "categories", Code: "too_long"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			input := newDraftArgs{
				title:      "Go developer",
				categories: tt.categories,
				leafByCode: map[string]bool{"it": false, "backend": true, "frontend": true},
			}

			// When
			actual, err := newDraftFromArgs(t, input)

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
			assert.Nil(t, actual)
		})
	}
}

func TestNewDraft_ReportsCategoryErrorsAfterSkills(t *testing.T) {
	t.Parallel()

	// Given
	input := newDraftArgs{
		title:      "Go developer",
		skills:     []string{"nope"},
		categories: []string{"nope"},
	}
	expected := []validation.FieldError{
		{Field: "skills[0]", Code: "unknown_value"},
		{Field: "categories[0]", Code: "unknown_value"},
	}

	// When
	_, err := newDraftFromArgs(t, input)

	// Then
	var invalid *validation.Error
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
	f.Add("Go\u202edeveloper")
	f.Add("\u200b")
	f.Add("Go\u2028developer")
	f.Add("Go\U000E0041")

	f.Fuzz(func(t *testing.T, title string) {
		actual, err := newDraftFromArgs(t, newDraftArgs{title: title})

		if err != nil {
			invalid, ok := errors.AsType[*validation.Error](err)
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
		if strings.ContainsFunc(actual.Title, func(r rune) bool {
			return r == '\u061c' || r == '\u200e' || r == '\u200f' ||
				(r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') ||
				r == '\u2028' || r == '\u2029' || (r >= 0xE0000 && r <= 0xE007F)
		}) {
			t.Fatalf("accepted title has a direction control, a tag or a separator: %q", actual.Title)
		}
	})
}
