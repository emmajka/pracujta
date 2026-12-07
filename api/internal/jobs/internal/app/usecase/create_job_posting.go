// Package usecase implements the inbound ports of the jobs module.
package usecase

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/app/port/in"
	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
)

var _ in.CreateJobPostingUseCase = (*CreateJobPosting)(nil)

// CreateJobPosting stores a new draft. Only the title is used for now.
type CreateJobPosting struct {
	repo out.JobPostingRepo
}

// NewCreateJobPosting returns the use case, storing through repo.
func NewCreateJobPosting(repo out.JobPostingRepo) *CreateJobPosting {
	return &CreateJobPosting{repo: repo}
}

// Create saves a draft posting and returns it with its assigned ID.
func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (domain.JobPosting, error) {
	draft := domain.JobPosting{
		Title:  cmd.Title,
		Status: domain.StatusDraft,
	}

	saved, err := u.repo.Save(ctx, draft)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("save job posting: %w", err)
	}

	return saved, nil
}
