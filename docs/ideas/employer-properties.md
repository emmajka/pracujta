# Employer properties

- Status: idea
- Date: 2026-12-20
- Scope: api/employers

Per-employer values that override a default: the trust level, caps on drafts
and published postings (`job-posting-storage.md` calls them "per-employer
settings with defaults"), a limit on a first purchase, auto-approval, bulk
posting, postpaid billing. Which store to use is not decided. What other
boards keep, and how a key-value store goes wrong: `research/verification.md`.

## What belongs, and what does not
- Overrides and switches that are mostly default, and the trust level
  (`new`, `verified`, `trusted`; no value means `new`).
- Not identity and legal facts such as name, NIP and invoice address. They
  need constraints and invoices read them: typed columns.
- Not a plan or subscription id, which a text value cannot reference. Plan
  entitlements such as a discount come from the subscription.
- Only operators and the system write these values. An employer's members
  never do, or they could trust themselves.
- Other modules read them through the employers module's port (0017).

## Options (owner and proposed, 2026-12-20)
- A. Typed columns on `employers`, added when needed. Types, `CHECK`s and
  plain queries. A migration per property, and operator-written values sit
  with employer-editable ones. This is the plan in `design/employers.md`.
- B. A typed one-to-one table, such as `employer_policy`: the trust level
  and nullable caps, where null means the default. Same strengths as A, and
  only the admin use case writes it.
- C. Key-value rows `(employer_id, code, value, note)`, primary key on the
  first two and an index on `(code, value)`. A registry in Go holds each
  code's type, allowed values, default and meaning, one use case validates
  writes, and a test fails on a stored code the registry lacks. `note` says
  why a value was set. One change log and admin screen fit all properties.
  Weaknesses: no database types, `CHECK`s or foreign keys, the registry to
  build, and stale rows over time.
- D. A tier table: the employer has a trust level, and a policy table maps
  each level to caps and auto-approval. Fits if most properties follow from
  the level. It cannot hold a one-off exception.
- JSON in a column was ruled out by the owner.

## Recommendation (proposed)
- The saving of C is small: "no migration" still leaves the registry entry
  and the code that reads the value, and migrations are cheap (0013, 0015).
  Its gain is the generic audit log and admin screen.
- Now: nothing generic. Add the trust level as a typed column with a `CHECK`
  when backlog entry 82 needs it, and the caps as nullable columns when they
  are built (A, or B to group them).
- Move to C when about five override properties exist, or a generic admin and
  audit screen is wanted. A property moves between columns and rows with one
  `INSERT ... SELECT`, so waiting costs little.
- Owner's vote (2026-12-20): evolvability, if simple. B keeps types and the
  write boundary, and C can follow.

## Open questions
- Which property comes first, the trust level or the draft cap?
- Is a written trust level a property, or part of verification's own state
  (who checked, when, on what evidence)?
- Is a change log needed from the start, before sign-in gives an actor?
