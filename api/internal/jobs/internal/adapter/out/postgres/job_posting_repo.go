package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingRepo = (*JobPostingRepo)(nil)

// publicIDConstraint is the unique constraint on job_postings.public_id. It is
// named in the migration, so the name here must match it.
const publicIDConstraint = "job_postings_public_id_key"

type JobPostingRepo struct {
	pool *pgxpool.Pool
}

func NewJobPostingRepo(pool *pgxpool.Pool) *JobPostingRepo {
	return &JobPostingRepo{pool: pool}
}

func (r *JobPostingRepo) Create(ctx context.Context, posting *domain.JobPosting) error {
	const query = `
		INSERT INTO jobs.job_postings (id, public_id, title, status)
		VALUES ($1, $2, $3, $4)`

	_, err := r.pool.Exec(
		ctx, query,
		string(posting.ID), string(posting.PublicID), posting.Title, string(posting.Status),
	)
	// Only a broken public ID constraint means a retry with a new ID can work.
	// Any other violation, such as a duplicate id, stays a plain error. A row
	// that breaks both constraints returns the primary key error, because
	// PostgreSQL reported that one first (observed on 18 and 19, not
	// documented). Either way the result is an error.
	if pg.IsUniqueViolation(err, publicIDConstraint) {
		return fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
	}
	if err != nil {
		return fmt.Errorf("insert job posting: %w", pg.WrapError(err))
	}

	return nil
}
