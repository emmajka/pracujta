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
- Do not create, edit or delete files without presenting a plan first and
  waiting for confirmation. Approval covers that plan only; ask again for
  later changes.
- Allowed without asking: reading files; read-only git (`status`, `diff`,
  `log`); read-only web research; temporary files in the session scratchpad
  outside the repo; running builds, vet and lint once they exist. Still ask
  before installing dependencies or touching Docker or databases.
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
- Verify before saying work is done: run the checks that exist and show the
  output.
- Research: facts with sources, not rumors or guesses. Say what you could
  not verify.
- No AI features (chatbots etc.) for now.
- Deferred work, ideas and open questions go to `docs/backlog.md`. Propose
  an entry when we defer something. A new entry goes at the end of Later
  with the next number. Numbers are positions, so renumber from 1 when
  entries are removed or moved, and tell the owner the new numbers.

## Repo map
- `api/`: Go backend, a modular monolith. See `api/CLAUDE.md`.
- `docs/`: research and decisions. Index: `docs/README.md`. Read only the
  file relevant to the task.
  - `docs/decisions/`: accepted decisions. Read its `README.md` before
    design work, and before creating, changing or relying on a decision.
  - Planned: `market.md`, `features.md`, `supply.md`, `seo.md`,
    `workflow.md`.
- Only `api/` and `docs/` are in scope for now.

## Workflow
- Features will follow `docs/workflow.md` (planned, not written yet): spec,
  plan, owner approval, implementation, review against the spec.

## Docs
- Docs may only claim what the code actually does. When behavior changes,
  check the docs that describe it.

## Glossary
- job: a published position. employer: a company that posts jobs.
- candidate: a person who applies. application: one candidate's submission
  to one job.

## Context
- Polish market. Candidate data (CVs) is personal data under GDPR.
- Employers must show pay information under Polish pay-transparency rules.
- B2B customers need VAT invoices.
