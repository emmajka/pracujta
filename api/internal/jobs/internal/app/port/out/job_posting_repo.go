package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

type JobPostingRepo interface {
	Save(ctx context.Context, posting domain.JobPosting) error
}
