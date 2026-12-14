-- +goose Up
-- Only for tests, not a real migration. The DB tests of platform/pg, which owns
-- no tables, write here. pgtest builds throwaway databases from this folder.
CREATE TABLE writes (id int PRIMARY KEY);
