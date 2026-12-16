---
description: Propose, add or supersede a decision record (ADR) in docs/decisions/. Use when a hard-to-reverse choice is made, when the owner asks to record why something is done a certain way, or when an accepted decision must change.
---

# Decision record

The rules are in `docs/decisions/README.md`. Read it first. This skill is
only the order of the steps and never restates those rules.

1. Find the next number:
   `ls docs/decisions | grep -o '^[0-9]\{4\}' | sort -n | tail -1`, plus one.
2. Draft the record in chat, never in a file, from
   `docs/decisions/template.md`. If it changes an accepted decision, it
   supersedes it: restate everything of the old one that still holds,
   because a superseded record is never followed.
3. Check the draft against "Format" in the README before showing it.
4. Show the draft and wait for the owner's approval. If the reason is your
   guess, say so.
5. After approval, write the file and add its row to the index table.
6. When it supersedes one, follow "Rules" in the README for the old record
   and update its index row.
7. Find what refers to the topic: `grep -rn 'NNNN' --include='*.md' .` for
   the old number, and the `CLAUDE.md` sections the decision affects.
   Propose the fixes and make them only with approval.
8. Verify and show: the body line count
   (`awk '/^## /{f=1;next} f&&NF{n++} END{print n}' <file>`), no line over 80
   characters, and the index row.
