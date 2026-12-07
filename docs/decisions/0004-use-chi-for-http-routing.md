# 0004: Use chi for HTTP routing

- Status: accepted
- Date: 2026-12-06
- Scope: api
- Supersedes: none

## Context
We need route groups, mounting and middleware on plain `net/http` handlers.

## Decision
We will use go-chi/chi v5 for routing. An OpenAPI tool, most likely Huma on
chi, is planned once contract tests or the frontend need an API contract.

## Consequences
Handlers stay thin and use their own request and response types, so a later
move to Huma only touches the HTTP adapters.
