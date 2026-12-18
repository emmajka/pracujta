-- +goose Up
CREATE TABLE jobs.job_posting_contract_options (
    job_posting_id uuid        NOT NULL REFERENCES jobs.job_postings (id),
    position       smallint    NOT NULL,
    contract_type  text        NOT NULL
        CHECK (contract_type IN ('b2b', 'employment', 'mandate', 'specific_task', 'internship')),
    pay_min        bigint,
    pay_max        bigint,
    pay_currency   text        CHECK (pay_currency IN ('PLN', 'EUR', 'USD', 'GBP', 'CHF')),
    pay_period     text        CHECK (pay_period IN ('hour', 'day', 'week', 'month', 'year')),
    pay_basis      text        CHECK (pay_basis IN ('gross', 'net')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz,
    PRIMARY KEY (job_posting_id, position),
    CONSTRAINT job_posting_contract_options_type_key UNIQUE (job_posting_id, contract_type),
    CONSTRAINT job_posting_contract_options_pay_check
        CHECK (num_nulls(pay_min, pay_max, pay_currency, pay_period, pay_basis) IN (0, 5))
);
