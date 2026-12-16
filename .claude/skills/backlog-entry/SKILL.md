---
description: Add, move or drop an entry in docs/backlog.md. Use when work is deferred, an open question needs a home, or a backlog entry is finished or dropped.
---

# Backlog entry

The rules are at the top of `docs/backlog.md`, under "How to use it". Read
that section first. This skill is only the order of the steps and never
restates those rules.

## Add an entry
1. Find the next number with the command in "How to use it".
2. Draft the entry in chat, with the fields "How to use it" lists. Add a
   `Source:` line: the discussion and its date.
3. Show the draft and wait for the owner's approval.
4. After approval, put it where "How to use it" says.

## Finish or drop an entry
1. Move the whole entry, with its number and title, into `## Done` or
   `## Dropped`, in number order.
2. Done: replace the body with a short note: when, the commit or PR, and
   anything left open. If the owner has not committed yet, give the date
   and leave the commit for the owner to add.
3. Dropped: replace the body with the reason.

## Verify
Show `grep -n '^### N\.' docs/backlog.md` with one match, in the right
section.
