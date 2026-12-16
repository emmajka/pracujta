# 0015: Edit migrations in place until the first deploy

- Status: accepted
- Date: 2026-12-16
- Scope: api
- Supersedes: 0013

## Context
No database outside a developer's machine holds data yet, so a new file per
change only adds noise. Later, undoing a schema change can delete data.

## Decision
We will write migrations without a `-- +goose Down` block and never run
`goose down`. Until the first deploy to a shared database, we edit a
module's migrations in place and reset local databases. After it, a mistake
is fixed by a new migration that works with the previous app version.

## Consequences
After an in-place edit, local and test databases must be reset. A Down
block would undo the Up block in the integration-test template.
