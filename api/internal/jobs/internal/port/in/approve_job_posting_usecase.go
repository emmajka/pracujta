package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// ApproveJobPostingUseCase approves a pending posting at the revision the
// reviewer read and returns the status after the call. Errors:
// domain.ErrJobPostingNotFound, domain.ErrInvalidTransition,
// domain.ErrStaleRevision and a *validation.Error for rev.
type ApproveJobPostingUseCase interface {
	Approve(ctx context.Context, publicID domain.JobPostingPublicID, rev int) (domain.Status, error)
}
