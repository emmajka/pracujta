-- +goose Up
CREATE TABLE jobs.skills (
    code       text        PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz
);
