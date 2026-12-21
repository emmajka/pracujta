package usecase

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/app/service"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
)

var _ in.GetJobPostingUseCase = (*GetJobPosting)(nil)

type GetJobPosting struct {
	txProvider        out.TxProvider
	jobPostingReader  service.JobPostingReader
	jobPostingLogRepo out.JobPostingLogRepo
	employerClient    out.EmployerClient
}

func NewGetJobPosting(
	txProvider out.TxProvider,
	jobPostingReader service.JobPostingReader,
	jobPostingLogRepo out.JobPostingLogRepo,
	employerClient out.EmployerClient,
) *GetJobPosting {
	return &GetJobPosting{
		txProvider:        txProvider,
		jobPostingReader:  jobPostingReader,
		jobPostingLogRepo: jobPostingLogRepo,
		employerClient:    employerClient,
	}
}

func (u *GetJobPosting) Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPostingView, error) {
	var (
		posting *domain.JobPosting
		latest  *domain.JobPostingLogRecord
	)
	// One snapshot, so the lists and the last move belong to the revision of
	// the posting.
	err := u.txProvider.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		posting, err = u.jobPostingReader.Get(ctx, publicID)
		if err != nil {
			return fmt.Errorf("get job posting: %w", err)
		}
		latest, err = u.jobPostingLogRepo.GetLatest(ctx, posting.ID)
		if err != nil {
			return fmt.Errorf("get latest log row: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// The name is not versioned with the posting, so it is read after the
	// snapshot ends.
	employer, err := u.employerClient.GetByID(ctx, posting.EmployerID)
	if err != nil {
		return nil, fmt.Errorf("get employer: %w", err)
	}

	view := &domain.JobPostingView{
		Posting:  posting,
		Employer: domain.EmployerSummary{PublicID: employer.PublicID, Name: employer.Name},
	}
	if latest != nil && latest.Kind == domain.LogKindRejected {
		view.Rejection = &domain.Rejection{Reason: latest.Reason, RejectedAt: latest.CreatedAt}
	}

	return view, nil
}
