package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

type JobPostingLogRepo interface {
	// Create appends a row that copies the posting's current rev, or returns
	// domain.ErrJobPostingNotFound.
	Create(ctx context.Context, entry domain.JobPostingLogEntry) error
	// GetLatest returns the posting's newest row by id, or nil when it has none.
	// That is the last commit only if Create runs with the posting row locked.
	GetLatest(ctx context.Context, jobPostingID domain.JobPostingID) (*domain.JobPostingLogRecord, error)
}
