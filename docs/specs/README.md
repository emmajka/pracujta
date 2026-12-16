# Specs

One spec per build task bigger than one commit (per 0014). A spec says
exactly what one change does and how we check it. It lives while the work
is built, then it is deleted. Template: `template.md`.

## Where a spec sits
| Document | Answers | Lives |
|----------|---------|-------|
| Epic | What users can do and why: journeys, requirements | Until the capability is built |
| Design | How it works technically | As long as the code |
| Decision | Why a hard choice was made | Forever |
| Backlog entry | That it needs doing, and what shows it is done | Forever, in Done when finished |
| Spec | Exactly what this change does, and its tests | Until built |

A task that fits one commit needs no spec. Its backlog entry has a
`Done when:` line instead.

## Links
Links point up, to the document that lives longer, so they do not break.
- A spec names its `Backlog:` entry, what it `Serves:` (journey steps and
  epic requirements) and its `Design:` sections.
- A design names its `Epic:` and the requirements it covers.
- Two links point down. An epic's stories name their backlog entries,
  which are never deleted. An open backlog entry names its `Spec:`, and
  both change in the closing commit.
- A spec never copies a journey, a requirement or a design. It cites them.

## Format
- File name: `<slug>.md`, lowercase words separated by dashes.
- Status: `draft`, then `approved` once the owner approves it.
- At most 60 lines.
- Each "Done when" line names a test before the code is written, with its
  given, when and then. The last line is the checks of the component's
  `CLAUDE.md`.
- Steps are one commit each.
- Notes keep the answers from the interview that the code will not show.

## Rules
- The owner approves the spec before the build. It is committed on its own.
- A fresh session builds it. For each step: write its tests, show them
  failing, wait for the owner's approval, then write the code until they
  pass. A test the owner approved changes only with the owner's approval.
- Before the owner commits a step, a separate review checks the diff
  against the spec, such as `/code-review`. The step's "Done when" lines
  are ticked in its commit.
- Build only what the spec says. A gap or a better idea goes to the owner,
  not into the code.
- Closing, in the last commit: move what lasts into the design or the epic,
  delete the spec, move the backlog entry to Done ("spec deleted, see
  git"), and tick the epic's story.
