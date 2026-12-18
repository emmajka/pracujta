package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.JobPostingContractOptionRepo = (*JobPostingContractOptionRepo)(nil)

type JobPostingContractOptionRepo struct {
	db *pg.DB
}

func NewJobPostingContractOptionRepo(db *pg.DB) *JobPostingContractOptionRepo {
	return &JobPostingContractOptionRepo{db: db}
}

func (r *JobPostingContractOptionRepo) Create(
	ctx context.Context,
	jobPostingID domain.JobPostingID,
	options []domain.ContractOption,
) error {
	if len(options) == 0 {
		return nil
	}

	const query = `
		INSERT INTO jobs.job_posting_contract_options (
			job_posting_id,
			position,
			contract_type,
			pay_min,
			pay_max,
			pay_currency,
			pay_period,
			pay_basis
		)
		SELECT
			@job_posting_id,
			t.position,
			t.contract_type,
			t.pay_min,
			t.pay_max,
			t.pay_currency,
			t.pay_period,
			t.pay_basis
		FROM unnest(
			@positions::smallint[],
			@contract_types::text[],
			@pay_mins::bigint[],
			@pay_maxes::bigint[],
			@pay_currencies::text[],
			@pay_periods::text[],
			@pay_bases::text[]
		) AS t (
			position,
			contract_type,
			pay_min,
			pay_max,
			pay_currency,
			pay_period,
			pay_basis
		)`

	positions := make([]int, len(options))
	contractTypes := make([]string, len(options))
	payMins := make([]*int64, len(options))
	payMaxes := make([]*int64, len(options))
	payCurrencies := make([]*string, len(options))
	payPeriods := make([]*string, len(options))
	payBases := make([]*string, len(options))
	for position, option := range options {
		positions[position] = position
		contractTypes[position] = string(option.Type)
		if pay := option.Pay; pay != nil {
			payMins[position] = &pay.Min
			payMaxes[position] = &pay.Max
			payCurrencies[position] = &pay.Currency.Code
			payPeriods[position] = new(string(pay.Period))
			payBases[position] = new(string(pay.Basis))
		}
	}

	_, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"job_posting_id": string(jobPostingID),
		"positions":      positions,
		"contract_types": contractTypes,
		"pay_mins":       payMins,
		"pay_maxes":      payMaxes,
		"pay_currencies": payCurrencies,
		"pay_periods":    payPeriods,
		"pay_bases":      payBases,
	})
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return nil
}
