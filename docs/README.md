# Docs

Cross-cutting project documents. A document that only one component needs
lives in that component's own `docs/` folder, such as `api/docs/`. When you
add a document, add one line to the index below.

## Where does it go
A document lives at the narrowest scope that contains its subject. If one
component is its only audience, it goes inside that component. Otherwise it
goes here.

| It is | It goes to |
|-------|------------|
| A short, checkable rule that must hold every time: what never to do, what to ask first, what to run before done | `CLAUDE.md`: the root one for global rules, `<component>/CLAUDE.md` for one component |
| Why we chose something, hard to reverse | `decisions/` |
| A vague thought, a maybe | `ideas/` |
| A major capability: scope, flows, open questions | `epics/` |
| How to build one tricky thing | `design/` if it spans components, else `<component>/docs/` |
| How to write code or tests in a component: structure, names, examples, reasons | `<component>/docs/` |
| A concrete task, or a question to settle | `backlog.md` |
| Exactly what one change does and its tests, while it is built | `specs/` |
| A step-by-step procedure the agent repeats | `.claude/skills/<name>/SKILL.md`. It lists steps and points to the rules; it never restates them |
| Why we build this, for whom, what we bet on | `vision.md` |
| The order of work, as milestones and epics | `roadmap.md` |
| Sourced research: market, supply, SEO, search, verification, marketing, payments, revenue, candidate search, list and detail UX, localization, pay transparency, agent instructions | `research/` |

A `CLAUDE.md` is loaded in every session, so it holds only the first kind of
rule. It names a guide in one line ("before X, read Y") and never repeats it.
A fact lives in one place. Keep each `CLAUDE.md` under 200 lines
(`research/agent-instructions.md`).

## Scope
`global`, a component (`api`, `web`), or `<component>/<module>`, such as
`api/jobs`. A component is a top-level folder. A module is a unit inside one.
Decision records, designs, ideas and epics carry a `Scope:` line, because
their folder does not say it.

## Index
- `workflow.md`: how work moves from an idea to done, with an exit check per
  stage.
- `vision.md`: why we build this, for whom, the hypotheses we bet on, what we
  will not do and the risks. Draft.
- `roadmap.md`: the order of work as milestones with exit checks. Draft.
- `backlog.md`: deferred work and open questions.
- `ideas/`: ideas that are not decided. Read `ideas/README.md` first.
- `research/`: sourced research. Read `research/README.md` first.
  - `market.md`: competitors, owners, prices and what their sites do.
  - `supply.md`: where the first job postings can come from, and the legal
    limits.
  - `seo.md`: Google for Jobs requirements, where Google shows jobs, what
    competitors publish, and how competitors build search and landing page
    URLs.
  - `search.md`: how competitors search and filter, interface standards and
    features from other sites, which engines could power search, and what
    speed and caching rules apply.
  - `job-taxonomy.md`: how official classifications and non-IT boards group
    jobs, which filters non-IT jobs need, and what that means for fields,
    categories and skills.
  - `verification.md`: how to check that an employer is real, and which
    Polish registers can help.
  - `marketing.md`: legal limits of outreach, SEO pages, salary reports.
  - `payments.md`: how competitors take payment, which methods the payer can
    reverse, and what that means for checkout.
  - `revenue.md`: how job boards earn, what limits each option in Poland and
    the EU, and what it means for the catalog.
  - `candidate-search.md`: whether competitors let employers search a
    candidate pool, the legal points, and proposed requirements.
  - `list-detail-ux.md`: how competitors open a posting from the list, UX
    and accessibility evidence, scroll and prefetch facts, and measurements.
  - `agent-instructions.md`: how an AI assistant loads its instruction files,
    how long they should be and what belongs in them.
  - `agent-task-handoff.md`: how to write a build task for an AI agent, how
    much spec pays off, and how the result is checked.
  - `search-request-method.md`: GET, POST or QUERY for a search endpoint:
    what the standards and search products say.
  - `rust-http-stack.md`: the crates for the search spike's HTTP and JSON,
    and our measurements of parsing and of the tokio schedulers.
  - `localization.md`: how labels of coded values reach users in several
    languages, plural forms, language in URLs, and what the database guards.
  - `pay-transparency.md`: what Polish law and the EU directive require an
    employer to tell an applicant about pay, and what Google reads from pay.
- `epics/`: one file per major capability, with its flows, requirements and
  open questions.
  - `job-posting-lifecycle.md`: the journey of a posting from draft to its
    end, including review and checkout. Draft.
- `design/job-posting-storage.md`: how a posting is stored, versioned and
  edited, with the edit rules. Not built, proposals only.
- `design/job-posting-fields.md`: the fields of a posting, the rules for
  locations, pay, work model and skills, which option lists are code or
  data, and how it all maps to Google's markup. In progress.
- `design/locations.md`: how places are stored (cities, regions, countries
  and groups), the codes, where the data comes from, and what the database
  and the domain each check. In progress.
- `design/categories.md`: fields of work and categories as one tree, a
  posting's category, how skills link to fields, and the curation. Not built.
- `design/job-posting-api.md`: the endpoints of a posting from create to
  submit, why submit is a POST, and where validation and atomicity apply. In
  progress, only create is built.
- `design/idempotency.md`: tested design for idempotent job creation. Not
  built yet.
- `design/transactions.md`: database transactions. Built.
- `design/accounts-and-roles.md`: users, employers and roles. Not built,
  proposals only.
- `design/employers.md`: the `employers` module: registering a company, and
  how a posting refers to it. Registering and the public face are built, the
  posting side is not.
- `design/search-service-contract.md`: the proposed API between `api/` and the
  search service. Draft, not built.
- `design/search-query-syntax.md`: what the search box text means: the text
  grammar (built in `search/`), and proposals for the engine mapping and for
  chips as typed terms. In progress.
- `decisions/`: decision records (ADRs). Read `decisions/README.md` first.
  Template: `decisions/template.md`.
- `specs/`: the spec of a task bigger than one commit, while it is built.
  Read `specs/README.md` first. Template: `specs/template.md`.
- `../api/docs/testing.md`: how to write tests in `api/`, unit and database
  adapter: what to test, structure, names, tables, errors, mocks and
  integration tests.
- `../api/docs/http.md`: how to write handlers, routes and middleware in
  `api/`, and which status code each error returns.
- `../api/docs/errors.md`: where errors live in `api/`, how they cross
  layers, and when to return `errs.Unavailable`.
- `../api/docs/comments.md`: the two exceptions to the comment rules in
  `api/`: decision-critical code and test markers.
