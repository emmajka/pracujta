# 0008: Defer database transactions

- Status: superseded by 0010
- Date: 2026-12-09
- Scope: api
- Supersedes: 0006

## Context
No use case needs several writes to succeed together yet. A single statement
is atomic, so the public ID retry needs no transaction.

## Decision
We will not build transaction handling until a use case needs several writes
together. Repos use the module's pool directly. The parked design is in
`docs/design/transactions.md`.

## Consequences
This supersedes 0006. When a use case needs a transaction, the design comes
back, with a new decision if it changes.
