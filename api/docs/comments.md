# Comments

- Scope: api

The two exceptions to the comment rules in `api/CLAUDE.md`.

## Decision-critical code
Decision-critical code, such as an ID format or a security choice, may carry
a longer doc comment on its main type. It gives the rationale and the
rejected alternatives. Lines stay within 80 characters. The owner decides
what counts as decision-critical.

## Test markers
In tests, keep the `// Given`, `// When` and `// Then` markers (see
`testing.md`). They show structure and explain nothing.
