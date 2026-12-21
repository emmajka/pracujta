# 0012: Give ports their own layer next to domain, app and adapter

- Status: superseded by 0019
- Date: 2026-12-15
- Scope: api
- Supersedes: 0003

## Context
Per 0001, modules must stay extractable, so code is grouped by module. 0003
put ports under `app`, so adapters imported from the use cases' layer.

## Decision
We will group code by module first. Each module has `domain`, `port`, `app`
and `adapter` layers. `port` holds `in` and `out`, and `app` holds `usecase`.
Thin modules may stay flat. Layers sit under the module's own `internal/`.

## Consequences
Adapters import ports and never `app`. Other modules use only a module's
public face, and `cmd/server` wires the modules together.
