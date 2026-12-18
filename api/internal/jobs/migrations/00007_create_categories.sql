-- +goose Up
CREATE TABLE jobs.categories (
    code        text        PRIMARY KEY,
    parent_code text        REFERENCES jobs.categories (code),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz
);
