# 0005: Give each resource a public ID next to its internal UUID

- Status: accepted
- Date: 2026-12-08
- Scope: api
- Supersedes: none

## Context
A UUIDv7 starts with its creation time. An ID in a URL is hard to change.

## Decision
We will give a resource that is shown outside the backend a public ID next to
its internal UUIDv7: 10 random characters of lowercase Crockford base32,
unique and never changed. It is the `id` in API responses. The UUID never
leaves the backend.

## Consequences
A collision is rare: the repo reports it and the use case retries with new
IDs. The format may change later, but issued IDs must keep working. Details
are in `platform/publicid`.
