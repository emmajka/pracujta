package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
)

type JobPostingLocationRepo interface {
	// Create stores the rows in the order given, which sets their positions.
	Create(ctx context.Context, jobPostingID domain.JobPostingID, locations []location.PostingLocation) error
	// GetByJobPostingID returns the rows in position order.
	GetByJobPostingID(ctx context.Context, jobPostingID domain.JobPostingID) ([]location.PostingLocation, error)
}
