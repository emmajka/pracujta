---
description: Write a spec for a build task in docs/specs/, or build or close an approved one. Use when a backlog entry bigger than one commit is next, or when the owner asks to build from a spec.
---

# Spec

The rules are in `docs/specs/README.md`. Read it first. This skill is only
the order of the steps and never restates those rules.

## Write a spec
1. Read the backlog entry and what it cites: the epic's journeys and
   requirements, the design sections, the decisions. If the task fits one
   commit, propose a `Done when:` line for the entry instead.
2. Interview the owner, a few multiple-choice questions at a time, until the
   goal, what is out of scope, the tests and the steps are clear. Do not ask
   what the docs already answer.
3. Draft the spec in chat from `docs/specs/template.md`, and check it
   against "Format" in the README.
4. Wait for the owner's approval.
5. After approval, write the file with the status `approved`, and add the
   `Spec:` and `Done when:` lines to the backlog entry.
6. Verify and show: the line count, no line over 80 characters, and that
   every `Backlog:`, `Serves:` and `Design:` reference exists.

## Build from a spec
Start in a fresh session. For each step, in order:
1. Write the step's tests from "Done when" and show them failing. Wait for
   the owner's approval of the tests.
2. Write the code until they pass. Run the checks in the component's
   `CLAUDE.md` and show the output.
3. Suggest `/code-review` on the uncommitted diff, and report what it finds.
4. Tick the step's "Done when" lines, then stop until the owner commits.

## Close
In the last step's commit, follow "Closing" in the README's rules.
