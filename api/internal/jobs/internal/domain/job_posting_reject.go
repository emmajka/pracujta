package domain

import "pracujta/internal/shared/validation"

const maxRejectionReasonRunes = 1000

// Reject checks that the posting may be rejected at the revision the reviewer
// read, and returns the cleaned reason to store. It never changes the posting.
func (p *JobPosting) Reject(rev int, reason string) (string, error) {
	issues := revIssues(rev)

	cleaned, problems := validation.OptionalText("reason", &reason, maxRejectionReasonRunes, true)
	issues = append(issues, problems...)
	if cleaned == "" && len(problems) == 0 {
		issues = append(issues, validation.FieldError{Field: "reason", Code: validation.CodeRequired})
	}
	if len(issues) > 0 {
		return "", &validation.Error{Fields: issues}
	}

	if err := p.checkReview(MoveReject, rev); err != nil {
		return "", err
	}

	return cleaned, nil
}
