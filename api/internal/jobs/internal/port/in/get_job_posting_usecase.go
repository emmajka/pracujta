package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// GetJobPostingUseCase returns a saved posting with all its fields and its
// employer, in any status, or domain.ErrJobPostingNotFound. A posting whose
// employer cannot be read is an error of its own.
type GetJobPostingUseCase interface {
	Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPostingView, error)
}
