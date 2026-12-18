package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

type JobPostingContractOptionRepo interface {
	// Create stores the rows in the order given, which sets their positions.
	Create(ctx context.Context, jobPostingID domain.JobPostingID, options []domain.ContractOption) error
	// GetByJobPostingID returns the rows in position order.
	GetByJobPostingID(ctx context.Context, jobPostingID domain.JobPostingID) ([]domain.ContractOption, error)
}
