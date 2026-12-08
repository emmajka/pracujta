package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"pracujta/internal/jobs/internal/app/port/in"
	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
)

var _ in.CreateJobPostingUseCase = (*CreateJobPosting)(nil)

const maxPublicIDAttempts = 5

// CreateJobPosting saves only the title for now.
type CreateJobPosting struct {
	txProvider     out.TxProvider
	jobPostingRepo out.JobPostingRepo
	uuidGen        out.UUIDGenerator
	publicIDGen    out.PublicIDGenerator
}

func NewCreateJobPosting(
	txProvider out.TxProvider,
	jobPostingRepo out.JobPostingRepo,
	uuidGen out.UUIDGenerator,
	publicIDGen out.PublicIDGenerator,
) *CreateJobPosting {
	return &CreateJobPosting{
		txProvider:     txProvider,
		jobPostingRepo: jobPostingRepo,
		uuidGen:        uuidGen,
		publicIDGen:    publicIDGen,
	}
}

func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (domain.JobPosting, error) {
	for attempt := 1; ; attempt++ {
		draft, err := u.newDraft(cmd)
		if err != nil {
			return domain.JobPosting{}, err
		}

		err = u.txProvider.InTx(ctx, func(ctx context.Context) error {
			return u.jobPostingRepo.Save(ctx, draft)
		})
		if errors.Is(err, out.ErrPublicIDTaken) && attempt < maxPublicIDAttempts {
			slog.WarnContext(ctx, "public id taken", "attempt", attempt)

			continue
		}
		if err != nil {
			return domain.JobPosting{}, fmt.Errorf("save job posting: %w", err)
		}

		return draft, nil
	}
}

// newDraft makes a draft with fresh IDs, so a retry never reuses an ID.
func (u *CreateJobPosting) newDraft(cmd in.CreateJobPostingCommand) (domain.JobPosting, error) {
	id, err := u.uuidGen.NewUUID()
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("generate job posting uuid: %w", err)
	}

	publicID := domain.JobPostingPublicID(u.publicIDGen.NewPublicID())

	draft, err := domain.NewDraft(domain.JobPostingID(id), publicID, cmd.Title)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("new job posting: %w", err)
	}

	return draft, nil
}
