# Handing implementation to an AI agent

- Scope: global
- Last checked: 2026-12-16

How to write a build task so that an AI coding agent can implement it, how
much specification pays off, and how the result is checked. Confidence
labels are explained in `README.md`. The tools change fast, so each claim
has a date. Nothing here is decided.

## The tool maker's advice
Verified, read on 2026-12-16.
https://code.claude.com/docs/en/best-practices
- Give the agent "something it can run that comes back pass or fail": a
  test file, a build's exit code, a linter, a script that diffs output
  against a fixture, a screenshot next to the mockup. Ask for evidence: "the
  command it ran and its output".
- For a feature, have the agent interview the owner until it could write
  the spec, write it to a file, then "start a fresh session to build from
  it", so the build starts with a written definition of done. The spec is
  also what a reviewer checks against.
- A specific prompt names the file, the symptom and what "fixed" looks
  like, and saves a round of corrections.
- A reviewer that has not seen how the code was written helps. A subagent
  limited to Read, Grep and Glob cannot edit, and the tool enforces it.
  Review prompts should say "skip style", because a reviewer "will always
  find something".
- After two failed corrections, clear the session and write a better prompt
  instead of a third.

## Long-running agents (Anthropic engineering)
Verified, read on 2026-12-16.
- 2025-11-26: an initializer session writes a feature list in JSON, a
  progress file and a first commit. Each later session works on one feature
  at a time and may only flip a feature's `passes` field: "It is
  unacceptable to remove or edit tests". JSON was chosen because the model
  is less likely to rewrite it than Markdown. Failures seen: declaring
  victory too early, and marking features done without testing.
  https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents
- 2026-03-24: a planner, a generator and a separate evaluator. Agents
  "reliably skew positive when grading their own work", so a skeptical
  evaluator worked better than self-review, though still not fully strict.
  Before each sprint, generator and evaluator agreed in writing what "done"
  means. Cost: a solo run took 20 minutes and $9, the full harness 6 hours
  and $200. Single runs, no variance reported.
  https://www.anthropic.com/engineering/harness-design-long-running-apps

## Spec-driven development
- Böckeler (2025-10-15, tools tried in September 2025) splits it into
  spec-first, spec-anchored (the spec is kept and evolved) and spec-as-source
  (only the spec is edited). A spec covers one change; a "memory bank"
  (rules files, product and codebase context) covers every session. Kiro
  turned a small bug into 4 user stories with 16 acceptance criteria. Spec
  Kit's markdown was "very verbose and tedious to review", and she would
  "rather review code". Agents both ignored specs and followed them too
  eagerly. She is skeptical of large up-front specs and prefers small
  steps. Verified, read on 2026-12-16.
  https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html
- Thoughtworks rates GitHub Spec Kit "Assess" (2026-04-15). Value: a
  constitution keeps agents inside architectural limits, and spec, plan,
  tasks, code, review surfaced issues earlier. Risks: instruction bloat
  leading to context rot, defensive checks and verbose markdown. Experienced
  engineers get the most from it. Verified, read on 2026-12-16.
  https://www.thoughtworks.com/radar/languages-and-frameworks/github-spec-kit
- Kiro keeps three files per spec: requirements (user stories with EARS
  acceptance criteria, "WHEN … THE SYSTEM SHALL …"), design and tasks.
  (secondary, from search excerpts of its docs)
  https://kiro.dev/docs/specs/concepts

## How much spec
- Osmani (2026-01-13): enough to guide without overwhelming. The more rules,
  the worse each is followed ("curse of instructions"). One focused task at
  a time, each testable on its own. Boundaries in three tiers: always, ask
  first, never. Define done through tests or criteria. Verified, read on
  2026-12-16. https://addyosmani.com/blog/good-spec/
- Eisele (2026-07-17): no single right amount. A small task needs the goal,
  examples, non-goals and acceptance criteria. Deterministic work (CRUD, API
  integrations) repays more spec as BDD and contract tests. Exploratory
  work needs boundaries, not outcomes. "A spec should have an expiration
  date": once code and tests exist, delete prose that restates them, or
  "you end up with two specs". Verified, read on 2026-12-16.
  https://oreilly.com/radar/the-right-amount-of-spec-for-agentic-development

## Tests first
- Willison: writing the tests first and seeing them fail makes working code
  far more likely, and "use red/green TDD" is shorthand every good model
  understands. (secondary, from search excerpts of his guide)
  https://simonwillison.net/guides/agentic-engineering-patterns/red-green-tdd/
- Beck calls agents genies that grant what was asked, not what was meant,
  and calls TDD a "superpower" against their regressions. (secondary,
  podcast notes and write-ups)
  https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes

## Evidence on speed
- METR, early 2025: 16 experienced developers on their own mature
  repositories took 19% longer with AI tools while believing they were 20%
  faster. METR calls the result narrow. (secondary, search excerpts of the
  blog)
  https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/
- DORA 2025: AI adoption correlates with higher throughput and higher
  instability. Working in small batches is one of seven capabilities that
  decide whether AI helps. (secondary, Google's guide and reviews)
  https://cloud.google.com/blog/products/ai-machine-learning/from-adoption-to-impact-putting-the-dora-ai-capabilities-model-to-work

## What this means for our design
Proposals only.
- Our memory bank is strong: `CLAUDE.md` files, decisions, guides and
  `make check`. The gap is the task: the plan lives in chat, and done is
  the writer's own claim.
- A short spec per task, approved by the owner, built test-first in a fresh
  session and reviewed by a separate agent, fits the sources above. It must
  stay short and be deleted when built, or it becomes review overload and a
  second source of truth.
- The largest lever every source names is a pass/fail check. Black-box
  tests (backlog entry 17) and CI (entry 11) matter more than the format of
  the spec.

## Not verified
- METR's and DORA's exact wording: read from search excerpts only.
- Willison's and Beck's exact quotes, and Kiro's current docs.
- The tail of Osmani's article (about 20%) was read as a summary only.
- Whether these results hold for one owner on a young repository like ours.
