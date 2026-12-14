package domain

import (
	"slices"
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
	CompanyName      string // typed text until accounts exist (backlog 49)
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
		Status:   StatusDraft,
	}

	var errs, problems []FieldError
	if posting.Title, problems = optionalText("title", &title, maxTitleRunes, false); len(problems) > 0 {
		errs = append(errs, problems...)
	} else if posting.Title == "" {
		errs = append(errs, FieldError{Field: "title", Code: CodeRequired})
	}

	posting.CompanyName, problems = optionalText("companyName", companyName, maxCompanyNameRunes, false)
	errs = append(errs, problems...)
	posting.Description, problems = optionalText("description", description, maxDescriptionRunes, true)
	errs = append(errs, problems...)
	posting.Apply, problems = newApply(apply)
	errs = append(errs, problems...)
	posting.WorkTime, problems = newWorkTime(workTime)
	errs = append(errs, problems...)
	workModelsValid := true
	if posting.WorkModels, problems = newWorkModels(workModels); len(problems) > 0 {
		errs = append(errs, problems...)
		workModelsValid = false
	}
	posting.HybridAttendance, problems = newHybridAttendance(hybridAttendance)
	errs = append(errs, problems...)

	// A draft may have no work models yet, so an empty list is not a conflict.
	if workModelsValid && posting.HybridAttendance.Kind != "" &&
		len(posting.WorkModels) > 0 && !slices.Contains(posting.WorkModels, WorkModelHybrid) {
		errs = append(errs, FieldError{Field: "hybridAttendance", Code: CodeNotAllowed})
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	return posting, nil
}
