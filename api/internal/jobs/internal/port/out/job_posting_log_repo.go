package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

type JobPostingLogRepo interface {
	// Create appends a row that copies the posting's current rev, or returns
	// domain.ErrJobPostingNotFound.
	Create(ctx context.Context, entry domain.JobPostingLogEntry) error
}
