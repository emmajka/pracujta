# 0013: Write forward-only migrations

- Status: superseded by 0015
- Date: 2026-12-15
- Scope: api
- Supersedes: none

## Context
Undoing a schema change can delete data written since it ran, and Down
blocks are rarely tested. The test template runs each migration file whole.

## Decision
We will write migrations without a `-- +goose Down` block and never run
`goose down`. A mistake is fixed by a new migration. Each migration works
with the previous app version, so an app rollback needs no schema rollback.

## Consequences
`goose down` would only mark a migration as pending. A Down block would also
undo the Up block in the integration-test template.
