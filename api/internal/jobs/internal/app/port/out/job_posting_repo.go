// Package out holds the outbound ports: what the jobs use cases need.
package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// JobPostingRepo stores job postings.
type JobPostingRepo interface {
	// Save stores a new posting and returns it with its ID assigned.
	Save(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error)
}
