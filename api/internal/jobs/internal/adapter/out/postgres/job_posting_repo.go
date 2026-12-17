package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingRepo = (*JobPostingRepo)(nil)

// publicIDConstraint is the unique constraint on job_postings.public_id. It is
// named in the migration, so the name here must match it.
const publicIDConstraint = "job_postings_public_id_key"

type JobPostingRepo struct {
	db *pg.DB
}

func NewJobPostingRepo(db *pg.DB) *JobPostingRepo {
	return &JobPostingRepo{db: db}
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
			work_time,
			seniority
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
			@work_time,
			@seniority
		)`

	_, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"id":           string(posting.ID),
		"public_id":    string(posting.PublicID),
		"title":        posting.Title,
		"status":       string(posting.Status),
		"company_name": pg.NullIfZero(posting.CompanyName),
		"description":  pg.NullIfZero(posting.Description),
		"apply_type":   pg.NullIfZero(string(posting.Apply.Kind)),
		"apply_value":  pg.NullIfZero(posting.Apply.Value),
		"work_time":    pg.NullIfZero(string(posting.WorkTime)),
		"seniority":    pg.NullIfZero(string(posting.Seniority)),
	})
	// Only a broken public ID constraint means a retry with a new ID can work.
	// Any other violation, such as a duplicate id, stays a plain error. A row
	// that breaks both constraints returns the primary key error, because
	// PostgreSQL reported that one first (observed on 18 and 19, not
	// documented). Either way the result is an error.
	if pg.IsUniqueViolation(err, publicIDConstraint) {
		return fmt.Errorf("execute: %w", out.ErrPublicIDTaken)
	}
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return nil
}
