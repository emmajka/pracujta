package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

type JobPostingLocationRepo interface {
	// Create stores the rows in the order given, which sets their positions.
	Create(ctx context.Context, jobPostingID domain.JobPostingID, locations []domain.PostingLocation) error
}
