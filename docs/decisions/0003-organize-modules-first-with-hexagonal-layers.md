# 0003: Organize modules first, with hexagonal layers inside

- Status: superseded by 0012
- Date: 2026-12-06
- Scope: api
- Supersedes: none

## Context
Per 0001, modules must stay extractable. Grouping code by layer across
modules would scatter each module over several trees.

## Decision
We will group code by module first. Each module has `domain`, `app` and
`adapter` layers. `app` holds `usecase`, `port/in` and `port/out`. Thin
modules may stay flat. Layers sit under the module's own `internal/` folder.

## Consequences
Other modules use only a module's public face. Adapters depend on ports, not
on use cases, and `cmd/server` wires the modules together.
