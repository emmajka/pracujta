# Contract between the API and the search service

- Status: draft
- Scope: global

Proposals only, nothing is built. The owner changes this file. A session
working in `api/` or `search/` proposes changes in its report. Related:
backlog entries 38, 39, 40 and 44.

## Why a contract
The Go API (`api/`) and a search service (`search/`, a Rust spike) are built
in separate sessions. This file is the one thing both depend on. The Go side
codes against an outbound port and a fake adapter, so neither side waits for
the other. Whether search becomes a separate service at all is open (entry
44), so the port must also be satisfiable by an adapter inside the API, for
example on PostgreSQL (entry 38).

## Boundary
- The `jobs` module and PostgreSQL hold the truth. The service holds an index
  of published postings. The index is derived, written only through this
  contract, and can be rebuilt from `jobs` at any time.
- A posting that stops being published is removed from the index.
- A posting is identified by its public ID (per 0005).
- Proposed: a search returns ordered public IDs and facet counts. The API
  loads the posting cards from PostgreSQL, so the detail page and the apply
  action read live data (`research/search.md`).
- The service is internal. Only the API calls it.

## Indexing
- `PUT /v1/jobs/{publicId}` replaces the whole document. It carries a `rev`
  that grows with each change to the posting. The service ignores a call
  whose `rev` is lower than the stored one, so a repeated or late call does
  no harm.
- `DELETE /v1/jobs/{publicId}` removes it. An unknown ID is not an error.
- `GET /v1/index/revs?cursor=` lists pairs of public ID and `rev`, in pages.
  The reconciliation job (entries 27 and 40) compares them with PostgreSQL,
  then pushes what is missing or old and deletes what is extra. A full
  rebuild is the same job with an empty index.
- The document holds only what search needs: text (title, description,
  language per 0002), skills as normalized tags, category, place and remote
  flag, employment and contract type, salary range, employer name and the
  publication date. The fields come from `design/job-posting-fields.md`.
- The API pushes after the PostgreSQL write succeeds. No database transaction
  covers the push, so a failed push leaves the index stale, which the
  reconciliation repairs.

## Query
`POST /v1/search` takes JSON:
- `text`: the text box string. Words, quoted phrases and `-term`. `or` only if
  the engine supports it (entry 39).
- `filters`: field name to list of values. OR within a field, AND across
  fields.
- `sort`: `newest` or `relevance`.
- `facets`: the fields for which counts are wanted.
- `limit` and `cursor`: keyset paging. The cursor is opaque and issued by the
  service (entry 40).

The answer holds `ids` in order, `nextCursor` when there is more, `total`,
`facets` (field to list of value and count) and `indexVersion`. The
`indexVersion` changes when the index changes, so it can be part of a cache
key (entry 40).

`GET /v1/suggest?q=&limit=` returns skills, positions, companies and places
that match the typed prefix, with counts
(`ideas/search-box-query-parsing.md`).

## Errors, time and versions
- Bad input is a 4xx with a machine-readable code. An unavailable index is a
  503. The API turns both into its own errors and never passes them on.
- The caller sets a deadline for each call. No latency target exists yet. The
  idea file asks for one, with a p95 end to end and an owner for the
  measurement.
- Paths start with `/v1`. Within a version, changes only add.

## Open
- Whether the answer also carries the card fields, to save the second query.
- A delete must leave a record with its `rev`, or a late older `PUT` brings
  the posting back. How long to keep it.
- How the push is triggered: an inline call, an outbox or a queue (entry 40).
- How the API proves itself to the service, or whether network isolation is
  enough.
- Exact or approximate `total`, and the cost of each.
- Whether the query carries a language, since the text configuration follows
  the posting language (`research/search.md`).
- The error body: ideally the API's own, so one decoder serves both.
- A machine-readable form, such as OpenAPI, so both sides check the same
  shapes in tests.
