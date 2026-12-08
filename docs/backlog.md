# Backlog

Work that is deferred, undecided or only an idea. Rules live in `CLAUDE.md`
files, decisions in `decisions/`. This file holds what is still to do.

How to use it:
- Add an entry when we defer something. The owner approves each change.
- Each entry has a short title, why it matters, where it came from, and a
  tag: `decide` (needs a discussion first) or `build` (clear enough to do).
- Move an entry to Done with the commit or PR when it is finished. A decision
  that comes out of an entry becomes a record in `decisions/`.
- Entries in Later are numbered from 1 so we can refer to them. A number is
  only a position: it can change when entries are added, moved or removed.
- Keep the text short. Move an entry to GitHub Issues if this file gets
  unwieldy.

## Now

Nothing yet.

## Next

Nothing yet.

## Later

### 1. Request fields are accepted but dropped (`decide`)
`createJobPostingRequest` and the create command take nine fields, but only
`title` is stored. A client sends the rest and still gets 201.
Source: code review 2026-12-08.
Options: remove the unsupported fields so the strict decoder answers 400
(recommended), answer 422 per field, or store them.

### 2. Retried POST creates a duplicate (`decide`)
Every request generates a new ID, so a client retry after a timeout or a
504 creates a second posting. Needs an idempotency approach: `PUT` with a
client-chosen ID, an `Idempotency-Key` header (IETF draft, not an RFC), or
nothing for now.
Source: code review 2026-12-08.

### 3. No tests in the repo (`decide`)
There are no `_test.go` files, and the api has no test rules yet. Needs an
approach: hand-written doubles or generated mocks (`mockery` is installed but
unused), and repository tests against a real PostgreSQL.
Source: code review 2026-12-08.

### 4. Title validation gaps (`build`)
`domain.NewDraft` accepts a NUL character, control characters and newlines,
bidirectional override characters, and a title made only of zero-width
characters. A NUL probably fails in PostgreSQL and becomes a 500 (not
verified against a real database).
Source: code review 2026-12-08.

### 5. The database enforces only the status rule (`build`)
`jobs.job_postings` has a `CHECK` on `status` only. Title length and
non-empty are checked in code but not in the database.
Source: code review 2026-12-08.

### 6. Migration 00001 was edited in place (`decide`)
The ID default was removed and the `public_id` column was added in
`00001_create_job_postings.sql` while the branch was in progress. Local
databases need `docker compose down -v && docker compose up -d`. Decide
whether to say so in the commit message. Also, compose runs `postgres:19` and
Cloud SQL offers PostgreSQL 18, so versions differ.
Source: code review 2026-12-08.

### 7. The module's public face leaks infrastructure types (`decide`)
`jobs.NewHandlers` takes `*pgxpool.Pool`, `*uuid.Generator` and
`*publicid.Generator`, so `cmd/server` and the module are tied to those types.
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
- The warning log for `ErrUnavailable` includes the pgx connect error, which
  names the database user, name and host.
- `domain.JobPostingID(id)` is an unchecked conversion in the use case.
- The use case generates the UUID and the public ID before it validates the
  title.
- `gosec` rule G115 is excluded for the whole repo.
- `trackingWriter` hides `http.Flusher`. Use `http.NewResponseController`.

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
- `Dockerfile` and CI.
- `govulncheck`.
- Rate limiting and DDoS protection (for example Cloud Armor) in front of
  the API.

### 12. Authentication (`decide`)
Approach not chosen. The principle is in `api/CLAUDE.md`: authentication runs
before the handler, and the use case decides whether the caller may act.

## Done

Nothing yet.
