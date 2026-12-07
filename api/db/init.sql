-- Creates the jobs schema on the first start of a fresh database volume.
-- Stopgap until a migration tool is chosen.

CREATE SCHEMA IF NOT EXISTS jobs;

CREATE TABLE IF NOT EXISTS jobs.job_postings (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    title      text        NOT NULL,
    status     text        NOT NULL CHECK (status IN ('draft')),
    created_at timestamptz NOT NULL DEFAULT now()
);
