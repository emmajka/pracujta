# Ideas

Things we might do, not yet decided or shaped. One file per idea, named
`<slug>.md`: lowercase words separated by dashes. The slug is its ID.

## Format
```
# Title

- Status: idea
- Date: YYYY-MM-DD
- Scope: global

The idea in a few lines, why it might matter, and the open questions.
```
- Status: `idea` or `dropped`.
- Scope: `global`, a component (`api`, `web`) or `<component>/<module>`.
- Keep a file to about 40 lines. A longer one is ready to become an epic or a
  design document.

## Rules
- An idea is not a commitment and not a plan. Nothing is built from it.
- When an idea becomes an epic, a design document or a backlog entry, move or
  delete the file in the same change. Git keeps the history.
- A dropped idea stays here. Set `Status: dropped` and add a `Reason:` line,
  so we do not discuss it again.
- When an epic starts, read this folder and promote or drop what it affects.
  Without this review the folder becomes a graveyard.

## List the titles
```bash
grep -m1 '^# ' docs/ideas/[a-z]*.md
```
