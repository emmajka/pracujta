package usecase

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/app/port/in"
	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
)

var _ in.CreateJobPostingUseCase = (*CreateJobPosting)(nil)

// CreateJobPosting saves only the title for now.
type CreateJobPosting struct {
	repo out.JobPostingRepo
}

func NewCreateJobPosting(repo out.JobPostingRepo) *CreateJobPosting {
	return &CreateJobPosting{repo: repo}
}

func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (domain.JobPosting, error) {
	draft, err := domain.NewDraft(cmd.Title)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("new job posting: %w", err)
	}

	saved, err := u.repo.Save(ctx, draft)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("save job posting: %w", err)
	}

	return saved, nil
}
