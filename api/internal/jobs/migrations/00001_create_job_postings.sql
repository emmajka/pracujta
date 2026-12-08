-- +goose Up
CREATE SCHEMA jobs;

CREATE TABLE jobs.job_postings (
    id         uuid        PRIMARY KEY,
    title      text        NOT NULL,
    status     text        NOT NULL CHECK (status IN ('draft')),
    created_at timestamptz NOT NULL DEFAULT now()
);
