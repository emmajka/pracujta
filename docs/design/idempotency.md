# Idempotency for creating a job posting

- Status: not built
- Scope: global

Postponed on 2026-12-08 for the development phase.
Nothing in the code does this yet, so a retried create makes a duplicate
draft. This file holds the researched and tested design, so it can be built
later without redoing the work. Build it before production. It needs
database transactions (`transactions.md`). Related backlog entries: 2, 13,
14, 15 and 16.

## Problem
`POST` creates a new posting on every call, and the server cannot tell a
retry from a new request. Duplicates come from:
- A deadline or 504: the first request may have succeeded, the client
  retries, and a second posting appears.
- A dropped response, a double click, or a client library that retries.
- Two requests at the same moment with the same intent.
- A typo fix: the user edits the form after an unknown outcome and sends it
  again. A new key then creates a second posting, and the server cannot
  detect it. See the frontend rules.

Our only client is our own frontend, so we control the client side too.

## Contract
- The client sends a required `Idempotency-Key` header with a UUID, one per
  attempt. The domain checks it and lowercases it. Missing: 422
  `{field: "idempotencyKey", code: "required"}`. Not a UUID: code
  `invalid`. The check runs before any ID is generated or any database call.
- Same key, same content: 201 with the stored posting in its current state,
  not a second row.
- Same key, different content: 422 `{field: "idempotencyKey", code:
  "reused"}`.
- Keys are global until authentication exists, then scoped as
  `(company_id, key)`. Keys are kept forever for now.

## Design (plan A, chosen)
A separate table, with the key claimed first in the same transaction as the
posting insert. Migration `00002` (a new file, never an edit of `00001`):

```sql
CREATE TABLE jobs.idempotency_keys (
    key                 uuid        PRIMARY KEY,
    request_fingerprint text        NOT NULL,
    job_posting_id      uuid        NOT NULL
        REFERENCES jobs.job_postings (id) DEFERRABLE INITIALLY DEFERRED,
    created_at          timestamptz NOT NULL DEFAULT now()
);
```

The foreign key is deferred, because the key row is inserted before the
posting row. `created_at` keeps a later cleanup possible.

Flow, in the use case, inside one transaction (see `transactions.md`):
1. Validate the key and the title. Build a draft with fresh IDs.
2. Claim: `INSERT INTO jobs.idempotency_keys ... ON CONFLICT (key) DO
   NOTHING`. One row affected means the key is new.
3. New key: save the posting as today.
4. Existing key: read the stored row. A different fingerprint returns the
   `reused` error. The same fingerprint loads the posting by ID and returns
   it, and the use case logs `idempotentReplay`.
5. A public ID collision still returns `out.ErrPublicIDTaken`. The whole
   transaction rolls back, key claim included, and the loop starts again with
   a new UUID and a new public ID.

Fingerprint: `v1:` plus the hex SHA-256 of the trimmed title, computed in
the domain with the standard library. It covers the title only, because only
the title is stored today. When more fields are stored, a `v2` prefix keeps
old keys comparable. Which fields it covers is open (backlog entry 60). The
fingerprint is stored at creation, because comparing with the saved row
would break after the posting is edited.

Concurrency: a second claim of the same key waits for the first transaction
to end. If the first commits, the claim affects zero rows and the second
request replays. If the first aborts, the second claims the key itself. The
key claim has one conflict target, so zero rows always means the same thing.
The posting insert is a plain `INSERT`: the repo recognizes a public ID
collision by its constraint name, and a failed insert aborts the transaction
(see `transactions.md`, "Insert conflicts"). The primary key collision of a
posting stays an error and is not retried.

Code to add:
- Domain: an `IdempotencyKey` type with its check, the fingerprint
  function, the codes `invalid` and `reused`, and an error for a reused key.
- Port `out.IdempotencyKeyRepo` with `Claim` and `Find`, and
  `JobPostingRepo.FindByID`. A postgres repo for the key table.
- The command gets the key. The handler reads the header.
- `.golangci.yml`: allow the log key `idempotentReplay`.
- `api/CLAUDE.md`: a rule for the header and the 201 and 422 behavior.
- An ADR for the contract, only after the owner approves it.

## Rejected plans
- B: key and fingerprint columns on `job_postings`. One insert then has two
  unique constraints, and `ON CONFLICT` takes one target. The other conflict
  raises error 23505, so the repo must detect it by constraint name. It
  touches the table that holds public IDs, and keys cannot be cleaned up on
  their own.
- C: `PUT` with a client-chosen ID. The client would choose the public ID,
  which allows squatting and enumeration and breaks "the server generates
  IDs". It still needs a content comparison, and it changes the API shape.

## Sources
- IETF draft `draft-ietf-httpapi-idempotency-key-header` (version 09,
  still a draft, not an RFC): 422 for a payload mismatch, 409 for a request
  in flight, 400 for a missing key. Expiry and scope are left to the
  implementer.
  https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/
- Stripe: keys may be removed after at least 24 hours.
  https://docs.stripe.com/api/idempotent_requests
- Brandur, "Implementing Stripe-like Idempotency Keys in Postgres": a key
  table, recovery points, a reaper after about 72 hours. When all state is
  local to one database, a simpler approach works. We use the simpler one.
  https://brandur.org/idempotency-keys
- AWS Builders' Library, "Making retries safe with idempotent APIs": a
  client token, atomic recording, a mismatch is an error, a retry returns a
  semantically equivalent response. Its EC2 example keeps records for the
  resource lifetime plus an interval, and it says requirements vary by
  service.
  https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/
- PostgreSQL docs: `INSERT` and `ON CONFLICT`, unique index checks, Read
  Committed.
  https://www.postgresql.org/docs/current/sql-insert.html
- RFC 9110 section 9.2.2: `POST` is not idempotent. Not re-read when this
  file was written. https://www.rfc-editor.org/rfc/rfc9110.html
- Go `net/http` transport: retries a `POST` only when it has an
  `Idempotency-Key` or `X-Idempotency-Key` header and the body can be read
  again. The Cloud Run claim is under "Not verified".

## What was tested
A scratch implementation of plan A ran against a throwaway PostgreSQL 19,
through the real handler. It was not kept in the repo. Its posting insert
used `ON CONFLICT (public_id) DO NOTHING`, and `Create` is a plain `INSERT`
now, so rerun the collision cases when this is built. All of these passed,
also five repeats with the race detector:
- A new key creates one posting and one key, and answers 201.
- The same key and content replays the same ID and body, with no new row.
  A title with extra spaces and an uppercase key also replay.
- The same key with another title returns 422 `reused`, and no new row.
- A missing, blank or malformed key returns 422, and nothing is written.
- A valid key with a blank title returns 422 and leaves no key row, so the
  key is still usable afterwards.
- 8 concurrent requests with one key give one posting and one key, and the
  same ID in every response.
- 6 concurrent requests with one key and two titles give one posting.
- 8 concurrent requests with different keys give 8 postings and 8 keys.
- A public ID collision rolls back the key claim and retries. The key then
  points to the second posting ID. Five collisions in a row fail and leave
  no posting and no key.
- A primary key collision is not retried and leaves no key.
- An unreachable database returns 503.

Earlier experiments on PostgreSQL 19 also showed that a waiting claim ends
when the first transaction commits or aborts, and that `lock_timeout` and
`statement_timeout` cancel the wait.

## Not verified
- PostgreSQL 18. Compose runs 19, and the Cloud SQL versions on offer were
  not checked (backlog entry 6 assumes 18). `ON CONFLICT DO SELECT` is new
  in 19, so do not rely on it.
- Cloud Run: that a 504 on timeout leaves the first request running, so it
  may still finish. Assumed, not checked.
- Load: a burst of same-key requests holds pool connections while they wait.
  See "Duplicate requests can exhaust the pool" in the backlog.
- Whether a Google load balancer retries a `POST`, and whether browsers
  retry one on their own.
