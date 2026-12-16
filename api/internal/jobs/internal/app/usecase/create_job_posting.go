package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
)

var _ in.CreateJobPostingUseCase = (*CreateJobPosting)(nil)

const maxPublicIDAttempts = 5

// CreateJobPosting checks work models and hybrid attendance but does not
// store them.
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

func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (*domain.JobPosting, error) {
	for attempt := 1; ; attempt++ {
		draft, err := u.newDraft(cmd)
		if err != nil {
			return nil, err
		}

		err = u.jobPostingRepo.Create(ctx, draft)
		if errors.Is(err, out.ErrPublicIDTaken) && attempt < maxPublicIDAttempts {
			slog.WarnContext(ctx, "public id taken", "attempt", attempt)

			continue
		}
		if err != nil {
			return nil, fmt.Errorf("create job posting: %w", err)
		}

		return draft, nil
	}
}

// newDraft makes a draft with fresh IDs, so a retry never reuses an ID.
func (u *CreateJobPosting) newDraft(cmd in.CreateJobPostingCommand) (*domain.JobPosting, error) {
	id, err := u.uuidGen.NewUUID()
	if err != nil {
		return nil, fmt.Errorf("generate job posting uuid: %w", err)
	}

	publicID := domain.JobPostingPublicID(u.publicIDGen.NewPublicID())

	draft, err := domain.NewDraft(
		domain.JobPostingID(id),
		publicID,
		cmd.Title,
		cmd.CompanyName,
		cmd.Description,
		cmd.Apply,
		cmd.WorkTime,
		cmd.WorkModels,
		cmd.HybridAttendance,
	)
	if err != nil {
		return nil, fmt.Errorf("new job posting draft: %w", err)
	}

	return draft, nil
}
