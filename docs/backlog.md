# Backlog

Work that is deferred or undecided. Rules live in `CLAUDE.md` files,
decisions in `decisions/`, ideas in `ideas/`. This file holds what is still
to do.

How to use it:
- Add an entry when we defer something. The owner approves each change.
- Each entry has this format:
  ```
  ### N. Short title (`build`)
  Why it matters, in a few lines.
  Done when: `TestCreateJobPosting_SavesTitle` passes.
  Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
  Design: `design/job-posting-fields.md`
  Spec: `specs/store-the-scalar-fields.md`
  Source: code review 2026-12-08.
  ```
  The tag is `decide` (needs a discussion first) or `build` (clear enough
  to do), and may carry a short note, such as `postponed`. `Done when:`
  says what shows it is done: a test, a check, or "the spec's list is
  ticked". A `build` entry gets it before it is built (per 0014), so older
  entries get it then. `Source:` says where the entry came from and when.
  `Epic:`, `Design:` and `Spec:` are optional: an entry that fits a single
  commit needs no epic, and `Spec:` names a spec only while it exists.
- A number is an ID. Never reuse it, renumber it or delete the entry, so
  other files can refer to it. Write "entry 17" in prose, never a bare
  number. The position in the file is the priority.
- A new entry takes the highest number in the file plus one, and goes at
  the end of Later. Find the number with
  `grep -o '^### [0-9]*' docs/backlog.md | cut -d' ' -f2 | sort -n | tail -1`.
- Move an entry to Done with the commit or PR when it is finished. Move a
  dropped one to Dropped with a one-line reason. Both keep their number. A
  decision that comes out of an entry becomes a record in `decisions/`.
- When the first entry that is not about `api` is added, add `Scope: api` to
  every existing entry in the same change. Until then there is no scope line.
- Keep the text short. Move an entry to GitHub Issues if this file gets
  unwieldy.

## Now

Nothing yet.

## Next

Nothing yet.

## Later

### 2. Retried POST creates a duplicate (`build`, postponed)
Every request generates a new ID, so a client retry after a timeout or a
504 creates a second posting. The fix is an `Idempotency-Key` header. It was
designed and tested, then postponed for the development phase. The design
is in `design/idempotency.md`. Build it before production. Registering an
employer (entry 76) has the same problem.
Source: code review 2026-12-08.

### 5. The database enforces only the status rule (`build`)
`jobs.job_postings` has a `CHECK` on `status` only. Title length and
non-empty are checked in code but not in the database.
Source: code review 2026-12-08.

### 6. Migration 00001 was edited in place (`decide`)
The ID default was removed and the `public_id` column was added in
`00001_create_job_postings.sql` while the branch was in progress. Local
databases need `docker compose down -v && docker compose up -d`. Decide
whether to say so in the commit message. Also, compose runs `postgres:19`,
and the production version is not chosen. Cloud SQL may offer only 18 (not
verified), so versions could differ. The adapter tests pass on both 18.0 and
19.0 (2026-12-10).
Source: code review 2026-12-08.

### 7. The module's public face leaks infrastructure types (`decide`)
`jobs.NewHandlers` takes `*pgxpool.Pool`, `*uuid.Generator` and
`*publicid.Generator`. They are concrete types, so `cmd/server` and the
module are tied to them, pgx included. Accepted on 2026-12-09: `cmd/server`
builds the pool and passes it in, and the opaque `pg.Pool` wrapper was
dropped. Open question: when the argument list grows (about 4-5, or a second
module), pass a `Deps` struct. Module-owned wiring stays, because a central
root would need the module's layers public (see ADRs 0001 and 0003).
Source: code review 2026-12-08.

### 8. Timeout rules are only comments (`build`)
`statementTimeout` must stay above the request deadline, and `writeTimeout`
above `readTimeout` plus the request deadline. The constants live in
different packages, and nothing checks the rules.
Source: code review 2026-12-08.

### 9. Small items (`build`)
- `Run` logs "server starting" before the listener is bound.
- `HTTP_HOST` defaults to `127.0.0.1`. A container needs `0.0.0.0`, and
  `.env.example` does not say so.
- `domain.JobPostingID(id)` is an unchecked conversion in the use case.
- The use case generates the UUID and the public ID before it validates the
  title.
- `gosec` rule G115 is excluded for the whole repo.
- The reason text of an unavailable error can hold several lines when several
  dial attempts fail. Not reproduced here, where there is one address, so
  `pg.WrapError` does not flatten it. slog escapes newlines.
- `PanicRecovery` does not track `Flush`. A handler that flushes through
  `http.NewResponseController` before its first write and then panics gets
  status 200 with the body `internal error`, not an aborted connection. A
  flush after a write is fine. Found 2026-12-09 in a scratch copy. The fix
  starts with a failing test.

Source: code review 2026-12-08.

### 10. HTTP layer additions (`decide`)
- `Content-Type` check with 415.
- Request ID and access log.
- `/livez` and `/readyz`.
- A limit on concurrent requests.
- `application/problem+json` error bodies.
- A rule that code never panics with user data (a possible line in
  `api/CLAUDE.md`).

### 11. Platform and operations (`decide`)
- Database roles: a migrator role and an app role with limited privileges.
- `Dockerfile` and CI. CI runs `make test-integration` with
  `TEST_DATABASE_URL` set to a service container, so the target does not start
  Docker.
- `govulncheck`.
- Rate limiting and DDoS protection (for example Cloud Armor) in front of
  the API.

### 12. Authentication (`decide`)
Approach not chosen. The principle is in `api/CLAUDE.md`: authentication runs
before the handler, and the use case decides whether the caller may act.
The model is in `design/accounts-and-roles.md`. This entry stays about the
sign-in method: build, managed provider or self-hosted provider, and sessions
or tokens.
Before any deploy that opens `HTTP_HOST`, it must also guard create, read,
submit, approve, publish and the registration of an employer (which then
creates the owner membership, entry 77), and give the use case the actor so it
checks the role. Until then these are open on localhost (owner, 2026-12-18, see
`design/job-posting-api.md`, "First visible slice"). Then the read, which
returns a whole draft, also sets `Cache-Control: no-store` or `private`.
The log of a posting's moves (`jobs.job_posting_log`) gets its `actor_id`
column here (nullable, no foreign key per 0017), written by submit and later
moves.

### 13. Duplicate requests can exhaust the pool (`build`, high impact)
Once idempotency exists (entry 2), a request whose key is being created by
another transaction waits for that transaction. While it waits it holds a
pool connection, up to the 10s request deadline. `platform/pg` sets no pool
size, so pgx uses the larger of 4 and the number of CPUs (pgx source,
`pgxpool/pool.go`). A burst of same-key duplicates, such as a retry storm
from one client, could take every connection and block all other requests.
Before production:
- Set an explicit maximum pool size, and check Cloud SQL's connection limit.
- Bound the wait on a key, shorter than the request deadline. Both
  `lock_timeout` and `statement_timeout` cancelled the wait in a scratch test
  on PostgreSQL 19 (not tried on 18).
- Load-test parallel same-key requests against a real PostgreSQL.
- Consider a limit on concurrent requests per client.
Source: idempotency design discussion 2026-12-08.

### 14. Idempotency keys are never deleted (`decide`)
Once idempotency exists (entry 2), the plan is to keep keys for the life of
the posting, so that no old retry can create a duplicate. A key row is about
200 bytes with its index, so storage is not a concern for years. When it is,
add a scheduled cleanup (for example Cloud Scheduler or `pg_cron`, neither
verified for this setup). It deletes keys in batches, only those older than a
retention far above the retry window, 30 days or more. The key table should
have a `created_at` column so this stays possible. Deleting a key reopens the
duplicate window for retries older than the retention.
Source: idempotency design discussion 2026-12-08.

### 15. Frontend rules for create requests and keys (`decide`)
An idempotency key only protects a retry of the same request. These rules
belong in the idempotency decision record, for whoever builds the frontend:
- A key belongs to one attempt with one payload. The same payload keeps its
  key.
- An unknown outcome (network error, timeout, 500, 504) is resolved first:
  retry the original payload with the same key until the answer is definitive
  (201, a 4xx, or 503).
- Edits made meanwhile are applied as an update to the created posting, not
  as a new create. Fixed content after a definitive failure gets a new key.
- A new key while the first outcome is unknown can create a second posting,
  and the server cannot detect it. A tab closed mid-attempt can leave an
  orphan draft.
- With a "save and submit" button, submit needs the ID from the create
  response. A lost response leaves no ID, and a retry makes a second draft
  (entry 2). See `design/job-posting-api.md`.
An alternative is to create the draft when the form opens and save every
edit as an update.
Source: idempotency design discussion 2026-12-08.

### 16. Edit and list drafts (`decide`)
There is no way to edit a posting after it is created, or to list drafts.
Entry 15 needs both. Edits made while a create is unresolved are applied as
updates, and an orphan draft from an abandoned attempt must be visible, so it
can be fixed or removed. Both need authentication (entry 12), to know whose
drafts they are. A "save draft" button needs the edit endpoint too. Its shape
is open, see `design/job-posting-api.md`. The read of a saved posting is
entry 72. The first writer that rewrites child rows needs that read to run in
one `REPEATABLE READ` transaction, or one read can mix two revisions (entry
75). A screen that opens a saved draft may also want `submitIssues` on the
read, from the domain method that submit uses (entry 71, owner 2026-12-20).
An edit locks the posting row first, as submit does
(`design/job-posting-storage.md`), so a check and a move never see different
content (entry 71).
Source: idempotency design discussion 2026-12-08.

### 17. Test types beyond unit tests (`decide`)
0007 covers unit tests and 0009 covers database adapter tests, which are
built: the cases of `job_posting_repo.go` and `pg.NewPool`, on PostgreSQL 18.0
and 19.0. For a row that breaks both the `id` and the `public_id` constraint,
both versions reported `job_postings_pkey` in a scratch test. The docs do not
say which comes first, so no permanent test pins that case. The jobs module's
handlers are also tested through `jobs.NewHandlers` against a real database
(`internal/jobs/jobs_integration_test.go`), which includes the check that the
request context reaches the repo. Still open, each needing its own decision:
- Migration upgrade-path tests, once a second migration exists. The
  transaction cases are listed in `design/transactions.md`.
- Wiring tests of `routes()` with the real stack, including the idempotency
  cases from entries 2 and 13. `routes()` is in `package main`, so no external
  test package can import it. Move the route registration into an importable
  package, or accept an in-package test, when they are built.
- Contract tests once an OpenAPI spec exists (Huma is planned, per 0004).
- Frontend component tests and end-to-end tests, once a frontend exists.
Source: testing discussion 2026-12-08.

### 19. Automate the test conventions (`build`)
Three checks are manual today: every `_test.go` file matches a source file,
tests can fail, and the committed mocks are current. Options: a small script
for the first, mutation testing (gremlins) for the second, and a CI step that
runs `make mocks` and fails on a diff for the third (needs entry 11).
Two more checks are manual since 0009. Every `_integration_test.go` file must
start with `//go:build integration`, or plain `go test` runs it without a
database (the `filebuildtag` linter is one option, not evaluated). No
migration may contain `-- +goose Down`, because the test database runs the
whole SQL file, so a Down block would undo the Up block in the template.
Source: testing discussion 2026-12-08.

### 21. Verify the Polish legal obligations (`decide`)
Unverified: what Polish law requires of a job board today. Research on
2026-12-09 found conflicting sources:
- Pay transparency: the Labour Code duty to give an applicant the pay, an
  amount or a range, is in the act published on 2025-06-23 and in force
  after 6 months. It rests on the employer, and the ad is only the first of
  three stages, so pay in the ad is a product choice (2026-12-17,
  `research/pay-transparency.md`). Unverified: penalties, whether B2B and
  civil-law contracts are covered, and the status of the larger bill that
  implements Directive 2023/970, whose deadline of 7 June 2026 has passed.
- KSeF e-invoicing: reported mandatory for domestic B2B since 1 February 2026
  (large taxpayers) and 1 April 2026 (others). Penalty dates conflict.
- Retention of candidate data under UODO guidance: not found.
- Payments (added 2026-12-10, all unverified, see `research/payments.md`):
  VAT treatment of prepaid credits (possibly vouchers), invoices for advance
  payments, KSeF corrections, and whether business payers have chargeback or
  refund rights under the payment services law.
- Retention of posting history snapshots and the contact data in them (see
  `design/job-posting-storage.md`).
- Employment agency rules (added 2026-12-10): whether a board that only
  publishes ads is an agency under the 2025 labour market act, and whether
  fees from candidates are barred. It matters for any candidate-paid or
  recruiting service.
- EU platform rules: the DSA Article 19 exemption and the hosting duties
  that stay, cookie rules for ads, and consent for CV search products.
Get each from the official source or a lawyer before the first epic that
depends on it (job posting lifecycle, payments, applications).
Source: docs audit 2026-12-09, payments and storage discussions 2026-12-10.

### 23. Legal advice before scaled outreach (`decide`)
Polish rules for cold email to businesses are unclear: sources conflict on
whether consent is needed even for B2B, and named work addresses are personal
data. See `docs/research/marketing.md`. Get a lawyer's opinion before any
outreach beyond people the owner already knows. Phone, LinkedIn and contact
forms are not researched.
Source: marketing research 2026-12-09.

### 24. Invoice per posting for agencies (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Recruitment agencies or outsourcing firms may post for clients and need a
separate invoice per posting. A pack gets one invoice. Whether a spent credit
can carry its own invoice is unverified (tax and KSeF). Decide before packs
are built.
Source: payments discussion 2026-12-10.

### 25. A body over the limit can answer 400 (`decide`)
A valid JSON object followed by more than 1 MiB of extra bytes returns 400,
not 413. The size limit trips on the handler's second `Decode`, which treats
every error except EOF as a bad body. `api/CLAUDE.md` says a body over the
limit returns 413. Options: answer 413 when that second error is a
`*http.MaxBytesError` (with a test), or document the edge. Confirmed in a
scratch program outside the repo.
Source: docs audit 2026-12-10.

### 26. Posting field list and description format (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Mostly decided on 2026-12-11, with the location rules changed on 2026-12-14,
see `design/job-posting-fields.md`: the fields follow the search result card,
pay is mandatory per contract type with a mandatory minimum, a posting has up
to 10 locations and counts once, office and hybrid are chosen per city with
hybrid attendance, remote has its own areas, and the description is required
plain text for now. Per-skill levels are deferred.
Still to decide: the description format and editor, and the open questions
listed in that file (the pay sanity rule, label fallback, the skills list,
remote areas in the markup). The frozen fields, the snapshot schema and the
Google markup (`research/seo.md`) depend on it. Entry 1 (request fields
accepted but dropped) is part of this.
Source: storage discussion 2026-12-10, fields discussion 2026-12-11.

### 28. Payment provider and payment risk controls (`decide`)
Not researched: dispute, settlement and fee terms of Przelewy24, PayU and
Paynow. Open: limiting a new employer's first purchase to pay-by-link or bank
transfer (proposed), an exposure cap, and handling of dispute webhooks. See
`research/payments.md`. Decide before M3 in the roadmap.
Source: payments discussion 2026-12-10.

### 29. Decision records to write once the lifecycle epic is shaped (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Candidates, each needing the owner's approval: the state set and checkout
after approval; a separate money module (the recommended name is `billing`
over `payments`, a minor point); module communication (direct calls through
public interfaces, in-process events for side effects, no outbox until a
flow needs guaranteed delivery); an admin module that composes other
modules' public interfaces, with authorization checked in the use case by
actor and role; the login identity kept apart from employer, candidate and
staff capacities, with roles on memberships (`design/accounts-and-roles.md`).
Entry 18 covers the rules that are not enforced.
Source: lifecycle discussions 2026-12-09 and 2026-12-10.

### 30. Background jobs and employer emails (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
The journeys need work that no request starts: expiring postings, ending the
approval window, expiring credits, issuing monthly grants, renewal
reminders. They also need email to employers (approved, rejected, expiring,
payment confirmed). Neither mechanism is chosen. Entry 14 mentions Cloud
Scheduler and `pg_cron`, neither verified for this setup.
Source: lifecycle discussion 2026-12-10.

### 31. Notify Google in batches (`build`, later)
The Indexing API default quota is 200 publish and delete requests a day for
the whole project (`research/seo.md`). Edits, expiry and removals must be
batched, with sitemaps as the fallback. Whether the quota can be raised is
unverified. Belongs to the public job pages epic.
Source: storage discussion 2026-12-10.

### 32. Remaining unit test gaps (`build`)
Found in the unit test review of 2026-12-10. Each is small:
- `CreateJobPosting` does not check that its context reaches the repo: its
  unit test matches the context with `mock.Anything`. The wiring test in
  `internal/jobs/jobs_integration_test.go` catches it, but not at unit level.
- `loadConfig` has no test. It needs `t.Setenv`, so it cannot run in
  parallel. `routes()` waits for the wiring tests in entry 17.
- Handler body rows are missing: `null` (it decodes to an empty title, so 422,
  not 400), an array or a string (400), `{"title":null}` (422) and a leading
  BOM (400). The case and duplicate key rows wait for entry 33.
- `httpserver.Run`: the shutdown error and the `http.ErrServerClosed` branch
  are untested, because the listener cannot be replaced. It needs a seam.
Source: unit test review 2026-12-10.

### 33. JSON keys are case-insensitive and duplicates are accepted (`decide`)
`encoding/json` matches keys without regard to case, so `{"TITLE":"a"}` fills
`title`. With a duplicate key the last one wins, also across cases:
`{"title":"a","TITLE":"b"}` gives `b`. The strict decoder rejects unknown
fields but not these. Low impact today with one field. A client can send a
body that another parser reads differently. Options: accept and document it,
reject it with a check of the key tokens (extra code), or leave it to the
decoder that comes with an OpenAPI tool (0004). Confirmed in a scratch
program on 2026-12-10.
Source: unit test review 2026-12-10.

### 34. Bulk posting: create, submit and publish (`decide`)
Epic: job-posting-lifecycle
A trusted employer may want to add or publish many postings at once. Three
approaches are written in `ideas/bulk-posting.md`. None is chosen. Come back
to this while the lifecycle API is designed, before idempotency (entry 2),
the transaction boundaries, the caps and checkout are fixed, because each of
them shapes what bulk can be. Decide it together with open question 2 of the
epic (all or nothing) and entry 31 (Google quota).
Source: bulk posting discussion 2026-12-10.

### 35. May a new employer draft before the manual review? (`decide`)
`vision.md` says only verified employers post, and the owner reviews each
employer by hand. `research/verification.md` says a new employer's postings
wait in review. Decide whether a `new` employer may create drafts and submit
before the owner's review, or must wait. It shapes the registration flow and
the lifecycle epic.
Source: accounts discussion 2026-12-10.

### 36. Add-ons and tiers in the price catalog (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
The catalog is duration times quantity. Competitors also sell tiers with
extra locations and boosts (`research/market.md`). Adding them later changes
the catalog and the meaning of a credit. Proposed: a credit stays one
posting, and add-ons are separate catalog items with a `kind`, spent on a
posting. Decide before the catalog is built.
Source: revenue discussion 2026-12-10.

### 37. Revenue beyond postings: when to pick it up (`decide`)
Analysis is in `research/revenue.md`. Nothing is planned. Revisit after the
first paying employers: add-ons and a subscription
(`ideas/subscriptions-and-postpaid-billing.md`). When posting data exists: a
sponsored pay report. When traffic exists: click billing and ads. Parked: an
ATS and a CV database (GDPR, size). Proposed to reject: fees from candidates
and recruiting services, unless the legal questions in entry 21 say it is
safe.
Source: revenue discussion 2026-12-10.

### 38. Choose the search engine, after a benchmark (`decide`)
Nothing is built. The owner expects to use a search engine such as
OpenSearch, not PostgreSQL's own search. The analysis in
`research/search.md` suggests starting on PostgreSQL 19 behind an outbound
port, because our volume is small (about 20,000 live IT offers at
justjoin.it, 48,000 to 73,000 at the broad boards) and PostgreSQL adds no
second system to run. Neither side is measured. Needed: a benchmark on
seeded postings (filtered and faceted queries, typo and prefix match, Polish
word forms), a check that `polish` exists on the `postgres:19` image, and a
rule for when to move. The benchmark touches Docker and a database, so it
needs the owner's approval. The result becomes a decision record.
Source: search discussion 2026-12-10.

### 39. Search semantics, URLs and landing pages (`decide`)
Proposed, not decided. Several values in one filter combine with OR, and
different filters with AND. The text box takes words, quoted phrases and
`-term`, with `or` only if the engine supports it. Landing pages are paths
for place and category (or skill) combinations we choose, each with its own
title, heading, self-canonical and sitemap entry, and a 404 for unknown or
empty ones. Keyword, sort and multi-value filters stay in the query string,
with a canonical to the nearest landing page. Open: category or skill as the
second segment, the minimum postings for a page, the URL language per
decision 0002, and parsing words such as "java wroclaw" into filters
(`ideas/search-box-query-parsing.md`). See `research/search.md` and
`research/seo.md`.
Source: search discussion 2026-12-10.

### 40. Search freshness, caching and paging (`decide`)
Proposed, not decided. A search read model owned by the search module and
fed from `jobs` through an interface (decision 0001). Short-lived cached
lists that are served stale while refreshed, or a version stamp in the cache
key (the `rev` of `design/job-posting-storage.md` is a candidate), instead
of invalidating per query. The detail page and apply read live data. Keyset
paging with a cursor on an unchanging unique key. No database transaction
covers the index update, so a failed one leaves search stale, and a periodic
reconciliation is needed. Needs the real latency numbers from entry 38.
Source: search discussion 2026-12-10.

### 41. Trim `api/CLAUDE.md` below 200 lines (`decide`)
`api/CLAUDE.md` had 277 lines on 2026-12-15, above the 200-line target in
`research/agent-instructions.md`. Longer files reduce how well the rules are
followed. The largest sections were Structure (63 lines) and HTTP (36).
Review it for three things:
- Sections that are guides, not rules. They would move to `api/docs/`, named
  in one line, per the placement rule in `docs/README.md`.
- Lines that restate what `.golangci.yml`, the Makefile or the code already
  show, such as the allowed log keys or the contents of `make check`. They can
  drift from the source.
- Duplicates with `api/README.md`, such as the migration rules.
Decide per section what moves, one concern per change. Rules that must never
break are advice in a `CLAUDE.md`. Entry 19 covers checks that enforce some of
them.
Progress on 2026-12-15: all three reviews are done, and the file has 209
lines. Guides moved to `api/docs/http.md`, `errors.md` and `comments.md`, and
procedures to "Add a module" and "Add a setting" in `api/README.md`. What is
left is mostly rules with no clear trigger. Next: check whether handler and
error work follows the new guides, and drop rules as checks from entry 19
replace them.
Source: documentation review 2026-12-11.

### 42. Visibility in Poland without Google's job panel (`decide`)
Poland is not on Google's list of regions for its job search experience, and
one search on google.pl showed no job panel (`research/seo.md`). The job
markup may have little visible effect here. Decide what the plan for being
found relies on instead (landing pages, sitemaps, page speed, what Search
Console shows), and whether to keep the markup and the Indexing API, which
works only for pages that carry it (quota in entry 31). Check again once a
public page exists (the open items in `research/seo.md`) and when the region
list changes. It belongs with entry 39.
Source: fields discussion 2026-12-11.

### 43. Employer search of the candidate pool: legal review first (`decide`)
Analysis is in `research/candidate-search.md`. Nothing is planned. It needs a
pool of candidates first, then a separate opt-in "visible to employers",
contact only through the platform, and an access log. Open: the legal basis
and controller roles, retention (entry 21), the AI Act status and employer
outreach rules (entry 23). Get a Polish data protection lawyer's review
before any build. Related: entry 37 and `ideas/candidate-profiles.md`.
Source: candidate search discussion 2026-12-11.

### 44. Decide the language and boundary of the search service (`decide`)
A Rust search service is being spiked in `search/` against the draft in
`design/search-service-contract.md`, while the Go side codes against an
outbound port. Neither a separate service nor Rust is decided. Decision 0001
says one Go service, so a separate service needs a new decision that names
0001. Judge the spike on the entry 38 benchmark (same data, same queries) and
on the open questions of `ideas/rust-search-service-with-colocated-engine.md`:
what the service computes that the engine does not, the latency target and
who measures it, and Rust for speed or as a language choice. Related: 38, 39
and 40.
Source: parallel sessions discussion 2026-12-11.

### 45. The search contract must carry the posting fields (`decide`)
`design/search-service-contract.md` has a document with a remote flag, one
employment and contract type and one salary range, and filters with one value
per field. The fields in `design/job-posting-fields.md` need more:
- Work model: remote, from the remote areas, and office and hybrid per city,
  several per posting. The index needs each city together with its work
  models, or a filter such as "office in Wroclaw" matches the wrong postings.
- Hybrid attendance per city: a number or a range and a period, filtered as a
  weekly equivalent.
- Remote areas: countries, with groups already expanded, and worldwide, so
  that "remote" can mean remote for the candidate's country.
- Pay: one range per contract option, each with its own period and currency.
  How to filter and sort when a posting has several ranges and periods.
- Seniority and contract type: coded values whose facet labels are translated
  (per 0002). Whether the query or the answer carries the language.
- Skills: normalized tags with aliases. The employer's order is for display
  and must not affect ranking.
- Posting language: dropped from the fields for now
  (`ideas/posting-language-and-translations.md`). How search learns the text
  language is open: entered by the employer, detected, or one configuration.
- Places: each place of a posting with its city point, region and country
  (`design/locations.md`). Names for typing are in the suggestions index
  (entry 58), not in the posting.
- Counts and facets count postings, never locations (a posting has up to 10).
The contract is the owner's file, so the sessions in `api/` and `search/`
propose changes and do not make them. Related: 26, 38, 39 and 44.
Source: fields discussion 2026-12-11.

### 46. Expandable job cards: decide the interaction and the detail fetch (`decide`)
The idea is in `ideas/expandable-job-cards.md` and the evidence in
`research/list-detail-ux.md`. Nothing is built. The owner wants it in 1.0, on
top of plain link cards. Decide: an in-list card or a side drawer (prototype
both and watch five job seekers first), what counts as an employer view, a
detail URL that carries the posting's `rev` (together with entry 40), whether
a stored summary is needed (`design/job-posting-fields.md` says not now), and
apply as data on the posting. Related: 26, 39 and 40.
Source: expand card discussion 2026-12-12.

### 50. Working hours on a posting (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Candidates often have to dig working hours out of the description. The owner
is not sure the field is worth building and wants to come back to it. The
idea, a possible shape and the open questions are in
`ideas/working-hours.md`.
Source: discussion 2026-12-14.

### 51. Seed the locations (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
The location tables (`design/locations.md`, per 0011) start empty, so the API
cannot take locations until they are loaded. Needed is a loader command, run
after the migrations. It is not a migration: Go migrations are not allowed,
and a plain SQL file with over 100,000 rows would be unwieldy. It must be
safe to run again, and it needs no new dependency, since Go's standard
library reads zip, CSV and JSON. To decide:
- Which GeoNames city file (over 500, 1,000, 5,000 or 15,000 people, plus
  administrative seats) and which countries to load first.
- What counts as a country. CLDR's world also holds `AQ`, `AC`, `CP`, `DG`
  and `TA` under `QO`, and Kosovo (`XK`) has no ISO assignment that we
  checked.
- Where the GeoNames credit (CC BY 4.0) and the CLDR notice (Unicode License
  v3) appear.
- How the downloaded files are pinned, so a load can be repeated.
- The member lists of our own groups: EMEA, APAC, the EEA and Schengen. The
  EEA and Schengen have official pages but no machine-readable list that we
  found.
The loader's tests must check that the world group holds every country, that
a city's country code matches its parents, that every place has a name in the
default language, that coordinates are on cities only, both or neither, that
no group holds a group, and that dissolved countries (`CS`, `AN`) are
skipped.
Source: locations discussion 2026-12-15.

### 52. Telling places apart and finding them by name (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Several places may share a name, though that is not counted in the data yet.
The city picker needs something to tell them apart, such as the region. To
decide:
- How the type-ahead matches names: every alternate name, with and without
  diacritics, and exonyms such as Warsaw and Warszawa.
- Whether districts become places. Boards show a city and its district, and
  TERYT and GeoNames both list them.
- Whether named areas such as the Tri-City (Trójmiasto) are seeded, and who
  curates them.
- The slug of a place for landing pages (entries 39 and 42).
Source: locations discussion 2026-12-15.

### 53. Retired places and changing groups (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
A place can be retired: GeoNames publishes deleted places every day, and
`CS` and `AN` no longer exist. A posting's foreign key blocks deleting a place
that is in use. To decide:
- The rule for a retired place: a successor, or a kept row marked as retired.
- Which live postings are reindexed when a group's members change, and
  whether membership needs dates.
Source: locations discussion 2026-12-15.

### 54. Chips as typed terms: syntax and kinds (`decide`)
Proposed in `ideas/search-chips-as-typed-terms.md` and
`design/search-query-syntax.md`. A chip is written `kind:value` inside the
text, so order and operators survive and a page URL restores the chips.
Today `skill:java` parses as one plain word. To decide:
- The kinds at launch and the index field of each. Proposed: `skill` only.
  Places are chosen in a separate location filter, and a place suggestion
  sets that filter instead of adding a chip (see the idea file and entry 58).
- Whether a typed value that no suggestion offered is accepted.
- How an id with spaces or quotes is written, and how a chip is excluded.
- Whether the parser knows the kinds, or the query builder does.
Related: 39, 55 and 58.
Source: search discussion 2026-12-15.

### 55. Apply the search session's contract proposals (`decide`)
`design/search-service-contract.md` still describes `PUT` and `DELETE`
indexing. The owner decided that the search service is read-only, queries the
engine and has two endpoints, `POST /v1/search` and `GET /v1/suggest`, and
that the API writes the index. The proposed edits are to be collected in
`search/docs/contract-proposals.md` (not written yet): the boundary, the query
and suggest shapes, the text grammar wording
(`design/search-query-syntax.md`), the error body and codes, and the document
fields. Proposed for the shapes: a `lang` parameter on suggest and on facet
labels (entry 58). The method is argued in
`research/search-request-method.md`. The contract is the owner's file, so the
sessions in `api/` and `search/` propose and do not edit. Related: 44, 45, 54
and 58.
Source: search discussion 2026-12-15.

### 56. Search service HTTP layer: next steps (`build`)
`search/` has `POST /v1/search`, which takes plain text, parses it, prints the
result and answers 200. It binds port 8080 in code, the same default as the
API. Next, in separate commits:
- A JSON request, `{ "text": ... }`, and a typed response.
- An error type that maps to the contract's machine-readable codes. axum's own
  rejections are plain text, so the JSON extractor needs wrapping.
- Settings from the environment, graceful shutdown, logging and a deadline per
  request.
A new crate such as `thiserror` or `tower-http` needs the owner's approval.
`serde` and axum's `json` feature are unused until the JSON step. Related: 44
and 55.
Source: search discussion 2026-12-15.

### 57. Search tooling left out for now (`decide`)
Not set up, so not forgotten: a dependency audit (`cargo deny` or
`cargo audit`, which needs an install), CI (entry 11), coverage, benchmarks
kept as code (the numbers in `research/rust-http-stack.md` came from throwaway
programs) and a clippy rule against `println!` once logging exists.
Source: search discussion 2026-12-15.

### 58. A shared suggestions index (`decide`)
Proposed, not decided. The owner wants PostgreSQL as the source of truth and
the search engine as the read model wherever possible. Next to the
`job_postings` index there would be one `suggestions` index for what a user
types: places, skills and companies. One document shape with a `kind` field
and a few optional fields per kind: a place's parent names and population, a
skill's aliases (`go` and `golang`), a company's name. The API writes it from
PostgreSQL (entry 55) and it can be rebuilt from there at any time. The
search service reads it for `GET /v1/suggest`. The posting form could use the
same endpoint with a kind and a type, such as `place` and `city`. Each skill
hit carries its code, its name in the viewer's language and the alias that
matched, so the form can mark chosen skills "Already added"
(`design/job-posting-fields.md`).
Where each kind comes from today:
- Places: the planned `locations` and `location_names` tables
  (`design/locations.md`), with a proposed `population` column. Nothing is
  built.
- Skills: no table. Who curates the list and how aliases are stored are open
  (question 9 in `design/job-posting-fields.md`). Entry 64 holds them.
- Companies: the `employers` table of the `employers` module
  (`design/employers.md`). A posting refers to it by UUID (entry 49).
- Positions: the contract lists them. There is no source, so they are left out
  of the first version.
Languages (decision 0002), proposed:
- A place, skill or company is one document with a name per language, not a
  document per language. A user may type "Munich" on the Polish page, so a
  query searches the names in all product languages.
- The request carries `lang`. The answer shows the name in that language, or
  in the default language when it is missing (question 6 in
  `design/job-posting-fields.md`).
- A place's suggestion label, such as "Wroclaw, Lower Silesia, Poland", is
  stored per language, since it needs the parent names. Renaming a region then
  reindexes its cities, as with a changing group (entry 53).
- A `language` field on a document fits only language-specific kinds, such as
  positions (job titles).
- Posting text (title, description) belongs to the `job_postings` index, and
  its language is deferred (`ideas/posting-language-and-translations.md`).
  As far as we know, the engine sets text analysis per field, so a language
  would choose a field such as `title.pl`, and a plain `language` value alone
  would not change the analysis. Not checked in the docs.
To decide:
- Whether suggest returns counts. Live counts change with every publish, so
  they would come from the `job_postings` index, not from this one.
- When each kind is pushed: places and skills change rarely, companies change
  with employers.
- How names are matched: accent folding, including the Polish l with a
  stroke, alternate names and exonyms (entry 52), and prefix match. To be
  measured in the entry 38 benchmark.
- Whether the form and the candidate box share one endpoint.
- Which kinds exist at launch (entry 54).
- Whether a skill suggestion takes the selected field and filters or ranks
  by it, so "jav" in medicine does not offer `java`. Proposed: a skill
  document carries the fields it links to, a skill with none is universal,
  the list widens when nothing matches, and the link is never a validation
  rule. The links and their source are in entry 63
  (`ideas/skills-categories-and-domains.md`).
Posting validation should not read this index: the use case checks in
PostgreSQL that a place code exists. Related: 38, 40, 45, 51, 52, 54, 55 and
64.
Source: search and locations discussion 2026-12-15.

### 59. A read-only reviewer subagent (`decide`)
A subagent in `.claude/agents/reviewer.md` with only Read, Grep and Glob
would review a change in its own context, against our checklist: errors,
duplicates, docs that claim more than the code does, one concern per
change, and the layer and `CLAUDE.md` rules. Without Bash it cannot change
files, so the session passes it the diff. It runs only when the owner asks,
and counts toward the same usage limits. First try the built-in
`/code-review` on the next real change. Build the reviewer only if that
misses the project-specific problems.
Source: AI setup discussion 2026-12-16.

### 60. Idempotency fingerprint covers only the title (`decide`)
`design/idempotency.md` fingerprints the trimmed title only, because only
the title was stored. Since 2026-12-16 create also stores the company name,
description, how to apply and work time (entry 47, slice 1), and each later
slice of entry 47 adds more: slice 5 added the contract options and their
pay. Built as written, a retry with the same key and title but another
description would replay the first posting instead of returning `reused`. The
design plans a `v2` prefix when more fields are stored. To decide: which
fields `v2` covers, how each is normalized (trimmed text, absent versus
empty), and whether the design is updated per slice or once when entry 2 is
built. `ideas/bulk-posting.md` repeats the title-only claim. Related: 2 and 47.
Source: review of entry 47, slice 1, step 3, 2026-12-16.

### 61. Decide how pages are rendered (`decide`)
There is no `web/` component yet. Static pages with JavaScript, a Node
server and Go templates differ in what must run, and in whether search
engines see text in the first HTML. Whether Googlebot indexes job pages that
need JavaScript is not verified. Proposed: the language is in the URL, such
as `/pl/`, with `hreflang` between versions (`research/localization.md`). To
decide: the rendering approach, the URL language per decision 0002, and
where label catalogs are read. Related: 39 and 62.
Source: label and language discussion 2026-12-17.

### 62. Decide the label catalogs for code sets (`decide`)
Labels of work time, seniority and the other code sets need a home per
language (decision 0002). Proposed: one catalog file per language, keyed by
code, with plural forms, embedded in the backend for emails and the Google
markup. To decide: the file format, which Go library renders plurals (a new
dependency, so ask first), a test that every code has a label in every
language, whether the frontend reads the same files, and the fallback
language. `research/localization.md` has the sources.
Related: 47 and 61.
Source: label and language discussion 2026-12-17.

### 64. Source, curate and seed the skills list (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
The `skills` table (entry 47, slice 6) starts empty, so the API cannot take
skills until a list is loaded, as with the locations (entry 51). To decide:
where the first list comes from (an open source or our own list, and its
license), who curates it and how an employer asks for a missing skill, and
the loader that runs after the migrations. Proposed: names and aliases in
PostgreSQL, like the places: `skill_names(code, lang, name)` and
`skill_aliases(code, lang or none, alias)`. A name is stored only where it
differs by language, and a missing one falls back to the default language
(per 0002). Postings keep only the code. Suggestions need the names and
aliases (entry 58).
A source to check (2026-12-18): ESCO has 13,939 skills with preferred and
alternative terms in 28 languages, Polish included, and is free to
download. Still open: the licence of the full dataset, the Polish labels and
the coverage of IT skills. Downloading it needs the owner's permission
(`research/job-taxonomy.md`).
Curation must also settle removals and merges: create looks the codes up
before its transaction, so a skill removed in between fails on the foreign
key and the employer gets a 500, not `unknown_value` at `skills[i]`. The
locations lookup has the same gap. Either skills are never deleted (a merge
keeps the old code as an alias), or that error is mapped to a field error.
Related: 47, 51, 58, 63 and 65.
Done when: the owner has decided the source, the curation and the storage of
names and aliases, and a design section says so.
Source: skills discussion 2026-12-17, question 9 in
`design/job-posting-fields.md`.

### 65. Credentials and conditions of a posting (`decide`)
Boards outside IT filter on things that are not skills: a driving category,
a forklift licence, a sanitary booklet, a medical licence (credentials, legal
gates), and start now, no experience, shifts, weekends, students welcome,
seasonal work (conditions of the offer). The test: a skill is something the
candidate knows, and a condition is a term of the offer. Decide before the
first non-IT field: whether credentials are their own kind or stay skills,
and which conditions become posting fields (seniority, work time, contract
and work model already are), with their filters and the Google for Jobs
mapping.
Related: 47, 58 and 63.
Done when: a design section lists the credentials and conditions that are
kept, where each is stored, and how it is filtered.
Source: owner discussion 2026-12-18, `research/job-taxonomy.md`.

### 68. Seed the categories and the skill links (`decide`)
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Design: `design/categories.md`
The tree (per 0016) starts empty, like the skills and the locations. To
decide, together with entries 51 and 64: the IT branch and its leaves (the
No Fluff Jobs groups in `research/search.md` are a start), the seed file and
its loader, the Polish and English names, the skill links to fields (the
`skill_categories` table), an optional ISCO-08 code per category for
Google's `occupationalCategory`, and the removal rule. Proposed: a category
is never deleted, and a merge keeps the old code as an alias. Create looks
the code up before its transaction, so a removed one would fail on the
foreign key, as entry 64 describes for skills. The loader must also refuse
to add children to a category that a posting uses, because the leaf check
runs before the create transaction and no table rule repeats it.
Done when: a design section says what is seeded, from where, and how it is
loaded.
Related: 51, 63, 64 and 67.
Source: owner discussion 2026-12-18.

### 69. The field selector and the field filter in search (`decide`)
Design: `design/categories.md`
The owner wants a field selector from day one (2026-12-18), listing the
roots with "all fields" as the default. To decide: the index fields (the
leaf and its ancestors), the request parameter of the search service, how
the selector scopes suggestions with the skill links (linked and universal
skills, widen when nothing matches, "show all skills"), and what the filter
panel shows per field.
Done when: the search contract and `design/categories.md` name the index
fields and the parameters.
Related: 55, 58, 63 and 68.
Source: owner discussion 2026-12-18.

### 74. Build publish at price 0 (`decide`)
Step 4 of the first visible slice. `POST /api/v1/jobs/{id}/publish` takes a
`duration` code and spends nothing. To decide: the duration codes, how
`published_at` and `expires_at` are set, the `published` constraints in
`design/job-posting-storage.md`, and how the credit spend plugs in later
(epic requirement 7).
Done when: a design section and the spec exist.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Design: `design/job-posting-api.md` ("First visible slice")
Related: 71, 73, 27 and 40.
Source: first visible slice discussion 2026-12-18.

### 77. Take the employer from the signed-in member (`build`)
Waits for sign-in (entry 12). Add `employers.members` with the employer, the
user's ID from `identity` (no foreign key, per 0017) and a role, `owner` first.
Registering an employer creates the owner membership in the same transaction.
Drop `employerId` from the create request (breaking for the frontend): the
employer comes from the signed-in member, and a member of several employers
picks one. The use case asks `employers` through a port whether the user may
post for it (`design/accounts-and-roles.md`).
Done when: a test shows that a member of employer A cannot create a posting
for employer B, and a spec exists and its list is ticked.
Design: `design/employers.md`
Related: 12, 49, 76 and 80.
Source: split from entry 49, 2026-12-19.

### 78. Agency postings: an "on behalf of" client (`decide`)
Today a posting belongs to the employer that posts and pays (owner,
2026-12-19). An agency is an employer of its own, and its client appears only
in the description. `research/verification.md` says Google may need the real
client as the hiring organization. This was not checked against Google's
current text. To decide: whether the posting gets an optional second
reference to the client, who may name a client, how an agency proves it may
post for one, and what the invoice shows (entry 24). The open questions are
in `ideas/agency-accounts.md`.
Done when: a design section says what is built and the owner has decided.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Design: `design/employers.md` ("Agencies")
Related: 24, 35 and 49.
Source: employers discussion 2026-12-19 (owner: "document it, add an entry").

### 79. Rename, retire and delete an employer (`decide`)
The first slice only registers. To decide: who may rename, what retiring
means for its postings and for new ones (a `retired` state and the code that
create answers), and deleting an employer under GDPR and the invoice rules
(entry 21). A rename shows on every posting at once, because `jobs` looks the
name up (entry 49). Until this is decided nothing deletes an employer, so a
stored employer that is missing on read is a 500.
Done when: a design section lists the operations and their rules.
Design: `design/employers.md`
Related: 21, 35, 49 and 80.
Source: employers discussion 2026-12-19.

### 80. Keep data right between modules without foreign keys (`decide`)
Per 0017 a module stores another module's UUID, and the database cannot check
it. To research, with sources (`research/README.md`): what goes wrong (a
reference to a deleted or retired row, a write that succeeds in one module
and fails in the next, a stale copy) and the usual answers (a check on write,
soft delete only, events through an outbox, a periodic check for dangling
references, a saga). Then decide which we need now, and when.
Done when: a file in `docs/research/` holds the findings with sources, and
the owner has decided what to build.
Related: 49, 77 and 79; decision 0017.
Source: employers discussion 2026-12-19 (owner).

### 81. Decide how to store employer properties (`decide`)
Per-employer values that override a default: the trust level, caps on drafts
and published postings, a limit on a first purchase, auto-approval, bulk
posting. Four options are in `ideas/employer-properties.md`: typed columns,
a typed one-to-one table, key-value rows, or a tier table. Proposed: typed
columns first, and key-value when about five override properties exist or a
generic admin and audit screen is wanted. To decide: the store, which
property comes first, whether a change log comes with it, and whether the
trust level is a property or part of verification's state.
Done when: `design/employers.md` states the store and its rules, and the
first consumer's entry names it.
Design: `design/employers.md`
Related: 12, 35, 37, 82 and 83; decision 0017.
Source: employers discussion 2026-12-20 (owner).

### 82. Approve a posting automatically for a trusted employer (`decide`)
Until trust levels exist, submit always leads to `pending_review` (entry 71).
Later the submit use case asks the employers module for the trust level
through a port, and a `trusted` employer's posting goes to `approved`, with a
log row "auto-approved" and the level. Checkout stays a separate step. To
decide: how an employer becomes `verified` and `trusted` (epic questions 15
and 19), which checks allow it, and where the level is kept (entry 81).
Done when: a design section and a spec exist.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Related: 35, 71, 73 and 81.
Source: submit discussion 2026-12-20 (owner).

### 83. Subscription allowance and premium plans (`decide`, postponed)
Revisit after the first paying employers (entry 37). A subscription would be
a monthly grant of credits, so submit and publish stay the same. To decide:
the unit of the allowance (proposed: posting-days, since a bare count invites
the longest duration), how a plan changes the price lookup, what happens to
an unused allowance, recurring invoices and KSeF (entry 21), and whether chat
or an ATS belongs to a plan (no source yet).
Done when: a design section says how a plan changes a price, and entry 36
agrees with it.
Related: 21, 36, 37 and 81.
Source: subscription discussion 2026-12-20 (owner). Research:
`research/revenue.md`, `ideas/subscriptions-and-postpaid-billing.md`.

### 84. Re-check codes against the lists at submit (`decide`)
Submit checks only that the eight fields are present. The codes were valid
at create, but the lists change: a category that gains children is no
longer a leaf, a place is retired (entry 53), a skill is removed. Such a
posting passes submit and only the reviewer can catch it. To decide:
whether submit re-runs the list checks, and the failure codes (`unknown_value`
and `not_allowed` at the item's path, as for create). It matters once the
lists are seeded (entries 51, 64 and 68).
Done when: a design section says whether submit re-checks, and a spec exists
if it does.
Design: `design/job-posting-fields.md`
Related: 51, 53, 64, 68 and 71.
Source: submit spec review 2026-12-20.

### 86. Keep a content snapshot when a posting is approved (`build`)
Entry 73 writes no snapshot: until edit (entry 16) exists an approved
posting cannot change, so its row is the evidence. Epic requirement 12 and
`design/job-posting-storage.md` want the approved content kept (jsonb, a
schema version and a content hash, on the log row). It must exist before
edit or publish (entry 74) ships, or the approved text is lost the first time
it changes. Needs the serializer of the posting with its lists, and the
retention period (entry 21).
Done when: the approve log row holds the snapshot, and a test shows that
editing an approved posting leaves the stored snapshot as it was.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Design: `design/job-posting-storage.md`
Related: 16, 21, 73 and 74.
Source: approve and reject design 2026-12-21 (owner).

### 87. A list of postings that wait for review (`decide`)
There is no way to find a pending posting: the admin opens one by its public
ID (entry 73). To decide: a `GET` with a status filter and paging, who may
call it, and whether it belongs to an admin module (entry 29). Needs sign-in
(entry 12) before it leaves localhost, since it lists every employer's drafts.
Done when: a design section and a spec exist.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Related: 12, 29 and 73.
Source: approve and reject design 2026-12-21 (owner).

### 88. Back the transition table with the database (`decide`, postponed)
The moves live in a Go table in `domain` (entry 73, step 1), and the database
checks only the values of `status` and `kind`. Moving the rules to a Postgres
table was weighed and rejected for now: a move has more rules than its
statuses (fields, `rev`, reason, role, credit), the domain does no I/O, and
enforcing it in SQL needs a trigger or logic in a statement. Two backstops
remain, and both guard only the log row, not a direct `UPDATE` of `status`:
a `CHECK` on the allowed combinations of `kind`, `from_status` and `to_status`
(proposed), or a seeded lookup table that the log references by a composite
foreign key, which also lets reports read the rules. Either needs an
integration test that tries every pair of the Go table, so the two cannot
drift apart. Revisit when publish and the later moves exist (entry 74), or if
something other than this app writes to `jobs.job_postings`.
Done when: the owner has chosen, and a test shows that a log row with a
combination outside the table is refused by the database.
Design: `design/job-posting-api.md` ("Approve and reject")
Related: 5, 73 and 74.
Source: approve and reject build discussion 2026-12-21 (owner).

### 89. Integration tests for the gaps in approve and reject (`build`)
Entry 85 found that approve and reject have two use case integration tests
each (entry 73). Submit has more. Add what is missing, in its own commit:
approve with a failing log insert (rollback), approve of an unknown ID, reject
with a stale revision (stores nothing), reject with a failing log insert
(rollback), reject of an unknown ID, and two rejects at once. Follow the submit
tests in `api/internal/jobs/internal/app/usecase/`. Skip what the domain,
adapter and module tests already cover.
Done when: each case has a test in `approve_job_posting_integration_test.go` or
`reject_job_posting_integration_test.go`, and `make test-integration` passes.
Related: 73 and 85.
Source: entry 85 build 2026-12-21 (code review).

## Done

### 1. Request fields are accepted but dropped (`decide`)
Done on 2026-12-14, in step 2 of entry 47: the create request takes `title`
only, so the strict decoder answers 400 to the eight fields that were never
stored.

### 3. Write the first unit tests (`build`)
Done in `5edbb21` (handler tests). The domain and use case tests came before.

### 18. Layer rules inside a module are not enforced (`decide`)
Done on 2026-12-15: depguard rules in `api/.golangci.yml` check the imports
of each layer in non-test files. depguard won over go-arch-lint because it
ships with golangci-lint, so `make check` runs it with no new tool.

### 20. Unit tests for platform code (`build`)
Done in `5cb77ec`: the middlewares, the generators, `logger.New` and the
server. `pg.NewPool` needs a real database and waits for entry 17.

### 27. Revive database transactions for the lifecycle (`decide`)
Done on 2026-12-14 (per 0010): `TxProvider` and `pg.DB` are back, and
nothing uses them yet. The commit uses the request context. Design:
`design/transactions.md`.

### 47. Build the posting fields in slices (`build`)
Done on 2026-12-18. The six slices are built: scalar fields, reference data,
transactions, locations, contract options with pay, and skills with their
order (`domain/skill`, migrations `00005` and `00006`). Spec deleted, see
git. Still open: real location codes need the seed (entry 51), and skills
need their list (entry 64). The owner has not committed it yet.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Designs: `design/job-posting-fields.md` and `design/job-posting-api.md`.
Related: 1, 26, 27, 45, 50 and 60. Source: fields discussion 2026-12-12. The
slice texts and the spec are in git history.

### 49. Post under an employer, not a typed company name (`build`)
Done on 2026-12-20, in two steps (spec deleted, see git): `ce401e4` made
create take a required `employerId`, and `ff46813` made the read return
`employer {id, name}`. Still open: taking the employer from the signed-in
member (entry 77), agencies (entry 78) and the submit rules (entry 71).

### 63. Model fields of work and categories (`decide`)
Done on 2026-12-18: decision 0016 and `design/categories.md`. One
`categories` tree, one leaf per posting, skills linked to fields. Building
it is entry 67, the seed entry 68 and the search side entry 69. The owner
has not committed it yet.

### 66. Write lists of rows in one statement (`build`)
Done on 2026-12-18: `JobPostingLocationRepo` and
`JobPostingContractOptionRepo` write with one `INSERT ... SELECT ... FROM
unnest(...)`, like `JobPostingSkillRepo`. The tests were not changed. The
owner has not committed it yet.

### 67. Build the category of a posting (`build`)
Done on 2026-12-18, in three steps: `domain/category`, migrations `00007` and
`00008` with both repos, and the use case with the `categories` request field
(spec deleted, see git). Still open: a category is not required at submit
yet, which is entry 71, and the response carries none.
The owner has not committed step 3 yet.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Design: `design/categories.md`
Related: 47, 63, 68 and 70.

### 75. Read a posting in one snapshot (`build`)
Done on 2026-12-18: `pg.DB.InReadTx` and `out.TxProvider.InReadTx` run a
`REPEATABLE READ`, read-only transaction, and `GetJobPosting` reads inside it.
The owner has not committed it yet.
Design: `design/transactions.md`
Related: 16, 47, 71, 72 and 73.

### 72. Read a posting in any status (`build`)
Done on 2026-12-18, in three steps (spec deleted, see git): the repos, the
use case and `GET /api/v1/jobs/{id}`. The body is the create request plus
`id` and `status`, and a role check waits for entry 12. The read of a saved
posting runs in one snapshot (entry 75).
The owner has not committed step 3 yet.
Epic: job posting lifecycle (`epics/job-posting-lifecycle.md`)
Design: `design/job-posting-api.md` ("First visible slice")
Related: 12, 16, 47 and 71.

### 70. Share the code format check between skills and categories (`build`)
Done on 2026-12-18: `validation.CheckCode` serves `domain/skill` and
`domain/category`, whose tests did not change (see git).

### 4. Title validation gaps (`build`)
Done on 2026-12-18, with entry 48: a title of only invisible characters is
`required`, and `FuzzNewDraft` checks that an accepted title has no
direction control.

### 48. Invisible characters that the posting rules accept (`decide`)
Done on 2026-12-18 (owner decision). Free text refuses direction controls,
tag characters, U+2028 and U+2029, and text with nothing visible counts as
empty. The apply link and email refuse every format character. Rules:
`design/job-posting-fields.md`. Kept on purpose: joiners and other format
characters inside text. Not covered: letters that render blank (U+3164,
U+2800) and invisible characters at the edge of a text, which is not
trimmed.

### 76. Build the employers module and register an employer (`build`)
Done in steps 1 to 4 (`dc75b3f`, `5f852d5`, `6f188d4`, `6eed61b`), then
`0dfc1b1` (`NewModule`) and `fd3ce96` (the `jobs` `EmployerClient`). Spec
deleted, see git. Design: `design/employers.md`.

### 71. Build the submit rules and the submit endpoint (`build`)
Done in four steps: `81ded38` (domain rules), `1e94580` (storage and the
log), `780ec51` (the use case and `app/service`, per 0019) and `041428e` (the
endpoint). Spec deleted, see git. Design: `design/job-posting-api.md`
("Submit"). Open: who may submit (entry 12) and the trust-level policy
(entry 82).

### 73. Build approve and reject (`build`)
Done in six steps, "approve and reject: ... (step N)" in git: the table of
moves, the domain methods, storage, the read with `rev` and `rejection`, the
use cases and the endpoints. Spec deleted, see git. Design:
`design/job-posting-api.md` ("Approve and reject"). Open: who may approve
(entry 12), the content snapshot (entry 86) and the review queue (entry 87).

### 85. Integration tests for the other use cases (`build`)
Done in one commit, see git: `create_job_posting_integration_test.go` and
`get_job_posting_integration_test.go`, in the `usecase` package of `jobs`.
They cover commit and rollback across repos, the public ID retry in a new
transaction, the snapshot read and the rows read back. Approve and reject
already had integration tests from entry 73. Open: whether the module tests
shrink to the HTTP path. The approve and reject gaps are entry 89.

## Dropped

### 22. Context passed to the transaction commit (`decide`)
Dropped while transactions were parked (0008). The answer is in
`design/transactions.md`, under "Which context is used where".
