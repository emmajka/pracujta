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
			reason,
			rev
		)
		SELECT
			id,
			@kind,
			@from_status,
			@to_status,
			@reason,
			rev
		FROM jobs.job_postings
		WHERE id = @job_posting_id`

	tag, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"job_posting_id": string(entry.JobPostingID),
		"kind":           string(entry.Kind),
		"from_status":    string(entry.FromStatus),
		"to_status":      string(entry.ToStatus),
		"reason":         pg.NullIfZero(entry.Reason),
	})
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrJobPostingNotFound
	}

	return nil
}

func (r *JobPostingLogRepo) GetLatest(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
) (*domain.JobPostingLogRecord, error) {
	const query = `
		SELECT kind, reason, created_at
		FROM jobs.job_posting_log
		WHERE job_posting_id = $1
		ORDER BY id DESC
		LIMIT 1`

	var (
		record domain.JobPostingLogRecord
		reason *string
	)
	err := r.db.Executor(ctx).QueryRow(ctx, query, string(jobPostingID)).Scan(
		&record.Kind,
		&reason,
		&record.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // a posting without rows is a normal state
	}
	if err != nil {
		return nil, fmt.Errorf("query row: %w", pg.WrapError(err))
	}

	record.Reason = pg.ZeroIfNil(reason)

	return &record, nil
}
