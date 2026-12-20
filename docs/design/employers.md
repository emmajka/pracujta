# Employers

- Status: in progress
- Scope: api/employers
- Date: 2026-12-19

The `employers` module: a company that posts jobs, how it is registered, and
how a posting refers to it. The model of users, members and roles is in
`accounts-and-roles.md`. Built so far (backlog entry 76, steps 1 to 4): the
table, the domain, the `RegisterEmployer` use case, `POST /api/v1/employers`
and `employers.Bridge`, the public face. In `jobs`, the `EmployerClient` port
and its in-process adapter are built, and so is the posting side (entry 49):
create takes `employerId` and the read returns `employer`. The rule for
references between modules is decision 0017. Each item
is marked `owner` (decided by the owner) or `proposed`.

## First slice (owner, 2026-12-19)
Built before sign-in (entry 12), so that a posting carries an employer and
not the typed `companyName` (entry 49).
- An employer is a company, not a person. It has an internal UUID, a public
  ID (per 0005), a name and timestamps, and nothing else. Tax ID,
  verification state and trust level come when billing and review need them
  (entries 21, 24 and 35), each as a column added later.
- Names are not unique. Two companies may share a name.
- Members and roles come with entry 12, as a second table
  `employers.members` that holds the user's ID from `identity`. The table
  has no foreign key to it (0017). Nothing built now is thrown away.
- A module of its own, because a company is not a user and not a posting
  (`accounts-and-roles.md`). It is built with the same layers as `jobs`.
  Splitting it into a service is not planned (owner, 2026-12-19). The port
  below is the seam that would make it cheap.

```sql
CREATE SCHEMA employers;

CREATE TABLE employers.employers (
    id         uuid        PRIMARY KEY,
    public_id  text        NOT NULL,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz,
    CONSTRAINT employers_public_id_key UNIQUE (public_id)
);
```

The migration `internal/employers/migrations/00001_create_employers.sql` is
the source of truth for the exact SQL.

## Register an employer
- `POST /api/v1/employers` takes `{"name": "..."}` and answers 201 with
  `{"id": "<public ID>", "name": "..."}`. (owner)
- The name is required, one line, at most 200 runes, with the text rules of
  `job-posting-fields.md` (the check is in `internal/shared/validation`, so
  both modules use one copy), and no format character such as a zero-width
  space (`invalid_characters`), as for `apply.value`. A broken rule is a 422
  with `{field, code}`, as for postings (`api/docs/http.md`).
- A taken public ID is retried with a new one, up to 5 attempts, as for
  postings (`platform/publicid`).
- Open on localhost until entry 12, as create and read are (owner,
  2026-12-18). Anyone can register any name, so nobody may rely on a name
  before verification (entry 35). After sign-in, a signed-in user registers
  an employer and becomes its first member in the same transaction
  (entry 77).
- A retried request registers a second employer (entry 2).

## How a posting refers to an employer
- The create request has a required `employerId`: the employer's public ID.
  A missing value is a 422 `required`, and an unknown one a 422
  `unknown_value`. The text check runs first, so a control character never
  reaches the database. There is no format check on the ID, as for postings.
  (owner)
- `jobs.job_postings.employer_id` is the employer's internal UUID. It has
  no foreign key, because the table belongs to another module (0017). The
  `company_name` column is dropped. (owner)
- `jobs` looks the name up and does not copy it, so a rename shows on every
  posting. A frozen copy at publish can be added in entry 74. (owner)
- `jobs` defines an outbound port `EmployerClient` with `GetByPublicID` and
  `GetByID`, and its own `Employer` and `ErrEmployerNotFound`. The adapter
  `adapter/out/inprocess` calls `employers.Bridge`, and `cmd/server` builds it
  with `jobs.NewEmployerClient` (`api/CLAUDE.md`). The UUID crosses the border
  only inside the backend.
- The read returns `employer: {id, name}` with the public ID. The create
  response does not change. (owner)
- A stored employer that cannot be found on read is a 500. Nothing deletes
  employers yet (entry 79).
- The lookup never runs inside a transaction. One pool serves all modules
  (owner, 2026-12-19), and a request that holds a transaction connection
  while it waits for a second one can stall the pool (entry 13). Create
  looks the employer up before `InTx`. The read looks it up after the
  snapshot transaction ends. The lookup is not part of the posting's
  snapshot, because the name is not versioned with the posting.
- Each module has its own `pg.NewDB(pool)`. The transaction in the context
  belongs to that `DB`, so a transaction of one module is never joined by the
  other.
- The database cannot check the reference, so the use case does on write.
  How to keep references right over time is entry 80.

## Agencies (owner, 2026-12-19)
A posting belongs to the employer that posts it and pays. An agency is an
employer of its own, and a client company appears only in the description,
such as "we are looking for candidates for company B". A member can only act
for employers they belong to (entries 12 and 77), so nobody posts under an
employer they do not belong to. Copying a real company's name stays possible
until verification (entry 35).
- Google may want the real client as the hiring organization for such
  postings (`../research/verification.md`, `../research/seo.md`). This was not
  checked against Google's current text.
- An optional "on behalf of" reference on the posting would be one more
  column. It is entry 78 and is not built.

## Frontend impact
- Create: `companyName` is removed (breaking) and `employerId` is required.
  Until sign-in, the client registers the employer first and keeps its `id`.
- Read: `companyName` is replaced by `employer: {id, name}`.
- New endpoint: `POST /api/v1/employers`.
- After sign-in (entry 77), `employerId` leaves the create request. The
  employer comes from the signed-in member.

## Not built, open
- Members, roles and the owner membership (entries 12 and 77).
- Verification, trust level and tax ID (entries 21, 24 and 35).
- Renaming, retiring and deleting an employer (entry 79).
- A public company profile: not shaped.
- Where credits and invoices live: not decided. Probably not in this module.
