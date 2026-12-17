package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingLocationRepo = (*JobPostingLocationRepo)(nil)

type JobPostingLocationRepo struct {
	db *pg.DB
}

func NewJobPostingLocationRepo(db *pg.DB) *JobPostingLocationRepo {
	return &JobPostingLocationRepo{db: db}
}

func (r *JobPostingLocationRepo) Create(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
	locations []location.PostingLocation,
) error {
	const query = `
		INSERT INTO jobs.job_posting_locations (
			job_posting_id,
			position,
			location_code,
			work_model,
			street_address,
			hybrid_min_days,
			hybrid_max_days,
			hybrid_period
		)
		VALUES (
			@job_posting_id,
			@position,
			@location_code,
			@work_model,
			@street_address,
			@hybrid_min_days,
			@hybrid_max_days,
			@hybrid_period
		)`

	for position, postingLocation := range locations {
		attendance := postingLocation.HybridAttendance
		_, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
			"job_posting_id":  string(jobPostingID),
			"position":        position,
			"location_code":   string(postingLocation.Code),
			"work_model":      string(postingLocation.WorkModel),
			"street_address":  pg.NullIfZero(postingLocation.StreetAddress),
			"hybrid_min_days": pg.NullIfZero(attendance.MinDays),
			"hybrid_max_days": pg.NullIfZero(attendance.MaxDays),
			"hybrid_period":   pg.NullIfZero(string(attendance.Period)),
		})
		if err != nil {
			return fmt.Errorf("execute: %w", pg.WrapError(err))
		}
	}

	return nil
}
