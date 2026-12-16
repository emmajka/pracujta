-- +goose Up
CREATE TABLE jobs.locations (
    code       text        PRIMARY KEY,
    type       text        NOT NULL CHECK (type IN ('city', 'region', 'country', 'group')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz
);
