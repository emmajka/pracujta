-- +goose Up
CREATE SCHEMA employers;

CREATE TABLE employers.employers (
    id         uuid        PRIMARY KEY,
    public_id  text        NOT NULL,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz,
    CONSTRAINT employers_public_id_key UNIQUE (public_id)
);
