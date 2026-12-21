package postgres

import (
	"context"
	"errors"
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
			employer_id,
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
			@employer_id,
			@description,
			@apply_type,
			@apply_value,
			@work_time,
			@seniority
		)`

	_, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"id":          string(posting.ID),
		"public_id":   string(posting.PublicID),
		"title":       posting.Title,
		"status":      string(posting.Status),
		"employer_id": string(posting.EmployerID),
		"description": pg.NullIfZero(posting.Description),
		"apply_type":  pg.NullIfZero(string(posting.Apply.Kind)),
		"apply_value": pg.NullIfZero(posting.Apply.Value),
		"work_time":   pg.NullIfZero(string(posting.WorkTime)),
		"seniority":   pg.NullIfZero(string(posting.Seniority)),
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

const selectByPublicID = `
		SELECT
			id::text,
			public_id,
			title,
			status,
			rev,
			employer_id::text,
			description,
			apply_type,
			apply_value,
			work_time,
			seniority
		FROM jobs.job_postings
		WHERE public_id = $1`

func (r *JobPostingRepo) GetByPublicID(
	ctx context.Context,
	publicID domain.JobPostingPublicID,
) (*domain.JobPosting, error) {
	return r.get(ctx, selectByPublicID, publicID)
}

func (r *JobPostingRepo) GetByPublicIDForUpdate(
	ctx context.Context,
	publicID domain.JobPostingPublicID,
) (*domain.JobPosting, error) {
	return r.get(ctx, selectByPublicID+" FOR UPDATE", publicID)
}

func (r *JobPostingRepo) UpdateStatus(
	ctx context.Context,
	id domain.JobPostingID,
	from domain.Status,
	to domain.Status,
) (bool, error) {
	const query = `
		UPDATE jobs.job_postings
		SET status = @to_status, updated_at = now()
		WHERE id = @id AND status = @from_status`

	tag, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"id":          string(id),
		"from_status": string(from),
		"to_status":   string(to),
	})
	if err != nil {
		return false, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return tag.RowsAffected() == 1, nil
}

func (r *JobPostingRepo) get(
	ctx context.Context,
	query string,
	publicID domain.JobPostingPublicID,
) (*domain.JobPosting, error) {
	var (
		posting     domain.JobPosting
		description *string
		applyType   *string
		applyValue  *string
		workTime    *string
		seniority   *string
	)
	err := r.db.Executor(ctx).QueryRow(ctx, query, string(publicID)).Scan(
		&posting.ID,
		&posting.PublicID,
		&posting.Title,
		&posting.Status,
		&posting.Rev,
		&posting.EmployerID,
		&description,
		&applyType,
		&applyValue,
		&workTime,
		&seniority,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrJobPostingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query row: %w", pg.WrapError(err))
	}

	posting.Description = pg.ZeroIfNil(description)
	posting.Apply = domain.Apply{
		Kind:  domain.ApplyKind(pg.ZeroIfNil(applyType)),
		Value: pg.ZeroIfNil(applyValue),
	}
	posting.WorkTime = domain.WorkTime(pg.ZeroIfNil(workTime))
	posting.Seniority = domain.Seniority(pg.ZeroIfNil(seniority))

	return &posting, nil
}
