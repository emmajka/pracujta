-- +goose Up
CREATE TABLE jobs.job_posting_locations (
    job_posting_id  uuid        NOT NULL REFERENCES jobs.job_postings (id),
    position        smallint    NOT NULL,
    location_code   text        NOT NULL REFERENCES jobs.locations (code),
    work_model      text        NOT NULL
        CHECK (work_model IN ('office', 'hybrid', 'remote', 'office_access')),
    street_address  text,
    hybrid_min_days smallint,
    hybrid_max_days smallint,
    hybrid_period   text        CHECK (hybrid_period IN ('week', 'month')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz,
    PRIMARY KEY (job_posting_id, position),
    CONSTRAINT job_posting_locations_option_key UNIQUE NULLS NOT DISTINCT (
        job_posting_id, location_code, work_model, street_address)
);
