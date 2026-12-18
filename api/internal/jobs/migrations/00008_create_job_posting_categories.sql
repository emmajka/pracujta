-- +goose Up
CREATE TABLE jobs.job_posting_categories (
    job_posting_id uuid        NOT NULL REFERENCES jobs.job_postings (id),
    position       smallint    NOT NULL,
    category_code  text        NOT NULL REFERENCES jobs.categories (code),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz,
    PRIMARY KEY (job_posting_id, position),
    CONSTRAINT job_posting_categories_category_key UNIQUE (job_posting_id, category_code)
);

CREATE INDEX job_posting_categories_category_code_idx ON jobs.job_posting_categories (category_code);
