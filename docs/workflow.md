# Workflow

How a piece of work moves from an idea to done. Each stage has an exit check,
so nothing is lost and nothing is built before it is understood. The stages
are our own choice. The software life cycle standard (ISO/IEC/IEEE 12207)
is reported to leave the order to the user. Not verified: its page could not
be read.

## Stages
| Stage | Where it lives | Exit check |
|-------|----------------|------------|
| Discover | `ideas/` | The owner says it is worth shaping |
| Shape | an epic in `epics/` | The owner approves the shape |
| Design | `design/`, a component's `docs/`, a decision record | Decisions accepted, open questions settled or listed |
| Plan | backlog entries, and a spec in `specs/` for work bigger than a commit (per 0014) | The owner approves the spec, or the entry's `Done when:` |
| Build | code and tests, tests first, in a fresh session, one step per commit | Checks pass, output shown |
| Verify | tests, checks, a separate review against the spec and the epic | Requirements met, or gaps listed |
| Operate | runbooks (none yet, and no `Dockerfile` or CI, backlog entry 11) | |
| Maintain | findings go back to the backlog or `ideas/` | |

A change that fits one commit and needs no decision goes straight to Plan:
a backlog entry with a `Done when:` line, or a request in chat, then a plan.
Shape and Design are for work bigger than a commit, or for something
unclear.

## Idea to done
idea, then epic, then decisions, then backlog entries, then a spec while
the work is built, then done. Each step removes the item from the earlier
place or points to it, so one thing never lives in two places. A dropped
idea stays in `ideas/` with its reason.

## Statuses
- Idea: `idea`, `dropped`.
- Vision and roadmap: `draft` until the owner approves them, then
  `accepted`.
- Epic: `draft`, `shaped`, `in progress`, `built`, `dropped`. It is `shaped`
  once the owner has approved it.
- Design document: `not built`, `built`, `dropped`.
- Decision record: see `decisions/README.md`.
- Backlog: see `backlog.md`.
- Spec: `draft`, `approved`, then deleted. See `specs/README.md`.

## Epics
These rules apply once the first epic exists.
- An epic is a capability, end to end (the job posting lifecycle, applying to
  a job). Never a layer such as "infrastructure".
- An epic file has: the problem, the appetite (a time budget, not an
  estimate), a solution sketch with flows, what is out of scope, numbered
  requirements, open questions, and stories as a checklist. A story is one
  line with its backlog entry number. It carries `[api]` or `[web]` only
  when the epic spans components.
- Backlog entries for an epic are written when the epic is next, not earlier.
- A backlog entry may name its epic. An entry that fits one commit needs
  none. Work bigger than a commit has an epic, or a design document that the
  entry links to.

## Ready and done
- Ready: the entry fits one commit and has a `Done when:` line, or its spec
  is approved. The decisions it depends on are accepted.
- Done: the checks in the component's `CLAUDE.md` ran and their output was
  shown. The tests follow the component's testing guide. The docs and
  comments the change touched are updated. A hard-to-reverse choice has a
  decision record. The entry is in Done with its commit or PR, and the epic's
  checklist is updated. A spec is closed as `specs/README.md` says.
- After done: for each correction the owner had to make during the task,
  propose the rule, check or doc change that would have prevented it, so the
  next task needs fewer. The owner approves each one.

## Moving to tools
Plain fields keep a later move to an issue tracker or a wiki cheap.
- Backlog entries keep to a number, a title, a type, an optional epic,
  design and spec, a done-when line, a source and a description. The
  number is a stable ID, so a short script can turn the entries into a CSV
  import.
- Jira Cloud's CSV import matches a child to its parent by a unique numeric
  issue ID in a Parent column, and the parent row comes first. This was
  checked for company-managed projects only. See
  https://support.atlassian.com/jira/kb/keep-issue-parent-child-mapping-during-csv-import-to-jira-cloud/
- Confluence is reported to have no native bulk Markdown import, so pages
  would move by hand or with a Marketplace app. Not verified: the sources
  are an old feature request and vendor listings.

## Where documents live
See `README.md` in this folder.
