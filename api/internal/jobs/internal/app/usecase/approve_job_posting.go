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

var _ in.ApproveJobPostingUseCase = (*ApproveJobPosting)(nil)

type ApproveJobPosting struct {
	txProvider        out.TxProvider
	jobPostingRepo    out.JobPostingRepo
	jobPostingLogRepo out.JobPostingLogRepo
}

func NewApproveJobPosting(
	txProvider out.TxProvider,
	jobPostingRepo out.JobPostingRepo,
	jobPostingLogRepo out.JobPostingLogRepo,
) *ApproveJobPosting {
	return &ApproveJobPosting{
		txProvider:        txProvider,
		jobPostingRepo:    jobPostingRepo,
		jobPostingLogRepo: jobPostingLogRepo,
	}
}

func (u *ApproveJobPosting) Approve(
	ctx context.Context,
	publicID domain.JobPostingPublicID,
	rev int,
) (domain.Status, error) {
	transition := domain.TransitionOf(domain.MoveApprove)
	err := u.txProvider.InTx(ctx, func(ctx context.Context) error {
		posting, err := u.jobPostingRepo.GetByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return fmt.Errorf("get job posting: %w", err)
		}

		err = posting.Approve(rev)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidTransition) || errors.Is(err, domain.ErrStaleRevision) {
				slog.InfoContext(ctx, "approve refused", "publicId", publicID, "status", posting.Status, "error", err)
			}

			return err
		}

		updated, err := u.jobPostingRepo.UpdateStatus(ctx, posting.ID, posting.Status, transition.To)
		if err != nil {
			return fmt.Errorf("update job posting: %w", err)
		}
		if !updated {
			return errors.New("update job posting: no pending row")
		}

		err = u.jobPostingLogRepo.Create(ctx, domain.JobPostingLogEntry{
			JobPostingID: posting.ID,
			Kind:         transition.Kind,
			FromStatus:   posting.Status,
			ToStatus:     transition.To,
		})
		if err != nil {
			return fmt.Errorf("create log entry: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return transition.To, nil
}
