//nolint:dupl // The same shape as JobPostingCategoryRepo, for another table.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingSkillRepo = (*JobPostingSkillRepo)(nil)

type JobPostingSkillRepo struct {
	db *pg.DB
}

func NewJobPostingSkillRepo(db *pg.DB) *JobPostingSkillRepo {
	return &JobPostingSkillRepo{db: db}
}

func (r *JobPostingSkillRepo) Create(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
	skills []skill.Code,
) error {
	if len(skills) == 0 {
		return nil
	}

	const query = `
		INSERT INTO jobs.job_posting_skills (
			job_posting_id,
			position,
			skill_code
		)
		SELECT $1, t.position, t.skill_code
		FROM unnest($2::smallint[], $3::text[]) AS t (position, skill_code)`

	positions := make([]int, len(skills))
	codes := make([]string, len(skills))
	for position, code := range skills {
		positions[position] = position
		codes[position] = string(code)
	}

	_, err := r.db.Executor(ctx).Exec(ctx, query, string(jobPostingID), positions, codes)
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return nil
}

func (r *JobPostingSkillRepo) GetByJobPostingID(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
) ([]skill.Code, error) {
	const query = `
		SELECT skill_code
		FROM jobs.job_posting_skills
		WHERE job_posting_id = $1
		ORDER BY position`

	rows, err := r.db.Executor(ctx).Query(ctx, query, string(jobPostingID))
	if err != nil {
		return nil, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	skills, err := pgx.CollectRows(rows, pgx.RowTo[skill.Code])
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", pg.WrapError(err))
	}

	return skills, nil
}
