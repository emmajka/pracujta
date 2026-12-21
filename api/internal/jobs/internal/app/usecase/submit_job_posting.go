package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"pracujta/internal/jobs/internal/app/service"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
)

var _ in.SubmitJobPostingUseCase = (*SubmitJobPosting)(nil)

type SubmitJobPosting struct {
	txProvider        out.TxProvider
	jobPostingReader  service.JobPostingReader
	jobPostingRepo    out.JobPostingRepo
	jobPostingLogRepo out.JobPostingLogRepo
}

func NewSubmitJobPosting(
	txProvider out.TxProvider,
	jobPostingReader service.JobPostingReader,
	jobPostingRepo out.JobPostingRepo,
	jobPostingLogRepo out.JobPostingLogRepo,
) *SubmitJobPosting {
	return &SubmitJobPosting{
		txProvider:        txProvider,
		jobPostingReader:  jobPostingReader,
		jobPostingRepo:    jobPostingRepo,
		jobPostingLogRepo: jobPostingLogRepo,
	}
}

func (u *SubmitJobPosting) Submit(ctx context.Context, publicID domain.JobPostingPublicID) (domain.Status, error) {
	var status domain.Status
	err := u.txProvider.InTx(ctx, func(ctx context.Context) error {
		posting, err := u.jobPostingReader.GetForUpdate(ctx, publicID)
		if err != nil {
			return fmt.Errorf("get job posting: %w", err)
		}

		next, changed, err := posting.Submit()
		if err != nil {
			if errors.Is(err, domain.ErrInvalidTransition) {
				slog.InfoContext(ctx, "submit refused", "publicId", publicID, "status", posting.Status)
			}

			return err
		}
		if !changed {
			status = next

			return nil
		}

		updated, err := u.jobPostingRepo.UpdateStatus(ctx, posting.ID, posting.Status, next)
		if err != nil {
			return fmt.Errorf("update job posting: %w", err)
		}
		if !updated {
			return errors.New("update job posting: no draft row")
		}

		err = u.jobPostingLogRepo.Create(ctx, domain.JobPostingLogEntry{
			JobPostingID: posting.ID,
			Kind:         domain.TransitionOf(domain.MoveSubmit).Kind,
			FromStatus:   posting.Status,
			ToStatus:     next,
		})
		if err != nil {
			return fmt.Errorf("create log entry: %w", err)
		}
		status = next

		return nil
	})
	if err != nil {
		return "", err
	}

	return status, nil
}
