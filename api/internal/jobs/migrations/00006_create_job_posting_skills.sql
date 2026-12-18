-- +goose Up
CREATE TABLE jobs.job_posting_skills (
    job_posting_id uuid        NOT NULL REFERENCES jobs.job_postings (id),
    position       smallint    NOT NULL,
    skill_code     text        NOT NULL REFERENCES jobs.skills (code),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz,
    PRIMARY KEY (job_posting_id, position),
    CONSTRAINT job_posting_skills_skill_key UNIQUE (job_posting_id, skill_code)
);

CREATE INDEX job_posting_skills_skill_code_idx ON jobs.job_posting_skills (skill_code);
