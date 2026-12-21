-- +goose Up
CREATE TABLE jobs.job_posting_log (
    id             bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_posting_id uuid        NOT NULL REFERENCES jobs.job_postings (id),
    kind           text        NOT NULL CHECK (kind IN ('submitted')),
    from_status    text        NOT NULL,
    to_status      text        NOT NULL,
    rev            integer     NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX job_posting_log_job_posting_id_id_idx
    ON jobs.job_posting_log (job_posting_id, id);
