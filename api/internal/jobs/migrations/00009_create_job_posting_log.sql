-- +goose Up
CREATE TABLE jobs.job_posting_log (
    id             bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_posting_id uuid        NOT NULL REFERENCES jobs.job_postings (id),
    kind           text        NOT NULL CHECK (kind IN ('submitted', 'approved', 'rejected')),
    from_status    text        NOT NULL,
    to_status      text        NOT NULL,
    reason         text,
    rev            integer     NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT job_posting_log_rejection_reason_check CHECK (kind <> 'rejected' OR reason IS NOT NULL)
);

CREATE INDEX job_posting_log_job_posting_id_id_idx
    ON jobs.job_posting_log (job_posting_id, id);
