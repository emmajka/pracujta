# Instructions for the AI assistant

- Scope: global
- Last checked: 2026-12-11

How an AI coding assistant loads its instruction files (our `CLAUDE.md`
files), how long they should be and what belongs in them. The sources
describe one tool and may change, so each claim has a date. Confidence labels
are explained in `README.md`.

## What the sources say
Verified, read on 2026-12-11 on the tool maker's own pages.
- A `CLAUDE.md` is read at the start of every session. Files in
  subdirectories load on demand, when the assistant works with files there.
  https://code.claude.com/docs/en/memory
- Target: under 200 lines per file. Longer files use more context and reduce
  how well the instructions are followed. Same page.
- The file holds facts needed in every session: build commands, conventions,
  layout and "always do X" rules. A multi-step procedure, or something that
  matters for one part of the code, belongs elsewhere. Same page.
- An `@path` import organizes a file but does not reduce its context cost,
  because the imported file loads with the importing one. Same page.
- Instructions should be concrete enough to check, and two instructions that
  contradict each other may be followed arbitrarily. Same page.
- Block-level HTML comments are removed before the file is put into context
  and stay visible when the file is opened with the read tool. Same page.
- The files are context, not enforced configuration. Whether a line is
  followed on a given turn is the model's choice. A rule that must never be
  broken is better enforced by the tool or by checks, and only what the
  assistant cannot learn by reading the repo needs writing down.
  https://code.claude.com/docs/en/best-practices
- Context is a finite resource, so the aim is the smallest set of
  high-signal text. The tool loads `CLAUDE.md` up front and fetches other
  files when needed.
  https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents

## What this means for us
Analysis, not a decision. The placement rule is in `README.md` of this
folder.
- A `CLAUDE.md` holds short, checkable rules: what never to do, what to ask
  first, what to run before saying done, what a plan contains. A guide with
  structure, names, examples and reasons goes in `<component>/docs/`, and the
  `CLAUDE.md` names it in one line.
- `api/CLAUDE.md` had 273 lines before the Testing section was trimmed, and
  265 after. It is still above the 200-line target. The largest sections are
  Structure and HTTP.
- Rules in a `CLAUDE.md` are advice, not enforcement. The ones that must
  never break, such as editing generated mocks or changing a test's
  expectation, rely on the assistant's compliance. Repo-side checks for some
  of them are backlog entry 19.
- Lines that restate what the lint config or the Makefile already show can
  drift from them. A review of `api/CLAUDE.md` for such lines and for size is
  open.
- The 200-line figure, the comment stripping and the on-demand loading are one
  tool's current behavior. Re-check them when the tool's documentation
  changes.

## Not verified
- Whether the 200-line target holds for other model versions or tools.
- How much each section of `api/CLAUDE.md` costs in adherence. No test was
  run.
