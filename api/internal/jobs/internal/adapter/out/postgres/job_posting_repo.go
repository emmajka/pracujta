// Package postgres stores jobs module data in PostgreSQL.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/domain"
)

var _ out.JobPostingRepo = (*JobPostingRepo)(nil)

// JobPostingRepo stores job postings in the jobs.job_postings table.
type JobPostingRepo struct {
	pool *pgxpool.Pool
}

// NewJobPostingRepo returns a repository that uses the given pool.
func NewJobPostingRepo(pool *pgxpool.Pool) *JobPostingRepo {
	return &JobPostingRepo{pool: pool}
}

// Save inserts the posting. The database assigns the ID.
func (r *JobPostingRepo) Save(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error) {
	const query = `
		INSERT INTO jobs.job_postings (title, status)
		VALUES ($1, $2)
		RETURNING id::text`

	var id string
	err := r.pool.QueryRow(ctx, query, posting.Title, string(posting.Status)).Scan(&id)
	if err != nil {
		return domain.JobPosting{}, fmt.Errorf("insert job posting: %w", err)
	}

	posting.ID = id

	return posting, nil
}
