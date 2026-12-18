package out

import (
	"context"
	"errors"

	"pracujta/internal/jobs/internal/domain"
)

// ErrPublicIDTaken means another posting has the public ID. Nothing was saved,
// so the caller may retry with a new ID.
var ErrPublicIDTaken = errors.New("public id taken")

type JobPostingRepo interface {
	Create(ctx context.Context, posting *domain.JobPosting) error
	// GetByPublicID returns the posting without its child rows, or
	// domain.ErrJobPostingNotFound.
	GetByPublicID(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error)
}
