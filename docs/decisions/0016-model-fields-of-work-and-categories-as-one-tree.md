# 0016: Model fields of work and categories as one tree

<!-- Body limit: 8 wrapped lines of 80 characters, all sections together. -->

- Status: accepted
- Date: 2026-12-18
- Scope: api/jobs
- Supersedes: none

## Context
A posting needs a category, and other fields of work will follow IT. Fields
and categories are one kind of thing at several levels.

## Decision
We will keep fields of work and categories in one `categories` table with a
parent (a root is a field), a posting's category in `job_posting_categories`,
and skill links in `skill_categories`: no link means every field, and a link
only filters and ranks suggestions, never validates a posting.

## Consequences
The domain, not the database, checks that a posting points to a leaf.
Details: `docs/design/categories.md`.
