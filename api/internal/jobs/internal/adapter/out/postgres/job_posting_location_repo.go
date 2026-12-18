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
	if len(locations) == 0 {
		return nil
	}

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
		SELECT
			@job_posting_id,
			t.position,
			t.location_code,
			t.work_model,
			t.street_address,
			t.hybrid_min_days,
			t.hybrid_max_days,
			t.hybrid_period
		FROM unnest(
			@positions::smallint[],
			@location_codes::text[],
			@work_models::text[],
			@street_addresses::text[],
			@hybrid_min_days::smallint[],
			@hybrid_max_days::smallint[],
			@hybrid_periods::text[]
		) AS t (
			position,
			location_code,
			work_model,
			street_address,
			hybrid_min_days,
			hybrid_max_days,
			hybrid_period
		)`

	positions := make([]int, len(locations))
	locationCodes := make([]string, len(locations))
	workModels := make([]string, len(locations))
	streetAddresses := make([]*string, len(locations))
	hybridMinDays := make([]*int, len(locations))
	hybridMaxDays := make([]*int, len(locations))
	hybridPeriods := make([]*string, len(locations))
	for position, postingLocation := range locations {
		attendance := postingLocation.HybridAttendance
		positions[position] = position
		locationCodes[position] = string(postingLocation.Code)
		workModels[position] = string(postingLocation.WorkModel)
		streetAddresses[position] = pg.NullIfZero(postingLocation.StreetAddress)
		hybridMinDays[position] = pg.NullIfZero(attendance.MinDays)
		hybridMaxDays[position] = pg.NullIfZero(attendance.MaxDays)
		hybridPeriods[position] = pg.NullIfZero(string(attendance.Period))
	}

	_, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"job_posting_id":   string(jobPostingID),
		"positions":        positions,
		"location_codes":   locationCodes,
		"work_models":      workModels,
		"street_addresses": streetAddresses,
		"hybrid_min_days":  hybridMinDays,
		"hybrid_max_days":  hybridMaxDays,
		"hybrid_periods":   hybridPeriods,
	})
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return nil
}

func (r *JobPostingLocationRepo) GetByJobPostingID(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
) ([]location.PostingLocation, error) {
	const query = `
		SELECT
			location_code,
			work_model,
			street_address,
			hybrid_min_days,
			hybrid_max_days,
			hybrid_period
		FROM jobs.job_posting_locations
		WHERE job_posting_id = $1
		ORDER BY position`

	rows, err := r.db.Executor(ctx).Query(ctx, query, string(jobPostingID))
	if err != nil {
		return nil, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	locations, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (location.PostingLocation, error) {
		var (
			postingLocation location.PostingLocation
			streetAddress   *string
			minDays         *int
			maxDays         *int
			period          *string
		)
		scanErr := row.Scan(
			&postingLocation.Code,
			&postingLocation.WorkModel,
			&streetAddress,
			&minDays,
			&maxDays,
			&period,
		)
		if scanErr != nil {
			return location.PostingLocation{}, fmt.Errorf("scan row: %w", scanErr)
		}
		postingLocation.StreetAddress = pg.ZeroIfNil(streetAddress)
		postingLocation.HybridAttendance = location.HybridAttendance{
			MinDays: pg.ZeroIfNil(minDays),
			MaxDays: pg.ZeroIfNil(maxDays),
			Period:  location.HybridPeriod(pg.ZeroIfNil(period)),
		}

		return postingLocation, nil
	})
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", pg.WrapError(err))
	}

	return locations, nil
}
