//nolint:dupl // The same shape as JobPostingSkillRepo, for another table.
package postgres

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingCategoryRepo = (*JobPostingCategoryRepo)(nil)

type JobPostingCategoryRepo struct {
	db *pg.DB
}

func NewJobPostingCategoryRepo(db *pg.DB) *JobPostingCategoryRepo {
	return &JobPostingCategoryRepo{db: db}
}

func (r *JobPostingCategoryRepo) Create(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
	categories []category.Code,
) error {
	if len(categories) == 0 {
		return nil
	}

	const query = `
		INSERT INTO jobs.job_posting_categories (
			job_posting_id,
			position,
			category_code
		)
		SELECT $1, t.position, t.category_code
		FROM unnest($2::smallint[], $3::text[]) AS t (position, category_code)`

	positions := make([]int, len(categories))
	codes := make([]string, len(categories))
	for position, code := range categories {
		positions[position] = position
		codes[position] = string(code)
	}

	_, err := r.db.Executor(ctx).Exec(ctx, query, string(jobPostingID), positions, codes)
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return nil
}
