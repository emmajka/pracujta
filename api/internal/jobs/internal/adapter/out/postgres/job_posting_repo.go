package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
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
		INSERT INTO jobs.job_postings (
			id,
			public_id,
			title,
			status,
			company_name,
			description,
			apply_type,
			apply_value,
			work_time
		)
		VALUES (
			@id,
			@public_id,
			@title,
			@status,
			@company_name,
			@description,
			@apply_type,
			@apply_value,
			@work_time
		)`

	_, err := r.pool.Exec(ctx, query, pgx.StrictNamedArgs{
		"id":           string(posting.ID),
		"public_id":    string(posting.PublicID),
		"title":        posting.Title,
		"status":       string(posting.Status),
		"company_name": nullIfEmpty(posting.CompanyName),
		"description":  nullIfEmpty(posting.Description),
		"apply_type":   nullIfEmpty(string(posting.Apply.Kind)),
		"apply_value":  nullIfEmpty(posting.Apply.Value),
		"work_time":    nullIfEmpty(string(posting.WorkTime)),
	})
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

// nullIfEmpty stores a field the employer left out, an empty string in the
// domain, as NULL.
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
