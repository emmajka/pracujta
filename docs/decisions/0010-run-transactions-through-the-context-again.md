# 0010: Run transactions through the context again

- Status: accepted
- Date: 2026-12-14
- Scope: api
- Supersedes: 0008

## Context
Saving a posting will write several rows through more than one repo.

## Decision
We will run such writes through the port `out.TxProvider.InTx`. The
transaction travels in the context, and a repo takes part when it is called
with that context. `platform/pg.DB` implements the port.

## Consequences
Each module has its own `DB`. A nested `InTx` fails with `ErrNestedTx`.
Design: `docs/design/transactions.md`.
