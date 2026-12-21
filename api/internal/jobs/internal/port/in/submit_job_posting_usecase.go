package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// SubmitJobPostingUseCase moves a draft to review and returns the status after
// the call. A posting that is already pending returns its status and writes
// nothing. Other errors: domain.ErrJobPostingNotFound,
// domain.ErrInvalidTransition and a *validation.Error that lists the missing
// fields.
type SubmitJobPostingUseCase interface {
	Submit(ctx context.Context, publicID domain.JobPostingPublicID) (domain.Status, error)
}
