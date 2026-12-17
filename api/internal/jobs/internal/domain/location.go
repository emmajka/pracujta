package domain

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"pracujta/internal/jobs/internal/domain/validation"
)

// LocationCode is the key of a place. It is text, and its format is not
// checked beyond the length and the characters.
type LocationCode string

type PlaceType string

const (
	PlaceTypeCity    PlaceType = "city"
	PlaceTypeRegion  PlaceType = "region"
	PlaceTypeCountry PlaceType = "country"
	PlaceTypeGroup   PlaceType = "group"
)

const (
	maxLocationCodeRunes  = 32
	maxStreetAddressRunes = 200
	// maxLocationRows stops a long list before any row is checked, so a large
	// request cannot cause a huge error response.
	maxLocationRows    = 80
	maxLocationSites   = 10
	maxRemoteLocations = 50
	// worldLocationCode is the group of every country, so it stands alone.
	worldLocationCode LocationCode = "001"
)

// LocationInput is one work option as sent. A nil pointer was not sent.
type LocationInput struct {
	Code             string
	WorkModel        string
	StreetAddress    *string
	HybridAttendance *HybridAttendanceInput
}

// PostingLocation is one work option of a posting. A city with an office and
// hybrid work has two. The slice index is its position.
type PostingLocation struct {
	Code             LocationCode
	WorkModel        WorkModel
	StreetAddress    string
	HybridAttendance HybridAttendance
}

// LocationCodes returns each code that passes the code rules once, in the
// order given. A list over the row limit gives none: NewDraft rejects it.
func LocationCodes(inputs []LocationInput) []string {
	if hasTooManyLocationRows(inputs) {
		return nil
	}

	var codes []string
	seen := make(map[string]bool, len(inputs))
	for _, in := range inputs {
		if checkLocationCode(in.Code) != "" || seen[in.Code] {
			continue
		}
		seen[in.Code] = true
		codes = append(codes, in.Code)
	}

	return codes
}

func hasTooManyLocationRows(inputs []LocationInput) bool {
	return len(inputs) > maxLocationRows
}

// newLocations keeps the order given. A code missing from placeTypeByCode is
// unknown. The rules across rows run only when every row is valid.
func newLocations(inputs []LocationInput, placeTypeByCode map[string]PlaceType) ([]PostingLocation, []validation.FieldError) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if hasTooManyLocationRows(inputs) {
		return nil, []validation.FieldError{{Field: "locations", Code: validation.CodeTooLong}}
	}

	locations := make([]PostingLocation, 0, len(inputs))
	var problems []validation.FieldError
	for i, in := range inputs {
		location, rowProblems := newLocation(i, in, placeTypeByCode)
		locations = append(locations, location)
		problems = append(problems, rowProblems...)
	}
	if len(problems) == 0 {
		problems = checkLocationSet(locations)
	}
	if len(problems) > 0 {
		return nil, problems
	}

	return locations, nil
}

func newLocation(index int, in LocationInput, placeTypeByCode map[string]PlaceType) (PostingLocation, []validation.FieldError) {
	field := fmt.Sprintf("locations[%d]", index)
	model := WorkModel(in.WorkModel)

	var problems []validation.FieldError
	if code := checkPlace(in.Code, model, placeTypeByCode); code != "" {
		problems = append(problems, validation.FieldError{Field: field + ".code", Code: code})
	}
	switch {
	case in.WorkModel == "":
		problems = append(problems, validation.FieldError{Field: field + ".workModel", Code: validation.CodeRequired})
	case !model.isSupported():
		problems = append(problems, validation.FieldError{Field: field + ".workModel", Code: validation.CodeUnknownValue})
	}

	street, streetProblems := validation.OptionalText(field+".streetAddress", in.StreetAddress, maxStreetAddressRunes, false)
	problems = append(problems, streetProblems...)
	if street != "" && model == WorkModelRemote {
		problems = append(problems, validation.FieldError{Field: field + ".streetAddress", Code: validation.CodeNotAllowed})
	}

	var attendance HybridAttendance
	switch {
	case model == WorkModelHybrid:
		var attendanceProblems []validation.FieldError
		attendance, attendanceProblems = newHybridAttendance(in.HybridAttendance, field+".hybridAttendance")
		problems = append(problems, attendanceProblems...)
	case model.isSupported() && in.HybridAttendance != nil:
		problems = append(problems, validation.FieldError{Field: field + ".hybridAttendance", Code: validation.CodeNotAllowed})
	}
	if len(problems) > 0 {
		return PostingLocation{}, problems
	}

	return PostingLocation{
		Code:             LocationCode(in.Code),
		WorkModel:        model,
		StreetAddress:    street,
		HybridAttendance: attendance,
	}, nil
}

// checkLocationCode returns an error code, or "" when the code may be looked
// up. PostgreSQL rejects NUL and invalid UTF-8, so they are refused here.
func checkLocationCode(code string) string {
	switch {
	case code == "":
		return validation.CodeRequired
	case utf8.RuneCountInString(code) > maxLocationCodeRunes:
		return validation.CodeTooLong
	case !utf8.ValidString(code) || strings.ContainsFunc(code, unicode.IsControl):
		return validation.CodeInvalidCharacters
	default:
		return ""
	}
}

// checkPlace judges the code and, when the work model is known, whether that
// kind of place fits it. It returns an error code, or "".
func checkPlace(code string, model WorkModel, placeTypeByCode map[string]PlaceType) string {
	if problem := checkLocationCode(code); problem != "" {
		return problem
	}

	place, ok := placeTypeByCode[code]
	switch {
	case !ok:
		return validation.CodeUnknownValue
	case !model.isSupported():
		return ""
	case model == WorkModelRemote:
		if place != PlaceTypeCountry && place != PlaceTypeGroup {
			return validation.CodeNotAllowed
		}
	case place != PlaceTypeCity:
		return validation.CodeNotAllowed
	}

	return ""
}

type locationOptionKey struct {
	code      LocationCode
	workModel WorkModel
	street    string
}

type locationSiteKey struct {
	code   LocationCode
	street string
}

// checkLocationSet applies the rules that need several rows. A site is a city
// with a street, so an office and hybrid work at one address are one site.
func checkLocationSet(locations []PostingLocation) []validation.FieldError {
	remote := 0
	for _, location := range locations {
		if location.WorkModel == WorkModelRemote {
			remote++
		}
	}

	var problems []validation.FieldError
	options := make(map[locationOptionKey]bool, len(locations))
	sites := make(map[locationSiteKey]bool)
	for i, location := range locations {
		field := fmt.Sprintf("locations[%d]", i)
		option := locationOptionKey{location.Code, location.WorkModel, location.StreetAddress}
		if options[option] {
			problems = append(problems, validation.FieldError{Field: field, Code: validation.CodeDuplicate})
		}
		options[option] = true

		switch location.WorkModel {
		case WorkModelRemote:
			if location.Code == worldLocationCode && remote > 1 {
				problems = append(problems, validation.FieldError{Field: field + ".code", Code: validation.CodeNotAllowed})
			}
		default:
			sites[locationSiteKey{location.Code, location.StreetAddress}] = true
			if location.WorkModel == WorkModelOfficeAccess && remote == 0 {
				problems = append(problems, validation.FieldError{Field: field + ".workModel", Code: validation.CodeNotAllowed})
			}
		}
	}
	if len(sites) > maxLocationSites || remote > maxRemoteLocations {
		problems = append([]validation.FieldError{{Field: "locations", Code: validation.CodeTooLong}}, problems...)
	}

	return problems
}
