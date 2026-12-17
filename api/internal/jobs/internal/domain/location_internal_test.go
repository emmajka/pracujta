package domain

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

// newLocationsTestTypes knows the valid codes of the cases, and generated
// ones: cities c0 to c99 and countries r0 to r99.
func newLocationsTestTypes() map[string]PlaceType {
	types := map[string]PlaceType{
		"gn-1":                  "city",
		"gn-2":                  "city",
		"gn-3":                  "region",
		"PL":                    "country",
		"RO":                    "country",
		"EU":                    "group",
		"001":                   "group",
		strings.Repeat("a", 32): "city",
		strings.Repeat("ł", 32): "city",
	}
	for i := range 100 {
		types[fmt.Sprintf("c%d", i)] = "city"
		types[fmt.Sprintf("r%d", i)] = "country"
	}

	return types
}

// newLocationsTestOffices gives one office in each of the cities c0 to c(n-1).
func newLocationsTestOffices(n int) []LocationInput {
	inputs := make([]LocationInput, n)
	for i := range n {
		inputs[i] = LocationInput{Code: fmt.Sprintf("c%d", i), WorkModel: "office"}
	}

	return inputs
}

// newLocationsTestRemote gives one remote row for each of r0 to r(n-1).
func newLocationsTestRemote(n int) []LocationInput {
	inputs := make([]LocationInput, n)
	for i := range n {
		inputs[i] = LocationInput{Code: fmt.Sprintf("r%d", i), WorkModel: "remote"}
	}

	return inputs
}

func TestNewLocations(t *testing.T) {
	t.Parallel()

	office := func(code string) PostingLocation {
		return PostingLocation{Code: LocationCode(code), WorkModel: "office"}
	}
	officeAt := func(code, street string) PostingLocation {
		return PostingLocation{Code: LocationCode(code), WorkModel: "office", StreetAddress: street}
	}
	remote := func(code string) PostingLocation {
		return PostingLocation{Code: LocationCode(code), WorkModel: "remote"}
	}
	tenOffices := make([]PostingLocation, 10)
	for i := range tenOffices {
		tenOffices[i] = office(fmt.Sprintf("c%d", i))
	}
	fiftyRemote := make([]PostingLocation, 50)
	for i := range fiftyRemote {
		fiftyRemote[i] = remote(fmt.Sprintf("r%d", i))
	}
	var tenSites []LocationInput
	var tenSitesExpected []PostingLocation
	for i := range 5 {
		for _, street := range []string{"A Street 1", "B Street 2"} {
			tenSites = append(tenSites, LocationInput{
				Code: fmt.Sprintf("c%d", i), WorkModel: "office", StreetAddress: new(street),
			})
			tenSitesExpected = append(tenSitesExpected, officeAt(fmt.Sprintf("c%d", i), street))
		}
	}
	// 10 cities with an office, hybrid work and office access each, and 50
	// countries to work from: 80 rows, the most that is allowed.
	fullList := newLocationsTestRemote(50)
	for i := range 10 {
		code := fmt.Sprintf("c%d", i)
		fullList = append(fullList,
			LocationInput{Code: code, WorkModel: "office"},
			LocationInput{Code: code, WorkModel: "hybrid"},
			LocationInput{Code: code, WorkModel: "office_access"},
		)
	}
	tests := []struct {
		name     string
		in       []LocationInput
		expected []PostingLocation
	}{
		{name: "nil is absent", in: nil, expected: nil},
		{name: "empty list is absent", in: []LocationInput{}, expected: nil},
		{
			name:     "office in a city",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office"}},
			expected: []PostingLocation{office("gn-1")},
		},
		{
			name: "hybrid with a range of days",
			in: []LocationInput{{
				Code: "gn-1", WorkModel: "hybrid",
				HybridAttendance: &HybridAttendanceInput{MinDays: new(1), MaxDays: new(2), Period: "week"},
			}},
			expected: []PostingLocation{{
				Code: "gn-1", WorkModel: "hybrid",
				HybridAttendance: HybridAttendance{MinDays: 1, MaxDays: 2, Period: "week"},
			}},
		},
		{
			name:     "hybrid to be agreed",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "hybrid"}},
			expected: []PostingLocation{{Code: "gn-1", WorkModel: "hybrid"}},
		},
		{
			name:     "hybrid with an empty attendance is to be agreed",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "hybrid", HybridAttendance: &HybridAttendanceInput{}}},
			expected: []PostingLocation{{Code: "gn-1", WorkModel: "hybrid"}},
		},
		{
			name: "office access beside a remote row",
			in: []LocationInput{
				{Code: "PL", WorkModel: "remote"},
				{Code: "gn-1", WorkModel: "office_access"},
			},
			expected: []PostingLocation{remote("PL"), {Code: "gn-1", WorkModel: "office_access"}},
		},
		{
			name:     "remote from a country",
			in:       []LocationInput{{Code: "PL", WorkModel: "remote"}},
			expected: []PostingLocation{remote("PL")},
		},
		{
			name:     "remote from a group",
			in:       []LocationInput{{Code: "EU", WorkModel: "remote"}},
			expected: []PostingLocation{remote("EU")},
		},
		{
			name: "the world stands alone among remote rows and may have offices",
			in: []LocationInput{
				{Code: "001", WorkModel: "remote"},
				{Code: "gn-1", WorkModel: "office"},
			},
			expected: []PostingLocation{remote("001"), office("gn-1")},
		},
		{
			name:     "street is trimmed",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office", StreetAddress: new(" A Street 1 ")}},
			expected: []PostingLocation{officeAt("gn-1", "A Street 1")},
		},
		{
			name:     "blank street counts as none",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office", StreetAddress: new("  ")}},
			expected: []PostingLocation{office("gn-1")},
		},
		{
			name:     "street of 200 runes is the limit",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office", StreetAddress: new(strings.Repeat("ł", 200))}},
			expected: []PostingLocation{officeAt("gn-1", strings.Repeat("ł", 200))},
		},
		{
			name: "two offices in one city with different streets",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("B Street 2")},
			},
			expected: []PostingLocation{officeAt("gn-1", "A Street 1"), officeAt("gn-1", "B Street 2")},
		},
		{
			name: "an office and hybrid work at one address",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "hybrid", StreetAddress: new("A Street 1")},
			},
			expected: []PostingLocation{officeAt("gn-1", "A Street 1"), {Code: "gn-1", WorkModel: "hybrid", StreetAddress: "A Street 1"}},
		},
		{
			name: "an office with a street and one without in one city",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
			},
			expected: []PostingLocation{office("gn-1"), officeAt("gn-1", "A Street 1")},
		},
		{
			name: "an office and hybrid work in one city with no street",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "hybrid"},
			},
			expected: []PostingLocation{office("gn-1"), {Code: "gn-1", WorkModel: "hybrid"}},
		},
		{
			name: "the order given is kept",
			in: []LocationInput{
				{Code: "PL", WorkModel: "remote"},
				{Code: "gn-2", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "office"},
			},
			expected: []PostingLocation{remote("PL"), office("gn-2"), office("gn-1")},
		},
		{
			name:     "code of 32 letters is the limit",
			in:       []LocationInput{{Code: strings.Repeat("a", 32), WorkModel: "office"}},
			expected: []PostingLocation{office(strings.Repeat("a", 32))},
		},
		{
			name:     "code of 32 runes is the limit, not 32 bytes",
			in:       []LocationInput{{Code: strings.Repeat("ł", 32), WorkModel: "office"}},
			expected: []PostingLocation{office(strings.Repeat("ł", 32))},
		},
		{name: "10 sites is the limit", in: newLocationsTestOffices(10), expected: tenOffices},
		{name: "a city with two streets is two sites", in: tenSites, expected: tenSitesExpected},
		{name: "50 remote rows is the limit", in: newLocationsTestRemote(50), expected: fiftyRemote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newLocations(tt.in, newLocationsTestTypes())

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}

	t.Run("80 rows is the limit", func(t *testing.T) {
		t.Parallel()

		// When
		actual, problems := newLocations(fullList, newLocationsTestTypes())

		// Then
		assert.Empty(t, problems)
		assert.Len(t, actual, 80)
	})
}

func TestNewLocations_Rejects(t *testing.T) {
	t.Parallel()

	field := func(name, code string) validation.FieldError { return validation.FieldError{Field: name, Code: code} }
	tooLong := []validation.FieldError{{Field: "locations", Code: "too_long"}}
	validAttendance := &HybridAttendanceInput{MinDays: new(2), Period: "week"}
	eightyOneOffices := slices.Repeat([]LocationInput{{Code: "gn-1", WorkModel: "office"}}, 81)
	var twelveSites []LocationInput
	for i := range 6 {
		for _, street := range []string{"A Street 1", "B Street 2"} {
			twelveSites = append(twelveSites, LocationInput{
				Code: fmt.Sprintf("c%d", i), WorkModel: "office", StreetAddress: new(street),
			})
		}
	}
	tests := []struct {
		name     string
		in       []LocationInput
		expected []validation.FieldError
	}{
		// Code.
		{name: "empty code", in: []LocationInput{{Code: "", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "required")}},
		{name: "code of 33 letters", in: []LocationInput{{Code: strings.Repeat("a", 33), WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "too_long")}},
		{name: "code of 33 runes", in: []LocationInput{{Code: strings.Repeat("ł", 33), WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "too_long")}},
		{name: "code with a NUL byte", in: []LocationInput{{Code: "gn\x001", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "invalid_characters")}},
		{name: "code with invalid UTF-8", in: []LocationInput{{Code: "gn\xff", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "invalid_characters")}},
		{name: "code with a line break", in: []LocationInput{{Code: "gn\n1", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "invalid_characters")}},
		{name: "code that no place has", in: []LocationInput{{Code: "gn-404", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "unknown_value")}},
		{name: "code in lowercase", in: []LocationInput{{Code: "pl", WorkModel: "remote"}}, expected: []validation.FieldError{field("locations[0].code", "unknown_value")}},
		{name: "code is not trimmed", in: []LocationInput{{Code: " gn-1", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "unknown_value")}},

		// Work model.
		{name: "empty work model", in: []LocationInput{{Code: "gn-1"}}, expected: []validation.FieldError{field("locations[0].workModel", "required")}},
		{name: "work model outside the set", in: []LocationInput{{Code: "gn-1", WorkModel: "onsite"}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{name: "work model in capitals", in: []LocationInput{{Code: "gn-1", WorkModel: "Office"}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{name: "work model with a trailing space", in: []LocationInput{{Code: "gn-1", WorkModel: "office "}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{name: "unknown work model does not judge the place", in: []LocationInput{{Code: "PL", WorkModel: "moon"}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{
			name:     "code is reported before the work model",
			in:       []LocationInput{{Code: "gn-404", WorkModel: "moon"}},
			expected: []validation.FieldError{field("locations[0].code", "unknown_value"), field("locations[0].workModel", "unknown_value")},
		},

		// The kind of place.
		{name: "office in a country", in: []LocationInput{{Code: "PL", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{name: "office in a region", in: []LocationInput{{Code: "gn-3", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{name: "hybrid work in a group", in: []LocationInput{{Code: "EU", WorkModel: "hybrid"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{
			name:     "office access in a country",
			in:       []LocationInput{{Code: "RO", WorkModel: "remote"}, {Code: "PL", WorkModel: "office_access"}},
			expected: []validation.FieldError{field("locations[1].code", "not_allowed")},
		},
		{name: "remote from a city", in: []LocationInput{{Code: "gn-1", WorkModel: "remote"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{name: "remote from a region", in: []LocationInput{{Code: "gn-3", WorkModel: "remote"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},

		// Street address.
		{name: "street of 201 runes", in: []LocationInput{{Code: "gn-1", WorkModel: "office", StreetAddress: new(strings.Repeat("ł", 201))}}, expected: []validation.FieldError{field("locations[0].streetAddress", "too_long")}},
		{name: "street with a line break", in: []LocationInput{{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street\n1")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "invalid_characters")}},
		{name: "street with a NUL byte", in: []LocationInput{{Code: "gn-1", WorkModel: "office", StreetAddress: new("A\x00Street")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "invalid_characters")}},
		{name: "street on a remote row", in: []LocationInput{{Code: "PL", WorkModel: "remote", StreetAddress: new("A Street 1")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "not_allowed")}},

		// Hybrid attendance.
		{name: "attendance on an office row", in: []LocationInput{{Code: "gn-1", WorkModel: "office", HybridAttendance: &HybridAttendanceInput{}}}, expected: []validation.FieldError{field("locations[0].hybridAttendance", "not_allowed")}},
		{name: "attendance on a remote row", in: []LocationInput{{Code: "PL", WorkModel: "remote", HybridAttendance: validAttendance}}, expected: []validation.FieldError{field("locations[0].hybridAttendance", "not_allowed")}},
		{
			name:     "attendance on an office access row",
			in:       []LocationInput{{Code: "PL", WorkModel: "remote"}, {Code: "gn-1", WorkModel: "office_access", HybridAttendance: validAttendance}},
			expected: []validation.FieldError{field("locations[1].hybridAttendance", "not_allowed")},
		},
		{name: "attendance with an unknown work model reports only the work model", in: []LocationInput{{Code: "gn-1", WorkModel: "moon", HybridAttendance: validAttendance}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{
			name: "hybrid errors carry the row index",
			in: []LocationInput{
				{Code: "gn-2", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "hybrid", HybridAttendance: &HybridAttendanceInput{MinDays: new(0), Period: "week"}},
			},
			expected: []validation.FieldError{field("locations[1].hybridAttendance.minDays", "out_of_range")},
		},

		// Several rows.
		{
			name: "broken rows are reported in row order",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "moon"},
				{Code: "gn-404", WorkModel: "office"},
			},
			expected: []validation.FieldError{field("locations[0].workModel", "unknown_value"), field("locations[1].code", "unknown_value")},
		},
		{
			name:     "same office twice",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office"}},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name:     "same remote row twice",
			in:       []LocationInput{{Code: "PL", WorkModel: "remote"}, {Code: "PL", WorkModel: "remote"}},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name: "same hybrid work at the same street twice",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "hybrid", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "hybrid", StreetAddress: new("A Street 1")},
			},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name: "street is compared after trimming",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "office", StreetAddress: new(" A Street 1 ")},
			},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name:     "a third repeat is a repeat too",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office"}},
			expected: []validation.FieldError{field("locations[1]", "duplicate"), field("locations[2]", "duplicate")},
		},
		{
			name: "a broken row hides the rules across rows",
			in: []LocationInput{
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "moon"},
			},
			expected: []validation.FieldError{field("locations[2].workModel", "unknown_value")},
		},
		{
			name:     "the world with another remote row, world first",
			in:       []LocationInput{{Code: "001", WorkModel: "remote"}, {Code: "PL", WorkModel: "remote"}},
			expected: []validation.FieldError{field("locations[0].code", "not_allowed")},
		},
		{
			name:     "the world with another remote row, world last",
			in:       []LocationInput{{Code: "PL", WorkModel: "remote"}, {Code: "001", WorkModel: "remote"}},
			expected: []validation.FieldError{field("locations[1].code", "not_allowed")},
		},
		{
			name:     "office access without a remote row",
			in:       []LocationInput{{Code: "gn-1", WorkModel: "office_access"}},
			expected: []validation.FieldError{field("locations[0].workModel", "not_allowed")},
		},
		{
			name:     "office access beside an office is not enough",
			in:       []LocationInput{{Code: "gn-2", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office_access"}},
			expected: []validation.FieldError{field("locations[1].workModel", "not_allowed")},
		},

		// Limits.
		{name: "11 sites", in: newLocationsTestOffices(11), expected: tooLong},
		{name: "51 remote rows", in: newLocationsTestRemote(51), expected: tooLong},
		{name: "a city with several streets counts each street", in: twelveSites, expected: tooLong},
		{
			name:     "the limit is reported beside the row errors",
			in:       append(newLocationsTestOffices(11), LocationInput{Code: "c0", WorkModel: "office"}),
			expected: []validation.FieldError{field("locations", "too_long"), field("locations[11]", "duplicate")},
		},
		{name: "81 rows give one error and no row is checked", in: eightyOneOffices, expected: tooLong},
		{name: "a very long list gives one error", in: slices.Repeat([]LocationInput{{Code: "", WorkModel: ""}}, 10000), expected: tooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newLocations(tt.in, newLocationsTestTypes())

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Nil(t, actual)
		})
	}
}
