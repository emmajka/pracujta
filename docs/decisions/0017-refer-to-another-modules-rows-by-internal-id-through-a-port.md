# 0017: Refer to another module's rows by internal ID, through a port

<!-- Body limit: 8 wrapped lines of 80 characters, all sections together. -->

- Status: accepted
- Date: 2026-12-19
- Scope: api
- Supersedes: none

## Context
A posting must say which employer owns it, but per 0001 `jobs` cannot read
the employers' tables.

## Decision
We will store a reference to another module's row as that module's internal
UUID, with no foreign key across schemas. The API shows the public ID. The
module resolves it, and looks up what it shows, such as a name, through an
outbound port. It does not copy it.

## Consequences
The database cannot check the reference, so the module checks it on write.
Each read costs a call. A copy is made only where a record must stay frozen.
