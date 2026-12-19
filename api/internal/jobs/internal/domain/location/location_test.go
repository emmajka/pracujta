package location_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/validation"
)

func TestLocationCodes(t *testing.T) {
	t.Parallel()

	inputs := func(codes ...string) []location.Input {
		in := make([]location.Input, len(codes))
		for i, code := range codes {
			in[i] = location.Input{Code: code, WorkModel: "office"}
		}

		return in
	}
	eighty := make([]string, 80)
	for i := range eighty {
		eighty[i] = fmt.Sprintf("c%d", i)
	}
	tests := []struct {
		name     string
		in       []location.Input
		expected []string
	}{
		{name: "nil gives none", in: nil, expected: nil},
		{name: "empty list gives none", in: []location.Input{}, expected: nil},
		{name: "codes keep their order", in: inputs("gn-2", "PL", "gn-1"), expected: []string{"gn-2", "PL", "gn-1"}},
		{name: "a repeated code comes once", in: inputs("gn-1", "PL", "gn-1"), expected: []string{"gn-1", "PL"}},
		{name: "a code that no place has is still returned", in: inputs("gn-404"), expected: []string{"gn-404"}},
		{
			name:     "malformed codes are left out",
			in:       inputs("", strings.Repeat("a", 33), "gn\x001", "gn\xff", "gn\n1", "PL"),
			expected: []string{"PL"},
		},
		{
			name:     "32 runes is the limit, not 32 bytes",
			in:       inputs(strings.Repeat("ł", 32), strings.Repeat("ł", 33)),
			expected: []string{strings.Repeat("ł", 32)},
		},
		{name: "80 rows is the limit", in: inputs(eighty...), expected: eighty},
		{name: "81 rows give none", in: inputs(append(eighty, "gn-1")...), expected: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := location.Codes(tt.in)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}

// newLocationsTestTypes knows the valid codes of the cases, and generated
// ones: cities c0 to c99 and countries r0 to r99.
func newLocationsTestTypes() map[string]location.PlaceType {
	types := map[string]location.PlaceType{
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
func newLocationsTestOffices(n int) []location.Input {
	inputs := make([]location.Input, n)
	for i := range n {
		inputs[i] = location.Input{Code: fmt.Sprintf("c%d", i), WorkModel: "office"}
	}

	return inputs
}

// newLocationsTestRemote gives one remote row for each of r0 to r(n-1).
func newLocationsTestRemote(n int) []location.Input {
	inputs := make([]location.Input, n)
	for i := range n {
		inputs[i] = location.Input{Code: fmt.Sprintf("r%d", i), WorkModel: "remote"}
	}

	return inputs
}

func TestNewLocations(t *testing.T) {
	t.Parallel()

	office := func(code string) location.PostingLocation {
		return location.PostingLocation{Code: location.Code(code), WorkModel: "office"}
	}
	officeAt := func(code, street string) location.PostingLocation {
		return location.PostingLocation{Code: location.Code(code), WorkModel: "office", StreetAddress: street}
	}
	remote := func(code string) location.PostingLocation {
		return location.PostingLocation{Code: location.Code(code), WorkModel: "remote"}
	}
	tenOffices := make([]location.PostingLocation, 10)
	for i := range tenOffices {
		tenOffices[i] = office(fmt.Sprintf("c%d", i))
	}
	fiftyRemote := make([]location.PostingLocation, 50)
	for i := range fiftyRemote {
		fiftyRemote[i] = remote(fmt.Sprintf("r%d", i))
	}
	var tenSites []location.Input
	var tenSitesExpected []location.PostingLocation
	for i := range 5 {
		for _, street := range []string{"A Street 1", "B Street 2"} {
			tenSites = append(tenSites, location.Input{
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
			location.Input{Code: code, WorkModel: "office"},
			location.Input{Code: code, WorkModel: "hybrid"},
			location.Input{Code: code, WorkModel: "office_access"},
		)
	}
	tests := []struct {
		name     string
		in       []location.Input
		expected []location.PostingLocation
	}{
		{name: "nil is absent", in: nil, expected: nil},
		{name: "empty list is absent", in: []location.Input{}, expected: nil},
		{
			name:     "office in a city",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office"}},
			expected: []location.PostingLocation{office("gn-1")},
		},
		{
			name: "hybrid with a range of days",
			in: []location.Input{{
				Code: "gn-1", WorkModel: "hybrid",
				HybridAttendance: &location.HybridAttendanceInput{MinDays: new(1), MaxDays: new(2), Period: "week"},
			}},
			expected: []location.PostingLocation{{
				Code: "gn-1", WorkModel: "hybrid",
				HybridAttendance: location.HybridAttendance{MinDays: 1, MaxDays: 2, Period: "week"},
			}},
		},
		{
			name:     "hybrid to be agreed",
			in:       []location.Input{{Code: "gn-1", WorkModel: "hybrid"}},
			expected: []location.PostingLocation{{Code: "gn-1", WorkModel: "hybrid"}},
		},
		{
			name:     "hybrid with an empty attendance is to be agreed",
			in:       []location.Input{{Code: "gn-1", WorkModel: "hybrid", HybridAttendance: &location.HybridAttendanceInput{}}},
			expected: []location.PostingLocation{{Code: "gn-1", WorkModel: "hybrid"}},
		},
		{
			name: "office access beside a remote row",
			in: []location.Input{
				{Code: "PL", WorkModel: "remote"},
				{Code: "gn-1", WorkModel: "office_access"},
			},
			expected: []location.PostingLocation{remote("PL"), {Code: "gn-1", WorkModel: "office_access"}},
		},
		{
			name:     "remote from a country",
			in:       []location.Input{{Code: "PL", WorkModel: "remote"}},
			expected: []location.PostingLocation{remote("PL")},
		},
		{
			name:     "remote from a group",
			in:       []location.Input{{Code: "EU", WorkModel: "remote"}},
			expected: []location.PostingLocation{remote("EU")},
		},
		{
			name: "the world stands alone among remote rows and may have offices",
			in: []location.Input{
				{Code: "001", WorkModel: "remote"},
				{Code: "gn-1", WorkModel: "office"},
			},
			expected: []location.PostingLocation{remote("001"), office("gn-1")},
		},
		{
			name:     "street is trimmed",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new(" A Street 1 ")}},
			expected: []location.PostingLocation{officeAt("gn-1", "A Street 1")},
		},
		{
			name:     "blank street counts as none",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new("  ")}},
			expected: []location.PostingLocation{office("gn-1")},
		},
		{
			name:     "street of zero width spaces only counts as none",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new("\u200b\u200b")}},
			expected: []location.PostingLocation{office("gn-1")},
		},
		{
			name:     "street of 200 runes is the limit",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new(strings.Repeat("ł", 200))}},
			expected: []location.PostingLocation{officeAt("gn-1", strings.Repeat("ł", 200))},
		},
		{
			name: "two offices in one city with different streets",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("B Street 2")},
			},
			expected: []location.PostingLocation{officeAt("gn-1", "A Street 1"), officeAt("gn-1", "B Street 2")},
		},
		{
			name: "an office and hybrid work at one address",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "hybrid", StreetAddress: new("A Street 1")},
			},
			expected: []location.PostingLocation{officeAt("gn-1", "A Street 1"), {Code: "gn-1", WorkModel: "hybrid", StreetAddress: "A Street 1"}},
		},
		{
			name: "an office with a street and one without in one city",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
			},
			expected: []location.PostingLocation{office("gn-1"), officeAt("gn-1", "A Street 1")},
		},
		{
			name: "an office and hybrid work in one city with no street",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "hybrid"},
			},
			expected: []location.PostingLocation{office("gn-1"), {Code: "gn-1", WorkModel: "hybrid"}},
		},
		{
			name: "the order given is kept",
			in: []location.Input{
				{Code: "PL", WorkModel: "remote"},
				{Code: "gn-2", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "office"},
			},
			expected: []location.PostingLocation{remote("PL"), office("gn-2"), office("gn-1")},
		},
		{
			name:     "code of 32 letters is the limit",
			in:       []location.Input{{Code: strings.Repeat("a", 32), WorkModel: "office"}},
			expected: []location.PostingLocation{office(strings.Repeat("a", 32))},
		},
		{
			name:     "code of 32 runes is the limit, not 32 bytes",
			in:       []location.Input{{Code: strings.Repeat("ł", 32), WorkModel: "office"}},
			expected: []location.PostingLocation{office(strings.Repeat("ł", 32))},
		},
		{name: "10 sites is the limit", in: newLocationsTestOffices(10), expected: tenOffices},
		{name: "a city with two streets is two sites", in: tenSites, expected: tenSitesExpected},
		{name: "50 remote rows is the limit", in: newLocationsTestRemote(50), expected: fiftyRemote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := location.NewLocations(tt.in, newLocationsTestTypes())

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}

	t.Run("80 rows is the limit", func(t *testing.T) {
		t.Parallel()

		// When
		actual, problems := location.NewLocations(fullList, newLocationsTestTypes())

		// Then
		assert.Empty(t, problems)
		assert.Len(t, actual, 80)
	})
}

func TestNewLocations_Rejects(t *testing.T) {
	t.Parallel()

	field := func(name, code string) validation.FieldError { return validation.FieldError{Field: name, Code: code} }
	tooLong := []validation.FieldError{{Field: "locations", Code: "too_long"}}
	validAttendance := &location.HybridAttendanceInput{MinDays: new(2), Period: "week"}
	eightyOneOffices := slices.Repeat([]location.Input{{Code: "gn-1", WorkModel: "office"}}, 81)
	var twelveSites []location.Input
	for i := range 6 {
		for _, street := range []string{"A Street 1", "B Street 2"} {
			twelveSites = append(twelveSites, location.Input{
				Code: fmt.Sprintf("c%d", i), WorkModel: "office", StreetAddress: new(street),
			})
		}
	}
	tests := []struct {
		name     string
		in       []location.Input
		expected []validation.FieldError
	}{
		// Code.
		{name: "empty code", in: []location.Input{{Code: "", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "required")}},
		{name: "code of 33 letters", in: []location.Input{{Code: strings.Repeat("a", 33), WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "too_long")}},
		{name: "code of 33 runes", in: []location.Input{{Code: strings.Repeat("ł", 33), WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "too_long")}},
		{name: "code with a NUL byte", in: []location.Input{{Code: "gn\x001", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "invalid_characters")}},
		{name: "code with invalid UTF-8", in: []location.Input{{Code: "gn\xff", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "invalid_characters")}},
		{name: "code with a line break", in: []location.Input{{Code: "gn\n1", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "invalid_characters")}},
		{name: "code that no place has", in: []location.Input{{Code: "gn-404", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "unknown_value")}},
		{name: "code in lowercase", in: []location.Input{{Code: "pl", WorkModel: "remote"}}, expected: []validation.FieldError{field("locations[0].code", "unknown_value")}},
		{name: "code is not trimmed", in: []location.Input{{Code: " gn-1", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "unknown_value")}},

		// Work model.
		{name: "empty work model", in: []location.Input{{Code: "gn-1"}}, expected: []validation.FieldError{field("locations[0].workModel", "required")}},
		{name: "work model outside the set", in: []location.Input{{Code: "gn-1", WorkModel: "onsite"}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{name: "work model in capitals", in: []location.Input{{Code: "gn-1", WorkModel: "Office"}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{name: "work model with a trailing space", in: []location.Input{{Code: "gn-1", WorkModel: "office "}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{name: "unknown work model does not judge the place", in: []location.Input{{Code: "PL", WorkModel: "moon"}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{
			name:     "code is reported before the work model",
			in:       []location.Input{{Code: "gn-404", WorkModel: "moon"}},
			expected: []validation.FieldError{field("locations[0].code", "unknown_value"), field("locations[0].workModel", "unknown_value")},
		},

		// The kind of place.
		{name: "office in a country", in: []location.Input{{Code: "PL", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{name: "office in a region", in: []location.Input{{Code: "gn-3", WorkModel: "office"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{name: "hybrid work in a group", in: []location.Input{{Code: "EU", WorkModel: "hybrid"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{
			name:     "office access in a country",
			in:       []location.Input{{Code: "RO", WorkModel: "remote"}, {Code: "PL", WorkModel: "office_access"}},
			expected: []validation.FieldError{field("locations[1].code", "not_allowed")},
		},
		{name: "remote from a city", in: []location.Input{{Code: "gn-1", WorkModel: "remote"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},
		{name: "remote from a region", in: []location.Input{{Code: "gn-3", WorkModel: "remote"}}, expected: []validation.FieldError{field("locations[0].code", "not_allowed")}},

		// Street address.
		{name: "street of 201 runes", in: []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new(strings.Repeat("ł", 201))}}, expected: []validation.FieldError{field("locations[0].streetAddress", "too_long")}},
		{name: "street with a line break", in: []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street\n1")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "invalid_characters")}},
		{name: "street with a NUL byte", in: []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new("A\x00Street")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "invalid_characters")}},
		{name: "street with a right-to-left override", in: []location.Input{{Code: "gn-1", WorkModel: "office", StreetAddress: new("A\u202eStreet")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "invalid_characters")}},
		{name: "street on a remote row", in: []location.Input{{Code: "PL", WorkModel: "remote", StreetAddress: new("A Street 1")}}, expected: []validation.FieldError{field("locations[0].streetAddress", "not_allowed")}},

		// Hybrid attendance.
		{name: "attendance on an office row", in: []location.Input{{Code: "gn-1", WorkModel: "office", HybridAttendance: &location.HybridAttendanceInput{}}}, expected: []validation.FieldError{field("locations[0].hybridAttendance", "not_allowed")}},
		{name: "attendance on a remote row", in: []location.Input{{Code: "PL", WorkModel: "remote", HybridAttendance: validAttendance}}, expected: []validation.FieldError{field("locations[0].hybridAttendance", "not_allowed")}},
		{
			name:     "attendance on an office access row",
			in:       []location.Input{{Code: "PL", WorkModel: "remote"}, {Code: "gn-1", WorkModel: "office_access", HybridAttendance: validAttendance}},
			expected: []validation.FieldError{field("locations[1].hybridAttendance", "not_allowed")},
		},
		{name: "attendance with an unknown work model reports only the work model", in: []location.Input{{Code: "gn-1", WorkModel: "moon", HybridAttendance: validAttendance}}, expected: []validation.FieldError{field("locations[0].workModel", "unknown_value")}},
		{
			name: "hybrid errors carry the row index",
			in: []location.Input{
				{Code: "gn-2", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "hybrid", HybridAttendance: &location.HybridAttendanceInput{MinDays: new(0), Period: "week"}},
			},
			expected: []validation.FieldError{field("locations[1].hybridAttendance.minDays", "out_of_range")},
		},

		// Several rows.
		{
			name: "broken rows are reported in row order",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "moon"},
				{Code: "gn-404", WorkModel: "office"},
			},
			expected: []validation.FieldError{field("locations[0].workModel", "unknown_value"), field("locations[1].code", "unknown_value")},
		},
		{
			name:     "same office twice",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office"}},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name:     "same remote row twice",
			in:       []location.Input{{Code: "PL", WorkModel: "remote"}, {Code: "PL", WorkModel: "remote"}},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name: "same hybrid work at the same street twice",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "hybrid", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "hybrid", StreetAddress: new("A Street 1")},
			},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name: "street is compared after trimming",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "office", StreetAddress: new("A Street 1")},
				{Code: "gn-1", WorkModel: "office", StreetAddress: new(" A Street 1 ")},
			},
			expected: []validation.FieldError{field("locations[1]", "duplicate")},
		},
		{
			name:     "a third repeat is a repeat too",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office"}},
			expected: []validation.FieldError{field("locations[1]", "duplicate"), field("locations[2]", "duplicate")},
		},
		{
			name: "a broken row hides the rules across rows",
			in: []location.Input{
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "office"},
				{Code: "gn-1", WorkModel: "moon"},
			},
			expected: []validation.FieldError{field("locations[2].workModel", "unknown_value")},
		},
		{
			name:     "the world with another remote row, world first",
			in:       []location.Input{{Code: "001", WorkModel: "remote"}, {Code: "PL", WorkModel: "remote"}},
			expected: []validation.FieldError{field("locations[0].code", "not_allowed")},
		},
		{
			name:     "the world with another remote row, world last",
			in:       []location.Input{{Code: "PL", WorkModel: "remote"}, {Code: "001", WorkModel: "remote"}},
			expected: []validation.FieldError{field("locations[1].code", "not_allowed")},
		},
		{
			name:     "office access without a remote row",
			in:       []location.Input{{Code: "gn-1", WorkModel: "office_access"}},
			expected: []validation.FieldError{field("locations[0].workModel", "not_allowed")},
		},
		{
			name:     "office access beside an office is not enough",
			in:       []location.Input{{Code: "gn-2", WorkModel: "office"}, {Code: "gn-1", WorkModel: "office_access"}},
			expected: []validation.FieldError{field("locations[1].workModel", "not_allowed")},
		},

		// Limits.
		{name: "11 sites", in: newLocationsTestOffices(11), expected: tooLong},
		{name: "51 remote rows", in: newLocationsTestRemote(51), expected: tooLong},
		{name: "a city with several streets counts each street", in: twelveSites, expected: tooLong},
		{
			name:     "the limit is reported beside the row errors",
			in:       append(newLocationsTestOffices(11), location.Input{Code: "c0", WorkModel: "office"}),
			expected: []validation.FieldError{field("locations", "too_long"), field("locations[11]", "duplicate")},
		},
		{name: "81 rows give one error and no row is checked", in: eightyOneOffices, expected: tooLong},
		{name: "a very long list gives one error", in: slices.Repeat([]location.Input{{Code: "", WorkModel: ""}}, 10000), expected: tooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := location.NewLocations(tt.in, newLocationsTestTypes())

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Nil(t, actual)
		})
	}
}
