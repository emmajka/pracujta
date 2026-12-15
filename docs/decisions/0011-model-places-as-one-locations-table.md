# 0011: Model places as one locations table

<!-- Body limit: 8 wrapped lines of 80 characters, all sections together. -->

- Status: accepted
- Date: 2026-12-15
- Scope: api/jobs
- Supersedes: none

## Context
A posting has cities with work models, and remote areas. Countries, groups
and cities are all places, and a country can be in several groups.

## Decision
We will keep every place in one `locations` table with a type and one parent,
group members in a second table (a group never holds a group), and one
`job_posting_locations` row per work option. The database holds keys and basic
checks only. The domain holds the other rules.

## Consequences
A bug or a hand-written SQL edit can store a row the domain would refuse.
Details: `docs/design/locations.md`.
