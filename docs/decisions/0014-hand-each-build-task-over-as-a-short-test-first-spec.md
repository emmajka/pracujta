# 0014: Hand each build task over as a short, test-first spec

- Status: accepted
- Date: 2026-12-16
- Scope: global
- Supersedes: none

## Context
The plan for a task lived only in chat, and done was the writer's own
claim (`research/agent-task-handoff.md`).

## Decision
We will write a short spec in `docs/specs/` for each build task bigger than
one commit: what it serves, its goal, the tests that prove it and its steps.
The owner approves it, a fresh session builds it tests first, and a separate
review checks the diff against it. A one-commit task uses a backlog entry
with a `Done when:` line instead.

## Consequences
A built spec is deleted, and what lasts moves to its design or epic.
