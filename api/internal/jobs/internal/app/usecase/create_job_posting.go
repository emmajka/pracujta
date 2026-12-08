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
	jobPostingRepo out.JobPostingRepo
	uuidGen        out.UUIDGenerator
	publicIDGen    out.PublicIDGenerator
}

func NewCreateJobPosting(
	jobPostingRepo out.JobPostingRepo,
	uuidGen out.UUIDGenerator,
	publicIDGen out.PublicIDGenerator,
) *CreateJobPosting {
	return &CreateJobPosting{
		jobPostingRepo: jobPostingRepo,
		uuidGen:        uuidGen,
		publicIDGen:    publicIDGen,
	}
}

func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (domain.JobPosting, error) {
	id, err := u.uuidGen.NewUUID()
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("generate job posting uuid: %w", err)
	}

	publicID := domain.JobPostingPublicID(u.publicIDGen.NewPublicID())

	draft, err := domain.NewDraft(domain.JobPostingID(id), publicID, cmd.Title)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("new job posting: %w", err)
	}

	if err := u.jobPostingRepo.Save(ctx, draft); err != nil {
		return domain.JobPosting{}, fmt.Errorf("save job posting: %w", err)
	}

	return draft, nil
}
