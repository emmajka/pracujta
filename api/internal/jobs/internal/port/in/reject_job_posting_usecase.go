package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// RejectJobPostingUseCase sends a pending posting back to draft with a reason,
// at the revision the reviewer read, and returns the status after the call.
// Errors are those of ApproveJobPostingUseCase, and a *validation.Error can
// also name reason.
type RejectJobPostingUseCase interface {
	Reject(ctx context.Context, publicID domain.JobPostingPublicID, rev int, reason string) (domain.Status, error)
}
