-- +goose Up
CREATE SCHEMA jobs;

CREATE TABLE jobs.job_postings (
    id           uuid        PRIMARY KEY,
    public_id    text        NOT NULL,
    title        text        NOT NULL,
    status       text        NOT NULL CHECK (status IN ('draft', 'pending_review', 'approved')),
    rev          integer     NOT NULL DEFAULT 1,
    employer_id  uuid        NOT NULL,
    description  text,
    apply_type   text        CHECK (apply_type IN ('link', 'email')),
    apply_value  text,
    work_time    text        CHECK (work_time IN ('full_time', 'part_time')),
    seniority    text        CHECK (seniority IN ('intern', 'junior', 'mid', 'senior', 'lead', 'manager')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz,
    CONSTRAINT job_postings_public_id_key UNIQUE (public_id)
);
