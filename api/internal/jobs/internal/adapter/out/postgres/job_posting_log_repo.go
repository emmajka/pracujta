package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingLogRepo = (*JobPostingLogRepo)(nil)

type JobPostingLogRepo struct {
	db *pg.DB
}

func NewJobPostingLogRepo(db *pg.DB) *JobPostingLogRepo {
	return &JobPostingLogRepo{db: db}
}

func (r *JobPostingLogRepo) Create(ctx context.Context, entry domain.JobPostingLogEntry) error {
	const query = `
		INSERT INTO jobs.job_posting_log (
			job_posting_id,
			kind,
			from_status,
			to_status,
			rev
		)
		SELECT
			id,
			@kind,
			@from_status,
			@to_status,
			rev
		FROM jobs.job_postings
		WHERE id = @job_posting_id`

	tag, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"job_posting_id": string(entry.JobPostingID),
		"kind":           string(entry.Kind),
		"from_status":    string(entry.FromStatus),
		"to_status":      string(entry.ToStatus),
	})
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrJobPostingNotFound
	}

	return nil
}
