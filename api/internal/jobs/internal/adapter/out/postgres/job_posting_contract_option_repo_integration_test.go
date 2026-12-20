//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
)

const jobPostingContractOptionRepoPostingID = "0190a000-0000-7000-8000-000000000001"

type jobPostingContractOptionRepoTest struct {
	pool *pgxpool.Pool
	db   *pg.DB

	target *postgres.JobPostingContractOptionRepo
}

// newJobPostingContractOptionRepoTestSetup stores the posting that the option
// rows point to.
func newJobPostingContractOptionRepoTestSetup(t *testing.T) jobPostingContractOptionRepoTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	db := pg.NewDB(pool)
	_, err := pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ($1, 'aaaaaaaaaa', 'Go developer', 'draft', '0190a000-0000-7000-8000-00000000e001')", jobPostingContractOptionRepoPostingID)
	require.NoError(t, err)

	return jobPostingContractOptionRepoTest{
		pool: pool,
		db:   db,

		target: postgres.NewJobPostingContractOptionRepo(db),
	}
}

func TestJobPostingContractOptionRepo_Create_StoresInOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingContractOptionRepoTestSetup(t)

	// Given
	options := []domain.ContractOption{
		{
			Type: "employment",
			Pay: &pay.Pay{
				Min:      2000050,
				Max:      2500000,
				Currency: pay.NewCurrency("PLN"),
				Period:   "month",
				Basis:    "gross",
			},
		},
		{Type: "b2b"},
	}
	type row struct {
		PostingID    string
		Position     int
		ContractType string
		PayMin       *int64
		PayMax       *int64
		PayCurrency  *string
		PayPeriod    *string
		PayBasis     *string
		CreatedNow   bool
		NeverUpdated bool
	}
	id := "0190a000-0000-7000-8000-000000000001"
	expected := []row{
		{id, 0, "employment", new(int64(2000050)), new(int64(2500000)), new("PLN"), new("month"), new("gross"), true, true},
		{id, 1, "b2b", nil, nil, nil, nil, nil, true, true},
	}

	// When
	err := ts.target.Create(t.Context(), jobPostingContractOptionRepoPostingID, options)

	// Then
	require.NoError(t, err)
	rows, err := ts.pool.Query(t.Context(), `SELECT job_posting_id::text, position, contract_type,
		pay_min, pay_max, pay_currency, pay_period, pay_basis,
		created_at > now() - interval '1 minute', updated_at IS NULL
		FROM jobs.job_posting_contract_options ORDER BY position`)
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingContractOptionRepo_Create_StoresEverySupportedCurrency(t *testing.T) {
	t.Parallel()

	for _, currency := range pay.SupportedCurrencies() {
		t.Run(currency.Code, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingContractOptionRepoTestSetup(t)

			// Given
			options := []domain.ContractOption{{
				Type: "b2b",
				Pay:  &pay.Pay{Min: 100, Max: 200, Currency: currency, Period: "month", Basis: "net"},
			}}

			// When
			actual := ts.target.Create(t.Context(), jobPostingContractOptionRepoPostingID, options)

			// Then
			require.NoError(t, actual)
		})
	}
}

func TestJobPostingContractOptionRepo_Create_Rejects(t *testing.T) {
	t.Parallel()

	// Each bad row follows a good one, so no rows means the good one was
	// rolled back too.
	good := domain.ContractOption{Type: "employment"}
	basePay := pay.Pay{Min: 100, Max: 200, Currency: pay.NewCurrency("PLN"), Period: "month", Basis: "net"}
	tests := []struct {
		name               string
		options            []domain.ContractOption
		expectedCode       string
		expectedConstraint string
	}{
		{
			name:               "repeated contract type",
			options:            []domain.ContractOption{good, good},
			expectedCode:       "23505",
			expectedConstraint: "job_posting_contract_options_type_key",
		},
		{
			name:               "unknown contract type",
			options:            []domain.ContractOption{good, {Type: "freelance"}},
			expectedCode:       "23514",
			expectedConstraint: "job_posting_contract_options_contract_type_check",
		},
		{
			name: "unknown currency",
			options: []domain.ContractOption{good, {Type: "b2b", Pay: &pay.Pay{
				Min: basePay.Min, Max: basePay.Max, Currency: pay.Currency{Code: "XXX", Decimals: 2},
				Period: basePay.Period, Basis: basePay.Basis,
			}}},
			expectedCode:       "23514",
			expectedConstraint: "job_posting_contract_options_pay_currency_check",
		},
		{
			name: "unknown period",
			options: []domain.ContractOption{good, {Type: "b2b", Pay: &pay.Pay{
				Min: basePay.Min, Max: basePay.Max, Currency: basePay.Currency, Period: "decade", Basis: basePay.Basis,
			}}},
			expectedCode:       "23514",
			expectedConstraint: "job_posting_contract_options_pay_period_check",
		},
		{
			name: "unknown basis",
			options: []domain.ContractOption{good, {Type: "b2b", Pay: &pay.Pay{
				Min: basePay.Min, Max: basePay.Max, Currency: basePay.Currency, Period: basePay.Period, Basis: "brut",
			}}},
			expectedCode:       "23514",
			expectedConstraint: "job_posting_contract_options_pay_basis_check",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingContractOptionRepoTestSetup(t)

			// When
			actual := ts.db.InTx(t.Context(), func(ctx context.Context) error {
				return ts.target.Create(ctx, jobPostingContractOptionRepoPostingID, tt.options)
			})

			// Then
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			pgErr, ok := errors.AsType[*pgconn.PgError](actual)
			require.True(t, ok)
			assert.Equal(t, tt.expectedCode, pgErr.Code)
			assert.Equal(t, tt.expectedConstraint, pgErr.ConstraintName)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_contract_options").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingContractOptionRepo_Create_StoresNothingWhenOneRowIsRejected(t *testing.T) {
	t.Parallel()
	ts := newJobPostingContractOptionRepoTestSetup(t)

	// Given
	options := []domain.ContractOption{{Type: "employment"}, {Type: "b2b"}, {Type: "freelance"}}

	// When
	actual := ts.target.Create(t.Context(), jobPostingContractOptionRepoPostingID, options)

	// Then
	require.Error(t, actual)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_contract_options").Scan(&count))
	assert.Zero(t, count)
}

func TestJobPostingContractOptionRepo_Create_RejectsTakenPosition(t *testing.T) {
	t.Parallel()
	ts := newJobPostingContractOptionRepoTestSetup(t)

	// Given
	stored := []domain.ContractOption{{Type: "employment"}}
	require.NoError(t, ts.target.Create(t.Context(), jobPostingContractOptionRepoPostingID, stored))
	other := []domain.ContractOption{{Type: "b2b"}}

	// When
	actual := ts.target.Create(t.Context(), jobPostingContractOptionRepoPostingID, other)

	// Then
	pgErr, ok := errors.AsType[*pgconn.PgError](actual)
	require.True(t, ok)
	assert.Equal(t, "23505", pgErr.Code)
	assert.Equal(t, "job_posting_contract_options_pkey", pgErr.ConstraintName)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_contract_options").Scan(&count))
	assert.Equal(t, 1, count)
}

func TestJobPostingContractOptionRepo_Create_StoresNothingWhenContextEnds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		newContext  func(t *testing.T) context.Context
		expectedErr error
	}{
		{
			name: "canceled",
			newContext: func(t *testing.T) context.Context {
				t.Helper()
				ctx, cancel := context.WithCancel(t.Context())
				cancel()

				return ctx
			},
			expectedErr: context.Canceled,
		},
		{
			name: "deadline exceeded",
			newContext: func(t *testing.T) context.Context {
				t.Helper()
				ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
				t.Cleanup(cancel)

				return ctx
			},
			expectedErr: context.DeadlineExceeded,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingContractOptionRepoTestSetup(t)

			// Given
			ctx := tt.newContext(t)
			options := []domain.ContractOption{{Type: "b2b"}}

			// When
			actual := ts.target.Create(ctx, jobPostingContractOptionRepoPostingID, options)

			// Then
			require.ErrorIs(t, actual, tt.expectedErr)
			require.NotErrorIs(t, actual, errs.ErrUnavailable)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_contract_options").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestJobPostingContractOptionRepo_GetByJobPostingID_ReturnsOptionsInPositionOrder(t *testing.T) {
	t.Parallel()
	ts := newJobPostingContractOptionRepoTestSetup(t)

	// Given
	// The rows are stored out of order, so only the query can put them right.
	_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_contract_options (
		job_posting_id, position, contract_type,
		pay_min, pay_max, pay_currency, pay_period, pay_basis
	) VALUES
		($1, 1, 'b2b', 2000050, 3000000, 'PLN', 'month', 'net'),
		($1, 2, 'mandate', 500, 500, 'EUR', 'hour', 'gross'),
		($1, 0, 'employment', NULL, NULL, NULL, NULL, NULL)`, jobPostingContractOptionRepoPostingID)
	require.NoError(t, err)
	expected := []domain.ContractOption{
		{Type: "employment"},
		{Type: "b2b", Pay: &pay.Pay{
			Min:      2000050,
			Max:      3000000,
			Currency: pay.Currency{Code: "PLN", Decimals: 2},
			Period:   "month",
			Basis:    "net",
		}},
		{Type: "mandate", Pay: &pay.Pay{
			Min:      500,
			Max:      500,
			Currency: pay.Currency{Code: "EUR", Decimals: 2},
			Period:   "hour",
			Basis:    "gross",
		}},
	}

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingContractOptionRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestJobPostingContractOptionRepo_GetByJobPostingID_ReturnsNothingForPostingWithoutRows(t *testing.T) {
	t.Parallel()
	ts := newJobPostingContractOptionRepoTestSetup(t)

	// Given
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 'bbbbbbbbbb', 'Other', 'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_posting_contract_options "+
		"(job_posting_id, position, contract_type) "+
		"VALUES ('0190a000-0000-7000-8000-000000000002', 0, 'b2b')")
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingContractOptionRepoPostingID)

	// Then
	require.NoError(t, err)
	assert.Empty(t, actual)
}

func TestJobPostingContractOptionRepo_SchemaRejectsHalfFilledPay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		min      *int64
		max      *int64
		currency *string
		period   *string
		basis    *string
	}{
		{name: "only min", min: new(int64(100))},
		{name: "only max", max: new(int64(200))},
		{name: "only currency", currency: new("PLN")},
		{name: "only period", period: new("month")},
		{name: "only basis", basis: new("net")},
		{name: "everything but min", max: new(int64(200)), currency: new("PLN"), period: new("month"), basis: new("net")},
		{name: "everything but basis", min: new(int64(100)), max: new(int64(200)), currency: new("PLN"), period: new("month")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newJobPostingContractOptionRepoTestSetup(t)

			// When
			_, err := ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_contract_options (
				job_posting_id, position, contract_type,
				pay_min, pay_max, pay_currency, pay_period, pay_basis
			) VALUES ($1, 0, 'b2b', $2, $3, $4, $5, $6)`,
				jobPostingContractOptionRepoPostingID, tt.min, tt.max, tt.currency, tt.period, tt.basis)

			// Then
			pgErr, ok := errors.AsType[*pgconn.PgError](err)
			require.True(t, ok)
			assert.Equal(t, "23514", pgErr.Code)
			assert.Equal(t, "job_posting_contract_options_pay_check", pgErr.ConstraintName)
			var count int
			require.NoError(t, ts.pool.QueryRow(t.Context(),
				"SELECT count(*) FROM jobs.job_posting_contract_options").Scan(&count))
			assert.Equal(t, 0, count)
		})
	}
}

func TestJobPostingContractOptionRepo_GetByJobPostingID_RejectsUnsupportedCurrency(t *testing.T) {
	t.Parallel()
	ts := newJobPostingContractOptionRepoTestSetup(t)

	// Given
	// The CHECK keeps such a row out, so the test drops it to store one.
	_, err := ts.pool.Exec(t.Context(), "ALTER TABLE jobs.job_posting_contract_options "+
		"DROP CONSTRAINT job_posting_contract_options_pay_currency_check")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_contract_options (
		job_posting_id, position, contract_type,
		pay_min, pay_max, pay_currency, pay_period, pay_basis
	) VALUES ($1, 0, 'b2b', 100, 200, 'XXX', 'month', 'net')`, jobPostingContractOptionRepoPostingID)
	require.NoError(t, err)

	// When
	actual, err := ts.target.GetByJobPostingID(t.Context(), jobPostingContractOptionRepoPostingID)

	// Then
	require.Error(t, err)
	require.NotErrorIs(t, err, errs.ErrUnavailable)
	assert.Nil(t, actual)
}
