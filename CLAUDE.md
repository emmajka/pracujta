# Pracujta

Working name for a job board for the Polish market. Launch focus: IT jobs.
The design must allow other domains (e.g. chemistry, medicine) to be added
later. Revenue model: employers pay to post jobs. Private, stealth repository.

## Working rules (the owner's rules, follow strictly)
- Never run `git add`, `git commit` or `git push`. The owner stages, commits
  and pushes manually. Leave all changes uncommitted for review.
- Never modify git history (amend, rebase, reset, force-push) without
  explicit approval.
- Other state-changing git commands (create branches, stash, checkout,
  reset) need the owner's explicit approval.
- `.claude/settings.json` blocks the first rule. Its ask rules for the
  others did not prompt in auto mode when tested (2026-12-15), so in that
  mode they rely on this file.
- Do not create, edit or delete files without presenting a plan first and
  waiting for confirmation. Approval covers that plan only; ask again for
  later changes.
- Allowed without asking: reading files; read-only git (`status`, `diff`,
  `log`); read-only web research; temporary files in the session scratchpad
  outside the repo; running builds, vet and lint once they exist; running
  `make test-integration` and `make test-db-clean` in `api/`. Still ask
  before installing dependencies or touching Docker or databases otherwise.
- Saving memory notes also needs approval. Propose them in one batch at the
  end of a topic.
- Language: English only for code, comments, identifiers, docs, commit
  messages and CLAUDE.md files. Never write Polish or other languages
  there. The product will serve several languages (Polish, English, more
  later); content in those languages is data, never code (per 0002).
- If something is ambiguous, ask. Do not guess.
- Discuss design decisions before building. Give a recommendation, not a
  survey of options.
- One concern per change, sized to a single commit. No unrelated refactors
  or "improvements" unless the owner asks.
- Sessions can run in parallel, one per component. A session edits only its
  own component's folder. It proposes changes to `docs/` and to other
  components in its report, and does not make them.
- Verify before saying work is done: run the checks that exist and show the
  output.
- Research: facts with sources, not rumors or guesses. Say what you could
  not verify (format: `docs/research/README.md`).
- No AI features (chatbots etc.) for now.
- Deferred work and open questions go to `docs/backlog.md` (rules at its
  top); propose an entry when we defer something. Ideas that are not
  decided go to `docs/ideas/`.

## Repo map
- `api/`: Go backend, a modular monolith. See `api/CLAUDE.md`.
- `search/`: a search service spike in Rust. See `search/CLAUDE.md`. Not
  decided: backlog entry 44.
- `docs/`: cross-cutting documents: workflow, vision, roadmap, backlog,
  ideas, research, designs and decisions. Index and placement rules:
  `docs/README.md`. Read only the file relevant to the task.
  - `docs/decisions/`: accepted decisions. Read its `README.md` before
    design work, and before creating, changing or relying on a decision.
  - `docs/research/`: sourced research, one file per topic. The list is in
    `docs/README.md`. Read only the file relevant to the task.
  - `docs/epics/`: one file per major capability. The list is in
    `docs/README.md`.
- A component keeps the documents only it needs in its own `docs/` folder,
  such as `api/docs/testing.md`.
- `api/`, `search/` and `docs/` are in scope for now.

## Workflow
- Work follows `docs/workflow.md`: idea, shape, design, plan, build, verify.
  Each stage has an exit check, and the owner approves the spec or the plan
  before the build (per 0014).
- Before writing or building a spec, read `docs/specs/README.md`. Build only
  what the spec or the backlog entry says.

## Docs
- Docs may only claim what the code actually does. When behavior changes,
  check the docs that describe it. Exception: a document with the status
  `idea`, `draft`, `shaped`, `in progress`, `not built` or `not written`
  describes a plan, and says so in its header.
- Scope is `global`, a component (`api`, `web`) or `<component>/<module>`.
  See `docs/README.md`.

## Glossary
- job: a published position. employer: a company that posts jobs.
- candidate: a person who applies. application: one candidate's submission
  to one job.
- user: a person who can sign in. member: a user's link to one employer, with
  a role.

## Context
- Polish market. Candidate data (CVs) is personal data under GDPR.
- Pay-transparency rules apply to Polish employers. What they require of a
  job posting is unverified (backlog entry 21).
- B2B customers need VAT invoices.
