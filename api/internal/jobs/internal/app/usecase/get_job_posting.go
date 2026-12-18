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
	jobPostingRepo               out.JobPostingRepo
	jobPostingLocationRepo       out.JobPostingLocationRepo
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo
	jobPostingSkillRepo          out.JobPostingSkillRepo
	jobPostingCategoryRepo       out.JobPostingCategoryRepo
}

func NewGetJobPosting(
	jobPostingRepo out.JobPostingRepo,
	jobPostingLocationRepo out.JobPostingLocationRepo,
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo,
	jobPostingSkillRepo out.JobPostingSkillRepo,
	jobPostingCategoryRepo out.JobPostingCategoryRepo,
) *GetJobPosting {
	return &GetJobPosting{
		jobPostingRepo:               jobPostingRepo,
		jobPostingLocationRepo:       jobPostingLocationRepo,
		jobPostingContractOptionRepo: jobPostingContractOptionRepo,
		jobPostingSkillRepo:          jobPostingSkillRepo,
		jobPostingCategoryRepo:       jobPostingCategoryRepo,
	}
}

func (u *GetJobPosting) Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error) {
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
