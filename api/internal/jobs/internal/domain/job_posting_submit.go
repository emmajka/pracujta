package domain

import "pracujta/internal/shared/validation"

// ValidateForSubmit returns a required error for each field that a submit
// needs and the posting lacks. Saved values passed their rules at create.
func (p *JobPosting) ValidateForSubmit() []validation.FieldError {
	var issues []validation.FieldError

	required := func(field string, missing bool) {
		if missing {
			issues = append(issues, validation.FieldError{Field: field, Code: validation.CodeRequired})
		}
	}

	required("description", p.Description == "")
	required("apply", p.Apply.Kind == "" || p.Apply.Value == "")
	required("workTime", p.WorkTime == "")
	required("seniority", p.Seniority == "")
	required("locations", len(p.Locations) == 0)
	required("contractOptions", len(p.ContractOptions) == 0)
	required("skills", len(p.Skills) == 0)
	required("categories", len(p.Categories) == 0)

	return issues
}

// Submit checks that the posting may be submitted. It never changes the
// posting: the caller stores the returned status.
//
// It returns the status the posting has after the call, and whether that is a
// change. The bool is false for a posting that was already pending, so the
// caller writes no update and no log row. The error is ErrInvalidTransition for
// a status that cannot be submitted, or a *validation.Error that lists the
// missing fields.
func (p *JobPosting) Submit() (Status, bool, error) {
	// A retry: nothing to do, and no new log row. It is checked before the
	// fields, so a pending posting is never refused.
	if p.Status == StatusPendingReview {
		return p.Status, false, nil
	}

	// Only a draft can be submitted. Any other status is a wrong move.
	if p.Status != StatusDraft {
		return p.Status, false, ErrInvalidTransition
	}

	// A draft that lacks a required field stays a draft.
	if issues := p.ValidateForSubmit(); len(issues) > 0 {
		return p.Status, false, &validation.Error{Fields: issues}
	}

	return StatusPendingReview, true, nil
}
