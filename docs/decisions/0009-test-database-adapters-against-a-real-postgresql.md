# 0009: Test database adapters against a real PostgreSQL

- Status: accepted
- Date: 2026-12-10
- Scope: api
- Supersedes: none

## Context
Mocks cannot show that our SQL, constraint names and migrations work. A real
database can.

## Decision
We will test each database adapter against a real PostgreSQL, one database per
test, cloned from a migrated template (pgdbtemplate), on a compose service.
These tests carry the build tag `integration`. Use cases stay unit tests with
mocks, per 0007.

## Consequences
Running them needs Docker, on PostgreSQL 18 and 19. A hand-written helper
replaces the library if it stagnates.
