package domain

import (
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/shared/validation"
)

// JobPostingID is the internal UUID. It never leaves the backend.
type JobPostingID string

type JobPostingPublicID string

type Status string

const (
	// StatusDraft is a new posting. Its optional fields may still be empty.
	StatusDraft Status = "draft"
	// StatusPendingReview is a submitted posting that waits for a reviewer.
	StatusPendingReview Status = "pending_review"
)

const (
	maxTitleRunes       = 200
	maxDescriptionRunes = 20000
)

// JobPosting has zero values for the fields that the employer left out.
type JobPosting struct {
	ID              JobPostingID
	PublicID        JobPostingPublicID
	Title           string
	Status          Status
	EmployerID      EmployerID
	Description     string
	Apply           Apply
	WorkTime        WorkTime
	Seniority       Seniority
	Locations       []location.PostingLocation
	ContractOptions []ContractOption
	Skills          []skill.Code
	Categories      []category.Code
}

// NewDraft returns a *validation.Error when a field breaks a rule. A nil pointer
// means the field was not sent, but a nil employer means that none has the
// employerPublicID. placeTypeByCode has each known code's type, and
// knownSkills holds each skill code that exists, and leafByCode maps each
// category code that exists to whether it is a leaf.
func NewDraft(
	id JobPostingID,
	publicID JobPostingPublicID,
	title string,
	employerPublicID string,
	employer *Employer,
	description *string,
	apply *ApplyInput,
	workTime, seniority *string,
	locations []location.Input,
	placeTypeByCode map[string]location.PlaceType,
	contractOptions []ContractOptionInput,
	skills []string,
	knownSkills map[string]struct{},
	categories []string,
	leafByCode map[string]bool,
) (*JobPosting, error) {
	posting := &JobPosting{
		ID:       id,
		PublicID: publicID,
		Status:   StatusDraft,
	}

	var errs, problems []validation.FieldError
	if posting.Title, problems = validation.OptionalText("title", &title, maxTitleRunes, false); len(problems) > 0 {
		errs = append(errs, problems...)
	} else if posting.Title == "" {
		errs = append(errs, validation.FieldError{Field: "title", Code: validation.CodeRequired})
	}

	if _, problems = NewEmployerPublicID(employerPublicID); len(problems) > 0 {
		errs = append(errs, problems...)
	} else if employer == nil {
		errs = append(errs, validation.FieldError{Field: "employerId", Code: validation.CodeUnknownValue})
	} else {
		posting.EmployerID = employer.ID
	}
	posting.Description, problems = validation.OptionalText("description", description, maxDescriptionRunes, true)
	errs = append(errs, problems...)
	posting.Apply, problems = newApply(apply)
	errs = append(errs, problems...)
	posting.WorkTime, problems = newWorkTime(workTime)
	errs = append(errs, problems...)
	posting.Seniority, problems = newSeniority(seniority)
	errs = append(errs, problems...)
	posting.Locations, problems = location.NewLocations(locations, placeTypeByCode)
	errs = append(errs, problems...)
	posting.ContractOptions, problems = newContractOptions(contractOptions)
	errs = append(errs, problems...)
	posting.Skills, problems = skill.New(skills, knownSkills)
	errs = append(errs, problems...)
	posting.Categories, problems = category.New(categories, leafByCode)
	errs = append(errs, problems...)

	if len(errs) > 0 {
		return nil, &validation.Error{Fields: errs}
	}

	return posting, nil
}
