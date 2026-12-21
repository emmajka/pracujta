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
	// GetByPublicIDForUpdate is GetByPublicID that locks the row until the
	// transaction ends, so it must run in one.
	GetByPublicIDForUpdate(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error)
	// UpdateStatus moves a posting from one status to another and sets
	// updated_at. It returns false when no posting with the ID has the status.
	UpdateStatus(ctx context.Context, id domain.JobPostingID, from, to domain.Status) (bool, error)
}
