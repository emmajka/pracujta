package domain

import "pracujta/internal/shared/validation"

// Approve checks that the posting may be approved at the revision the reviewer
// read. It never changes the posting: the caller stores the move.
func (p *JobPosting) Approve(rev int) error {
	if issues := revIssues(rev); len(issues) > 0 {
		return &validation.Error{Fields: issues}
	}

	return p.checkReview(MoveApprove, rev)
}
