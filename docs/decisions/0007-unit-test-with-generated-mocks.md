# 0007: Unit test with generated mocks

- Status: accepted
- Date: 2026-12-08
- Scope: api
- Supersedes: none

## Context
Ports are small and change often. Hand-written test doubles would need upkeep
as the code grows.

## Decision
We will unit test use cases and handlers against mockery mocks of their ports
(testify template, committed next to each port). Other test types get their
own decisions.

## Consequences
testify is a test dependency. mockery is pinned as a `go tool`, so it is built
with the module's Go version. Run `make mocks` after a port changes.
