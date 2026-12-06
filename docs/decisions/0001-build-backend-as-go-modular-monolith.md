# 0001: Build the backend as a Go modular monolith

- Status: accepted
- Date: 2026-12-06
- Scope: api
- Supersedes: none

## Context
Some modules may need to become separate services later.

## Decision
We will build the backend as one Go service split into modules. Each module
exposes a small public interface and owns its tables and migrations.

## Consequences
Modules must not import each other's internals or touch each other's tables.
The rules are in `api/CLAUDE.md`.
