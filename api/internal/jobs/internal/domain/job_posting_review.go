package domain

import "pracujta/internal/shared/validation"

func revIssues(rev int) []validation.FieldError {
	if rev < 1 {
		return []validation.FieldError{{Field: "rev", Code: validation.CodeRequired}}
	}

	return nil
}

// checkReview checks the status first, then the revision, so a posting that
// left review is never reported as stale.
func (p *JobPosting) checkReview(move Move, rev int) error {
	if !TransitionOf(move).Allows(p.Status) {
		return ErrInvalidTransition
	}
	if rev != p.Rev {
		return ErrStaleRevision
	}

	return nil
}
