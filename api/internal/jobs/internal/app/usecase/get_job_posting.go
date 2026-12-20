package usecase

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
)

var _ in.GetJobPostingUseCase = (*GetJobPosting)(nil)

type GetJobPosting struct {
	txProvider                   out.TxProvider
	jobPostingRepo               out.JobPostingRepo
	jobPostingLocationRepo       out.JobPostingLocationRepo
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo
	jobPostingSkillRepo          out.JobPostingSkillRepo
	jobPostingCategoryRepo       out.JobPostingCategoryRepo
	employerClient               out.EmployerClient
}

func NewGetJobPosting(
	txProvider out.TxProvider,
	jobPostingRepo out.JobPostingRepo,
	jobPostingLocationRepo out.JobPostingLocationRepo,
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo,
	jobPostingSkillRepo out.JobPostingSkillRepo,
	jobPostingCategoryRepo out.JobPostingCategoryRepo,
	employerClient out.EmployerClient,
) *GetJobPosting {
	return &GetJobPosting{
		txProvider:                   txProvider,
		jobPostingRepo:               jobPostingRepo,
		jobPostingLocationRepo:       jobPostingLocationRepo,
		jobPostingContractOptionRepo: jobPostingContractOptionRepo,
		jobPostingSkillRepo:          jobPostingSkillRepo,
		jobPostingCategoryRepo:       jobPostingCategoryRepo,
		employerClient:               employerClient,
	}
}

func (u *GetJobPosting) Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPostingView, error) {
	var posting *domain.JobPosting
	// One snapshot, so the child rows belong to the revision of the posting.
	err := u.txProvider.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		posting, err = u.load(ctx, publicID)

		return err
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

	return &domain.JobPostingView{
		Posting:  posting,
		Employer: domain.EmployerSummary{PublicID: employer.PublicID, Name: employer.Name},
	}, nil
}

func (u *GetJobPosting) load(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error) {
	posting, err := u.jobPostingRepo.GetByPublicID(ctx, publicID)
	if err != nil {
		return nil, fmt.Errorf("get job posting: %w", err)
	}

	if posting.Locations, err = u.jobPostingLocationRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get job posting locations: %w", err)
	}
	if posting.ContractOptions, err = u.jobPostingContractOptionRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get job posting contract options: %w", err)
	}
	if posting.Skills, err = u.jobPostingSkillRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get job posting skills: %w", err)
	}
	if posting.Categories, err = u.jobPostingCategoryRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get job posting categories: %w", err)
	}

	return posting, nil
}
