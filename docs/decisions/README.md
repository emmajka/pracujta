# Decision records

One file per decision. Short on purpose: a reader (human or AI) should get
the decision and its reason in seconds.

## When to write one
A decision that is hard to reverse, touches several parts of the system, or
that someone would later ask "why did we do it this way?" about. Skip small,
easily reversible choices.

## Format
- File name: `NNNN-short-imperative-title.md`. Four-digit sequential number,
  lowercase words separated by dashes.
- Copy `template.md`. Fields: Status, Date, Scope, Supersedes.
- Scope: `global`, `api`, or a module such as `api/jobs`. May list several.
- Sections: Decision (mandatory, written as "We will ..."), Context and
  Consequences (optional). Sections may differ in length; only the total
  counts.
- Wrap lines at 80 characters. The body (all sections together) is at most
  8 wrapped lines, about 640 characters. Headings and the Status, Date,
  Scope and Supersedes fields do not count. The title is at most 80
  characters. URLs, code spans and the index table may exceed the line limit.
- If the body does not fit, move the detail into a document in `docs/design/`
  or in a component's `docs/` folder, and link it from the decision. The
  decision must still stand on its own: state the decision and its main
  reason in the body.
- Related decisions are referenced as "per NNNN".

## Statuses
`accepted`, or `superseded by NNNN`.

## Rules
- Follow only `accepted` decisions. Never follow a superseded one.
- A decision is added only after the owner approves it. Proposals live in
  chat, not in a file. AI never adds one on its own.
- Never edit, renumber or delete an existing decision. The only allowed
  change is its Status, when it is superseded. Typo fixes need the owner's
  approval.
- To change a decision, write a new one that names the old one under
  `Supersedes`. When the owner approves it, set the old one's Status to
  `superseded by NNNN`.
- If a decision looks wrong, incomplete, or in conflict with the code or
  another decision, stop and tell the owner. Propose a new or superseding
  decision and wait for approval.
- When a decision is added or changed, check the `CLAUDE.md` files and the
  docs it affects. Report any mismatch and propose a fix.

## Index
| No. | Title | Status | Scope |
|-----|-------|--------|-------|
| [0001](0001-build-backend-as-go-modular-monolith.md) | Build the backend as a Go modular monolith | accepted | api |
| [0002](0002-serve-product-in-several-languages.md) | Serve the product in several languages | accepted | global |
| [0003](0003-organize-modules-first-with-hexagonal-layers.md) | Organize modules first, with hexagonal layers inside | superseded by 0012 | api |
| [0004](0004-use-chi-for-http-routing.md) | Use chi for HTTP routing | accepted | api |
| [0005](0005-give-each-resource-a-public-id-next-to-its-internal-uuid.md) | Give each resource a public ID next to its internal UUID | accepted | api |
| [0006](0006-run-transactions-through-the-context.md) | Run transactions through the context | superseded by 0008 | api |
| [0007](0007-unit-test-with-generated-mocks.md) | Unit test with generated mocks | accepted | api |
| [0008](0008-defer-database-transactions.md) | Defer database transactions | superseded by 0010 | api |
| [0009](0009-test-database-adapters-against-a-real-postgresql.md) | Test database adapters against a real PostgreSQL | accepted | api |
| [0010](0010-run-transactions-through-the-context-again.md) | Run transactions through the context again | accepted | api |
| [0011](0011-model-places-as-one-locations-table.md) | Model places as one locations table | accepted | api/jobs |
| [0012](0012-give-ports-their-own-layer-next-to-domain-app-and-adapter.md) | Give ports their own layer next to domain, app and adapter | superseded by 0019 | api |
| [0013](0013-write-forward-only-migrations.md) | Write forward-only migrations | superseded by 0015 | api |
| [0014](0014-hand-each-build-task-over-as-a-short-test-first-spec.md) | Hand each build task over as a short, test-first spec | accepted | global |
| [0015](0015-edit-migrations-in-place-until-the-first-deploy.md) | Edit migrations in place until the first deploy | accepted | api |
| [0016](0016-model-fields-of-work-and-categories-as-one-tree.md) | Model fields of work and categories as one tree | accepted | api/jobs |
| [0017](0017-refer-to-another-modules-rows-by-internal-id-through-a-port.md) | Refer to another module's rows by internal ID, through a port | accepted | api |
| [0018](0018-answer-every-error-with-a-json-list-of-codes.md) | Answer every error with a JSON list of codes | accepted | api |
| [0019](0019-add-a-service-layer-to-app-for-work-that-use-cases-share.md) | Add a service layer to app for work that use cases share | accepted | api |
