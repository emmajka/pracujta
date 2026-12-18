package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/skill"
)

type JobPostingSkillRepo interface {
	// Create stores the rows in the order given, which sets their positions.
	Create(ctx context.Context, jobPostingID domain.JobPostingID, skills []skill.Code) error
	// GetByJobPostingID returns the codes in position order.
	GetByJobPostingID(ctx context.Context, jobPostingID domain.JobPostingID) ([]skill.Code, error)
}
