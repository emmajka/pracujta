package domain

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// JobPostingID is the internal UUID. It never leaves the backend.
type JobPostingID string

type JobPostingPublicID string

type Status string

// StatusDraft is a new posting. Its optional fields may still be empty.
const StatusDraft Status = "draft"

const maxTitleRunes = 200

// JobPosting has zero values for the fields that the employer left out.
type JobPosting struct {
	ID               JobPostingID
	PublicID         JobPostingPublicID
	Title            string
	Status           Status
	CompanyName      string
	Description      string
	Apply            Apply
	WorkTime         WorkTime
	WorkModels       []WorkModel
	HybridAttendance HybridAttendance
}

// NewDraft returns a *ValidationError when a field breaks a rule. A nil pointer
// means the field was not sent.
func NewDraft(
	id JobPostingID,
	publicID JobPostingPublicID,
	title string,
	companyName, description *string,
	apply *ApplyInput,
	workTime *string,
	workModels []string,
	hybridAttendance *HybridAttendanceInput,
) (*JobPosting, error) {
	posting := &JobPosting{
		ID:       id,
		PublicID: publicID,
		Title:    strings.TrimSpace(title),
		Status:   StatusDraft,
	}

	var fields, problems []FieldError
	switch {
	case posting.Title == "":
		fields = append(fields, FieldError{Field: "title", Code: CodeRequired})
	case utf8.RuneCountInString(posting.Title) > maxTitleRunes:
		fields = append(fields, FieldError{Field: "title", Code: CodeTooLong})
	}

	posting.CompanyName, problems = optionalText("companyName", companyName, maxCompanyNameRunes, false)
	fields = append(fields, problems...)
	posting.Description, problems = optionalText("description", description, maxDescriptionRunes, true)
	fields = append(fields, problems...)
	posting.Apply, problems = newApply(apply)
	fields = append(fields, problems...)
	posting.WorkTime, problems = newWorkTime(workTime)
	fields = append(fields, problems...)
	workModelsValid := true
	if posting.WorkModels, problems = newWorkModels(workModels); len(problems) > 0 {
		fields = append(fields, problems...)
		workModelsValid = false
	}
	posting.HybridAttendance, problems = newHybridAttendance(hybridAttendance)
	fields = append(fields, problems...)

	// A draft may have no work models yet, so an empty list is not a conflict.
	if workModelsValid && posting.HybridAttendance.Kind != "" &&
		len(posting.WorkModels) > 0 && !slices.Contains(posting.WorkModels, WorkModelHybrid) {
		fields = append(fields, FieldError{Field: "hybridAttendance", Code: CodeNotAllowed})
	}

	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	return posting, nil
}
