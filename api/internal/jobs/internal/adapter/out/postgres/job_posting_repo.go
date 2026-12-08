package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
)

var _ out.JobPostingRepo = (*JobPostingRepo)(nil)

type JobPostingRepo struct {
	pool *pgxpool.Pool
}

func NewJobPostingRepo(pool *pgxpool.Pool) *JobPostingRepo {
	return &JobPostingRepo{pool: pool}
}

func (r *JobPostingRepo) Save(ctx context.Context, posting domain.JobPosting) error {
	// Only a public ID conflict is skipped. Any other conflict stays an error.
	const query = `
		INSERT INTO jobs.job_postings (id, public_id, title, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (public_id) DO NOTHING`

	tag, err := r.pool.Exec(
		ctx, query,
		string(posting.ID), string(posting.PublicID), posting.Title, string(posting.Status),
	)
	if err != nil {
		if _, ok := errors.AsType[*pgconn.ConnectError](err); ok {
			return fmt.Errorf("insert job posting: %w: %w", domain.ErrUnavailable, err)
		}

		return fmt.Errorf("insert job posting: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("insert job posting: %w", out.ErrPublicIDTaken)
	}

	return nil
}
