package service

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
)

// JobPostingReader returns a posting with all its lists. Call Get in InReadTx
// for one snapshot, and GetForUpdate in InTx, where the row lock holds.
type JobPostingReader interface {
	Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error)
	GetForUpdate(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error)
}

var _ JobPostingReader = (*jobPostingReader)(nil)

type jobPostingReader struct {
	jobPostingRepo               out.JobPostingRepo
	jobPostingLocationRepo       out.JobPostingLocationRepo
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo
	jobPostingSkillRepo          out.JobPostingSkillRepo
	jobPostingCategoryRepo       out.JobPostingCategoryRepo
}

func NewJobPostingReader(
	jobPostingRepo out.JobPostingRepo,
	jobPostingLocationRepo out.JobPostingLocationRepo,
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo,
	jobPostingSkillRepo out.JobPostingSkillRepo,
	jobPostingCategoryRepo out.JobPostingCategoryRepo,
) JobPostingReader {
	return &jobPostingReader{
		jobPostingRepo:               jobPostingRepo,
		jobPostingLocationRepo:       jobPostingLocationRepo,
		jobPostingContractOptionRepo: jobPostingContractOptionRepo,
		jobPostingSkillRepo:          jobPostingSkillRepo,
		jobPostingCategoryRepo:       jobPostingCategoryRepo,
	}
}

func (r *jobPostingReader) Get(ctx context.Context, publicID domain.JobPostingPublicID) (*domain.JobPosting, error) {
	stored, err := r.jobPostingRepo.GetByPublicID(ctx, publicID)
	if err != nil {
		return nil, fmt.Errorf("get row: %w", err)
	}

	return r.withLists(ctx, stored)
}

func (r *jobPostingReader) GetForUpdate(
	ctx context.Context,
	publicID domain.JobPostingPublicID,
) (*domain.JobPosting, error) {
	stored, err := r.jobPostingRepo.GetByPublicIDForUpdate(ctx, publicID)
	if err != nil {
		return nil, fmt.Errorf("get row for update: %w", err)
	}

	return r.withLists(ctx, stored)
}

// withLists returns a copy of the posting with its lists, and leaves the
// stored posting as it was.
func (r *jobPostingReader) withLists(ctx context.Context, stored *domain.JobPosting) (*domain.JobPosting, error) {
	posting := *stored

	var err error
	if posting.Locations, err = r.jobPostingLocationRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get locations: %w", err)
	}
	if posting.ContractOptions, err = r.jobPostingContractOptionRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get contract options: %w", err)
	}
	if posting.Skills, err = r.jobPostingSkillRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get skills: %w", err)
	}
	if posting.Categories, err = r.jobPostingCategoryRepo.GetByJobPostingID(ctx, posting.ID); err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}

	return &posting, nil
}
