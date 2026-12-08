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
	repo  out.JobPostingRepo
	uuids out.UUIDGenerator
}

func NewCreateJobPosting(repo out.JobPostingRepo, uuids out.UUIDGenerator) *CreateJobPosting {
	return &CreateJobPosting{repo: repo, uuids: uuids}
}

func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (domain.JobPosting, error) {
	id, err := u.uuids.NewUUID()
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("generate job posting uuid: %w", err)
	}

	draft, err := domain.NewDraft(domain.JobPostingID(id), cmd.Title)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("new job posting: %w", err)
	}

	if err := u.repo.Save(ctx, draft); err != nil {
		return domain.JobPosting{}, fmt.Errorf("save job posting: %w", err)
	}

	return draft, nil
}
