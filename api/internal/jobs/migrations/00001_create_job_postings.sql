-- +goose Up
CREATE SCHEMA jobs;

CREATE TABLE jobs.job_postings (
    id         uuid        PRIMARY KEY,
    public_id  text        NOT NULL,
    title      text        NOT NULL,
    status     text        NOT NULL CHECK (status IN ('draft')),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT job_postings_public_id_key UNIQUE (public_id)
);
