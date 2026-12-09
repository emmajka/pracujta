# 0006: Run transactions through the context

- Status: superseded by 0008
- Date: 2026-12-08
- Scope: api
- Supersedes: none

## Context
Some writes must succeed or fail together. Repos should not manage that.

## Decision
We will run such writes through the port `out.TxProvider.InTx`. The
transaction travels in the context, and a repo takes part when it is called
with that context. `platform/pg.Database` implements the port and gives repos
their connection.

## Consequences
Each module builds its own `Database`, which ignores another module's
transaction. A nested `InTx` fails with `ErrNestedTx`. A repo called outside
`InTx` runs each statement on its own.
