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
		VALUES (
			@job_posting_id,
			@position,
			@contract_type,
			@pay_min,
			@pay_max,
			@pay_currency,
			@pay_period,
			@pay_basis
		)`

	for position, option := range options {
		args := pgx.StrictNamedArgs{
			"job_posting_id": string(jobPostingID),
			"position":       position,
			"contract_type":  string(option.Type),
			"pay_min":        nil,
			"pay_max":        nil,
			"pay_currency":   nil,
			"pay_period":     nil,
			"pay_basis":      nil,
		}
		if pay := option.Pay; pay != nil {
			args["pay_min"] = pay.Min
			args["pay_max"] = pay.Max
			args["pay_currency"] = pay.Currency.Code
			args["pay_period"] = string(pay.Period)
			args["pay_basis"] = string(pay.Basis)
		}
		if _, err := r.db.Executor(ctx).Exec(ctx, query, args); err != nil {
			return fmt.Errorf("execute: %w", pg.WrapError(err))
		}
	}

	return nil
}
