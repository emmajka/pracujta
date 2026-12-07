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

func (r *JobPostingRepo) Save(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error) {
	const query = `
		INSERT INTO jobs.job_postings (title, status)
		VALUES ($1, $2)
		RETURNING id::text`

	var id string
	err := r.pool.QueryRow(ctx, query, posting.Title, string(posting.Status)).Scan(&id)
	if err != nil {
		if _, ok := errors.AsType[*pgconn.ConnectError](err); ok {
			return domain.JobPosting{}, fmt.Errorf("insert job posting: %w: %w", domain.ErrUnavailable, err)
		}

		return domain.JobPosting{}, fmt.Errorf("insert job posting: %w", err)
	}

	posting.ID = id

	return posting, nil
}
