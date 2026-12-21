# 0019: Add a service layer to app for work that use cases share

- Status: accepted
- Date: 2026-12-21
- Scope: api
- Supersedes: 0012

## Context
Per 0001, modules must stay extractable. Two use cases read a complete
job posting from five repos. That is no use case and no domain rule.

## Decision
We will group code by module first. Each module has `domain`, `port`, `app`
and `adapter` layers. `port` holds `in` and `out`, and `app` holds `usecase`
and `service`. Thin modules may stay flat. Layers sit under the module's own
`internal/`. A service holds work that several use cases share, and no
business rule. It uses out ports, and only use cases use it.

## Consequences
Use cases import services, never the reverse. Adapters never import `app`.
