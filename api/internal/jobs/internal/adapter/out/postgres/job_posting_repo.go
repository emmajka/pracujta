package postgres

import (
	"context"
	"fmt"

	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingRepo = (*JobPostingRepo)(nil)

type JobPostingRepo struct {
	database *pg.Database
}

func NewJobPostingRepo(database *pg.Database) *JobPostingRepo {
	return &JobPostingRepo{database: database}
}

func (r *JobPostingRepo) Save(ctx context.Context, posting domain.JobPosting) error {
	// Only a public ID conflict is skipped. Any other conflict stays an error.
	const query = `
		INSERT INTO jobs.job_postings (id, public_id, title, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (public_id) DO NOTHING`

	tag, err := r.database.Executor(ctx).Exec(
		ctx, query,
		string(posting.ID), string(posting.PublicID), posting.Title, string(posting.Status),
	)
	if err != nil {
		return fmt.Errorf("insert job posting: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
	}

	return nil
}
