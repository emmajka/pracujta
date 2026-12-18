package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// GetJobPostingUseCase returns a saved posting with all its fields, in any
// status, or domain.ErrJobPostingNotFound.
type GetJobPostingUseCase interface {
	Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error)
}
