# Job posting storage and edits

- Status: not built
- Scope: global
- Date: 2026-12-10

How a job posting is stored, versioned and edited across its lifecycle. Part
of the epic `../epics/job-posting-lifecycle.md`. Nothing here is built or
accepted as a decision record. Each item is marked `owner` (the owner's own
idea), `proposed` (a recommendation, not confirmed) or `open`.

## Three needs
They are easy to mix up and need different storage.
1. Evidence for us: what exactly was approved, and what was live on a given
   day, for disputes and fraud checks.
2. Undo for the employer: reverting to an earlier text. Not needed at
   launch.
3. A defense against bait and switch: a posting approved as one job and
   edited into another, or one paid posting rewritten many times for
   different customers.

## Storage
- `jobs.job_postings` holds the current state, updated in place. It keeps
  `status`, an integer `rev` that grows on every real change,
  `first_published_at`, `published_at` and `expires_at`. (proposed)
- One append-only history table, owned by the `jobs` module, named
  `jobs.job_posting_log` (owner, 2026-12-20). A row has the posting,
  a sequence number, a kind (submitted, approved, rejected, published,
  edited, renewed, closed, removed), the actor and role, a reason, and the
  from and to status. Snapshot rows add the content as `jsonb`, with a schema
  version and a content hash. `jsonb` means that adding fields later needs no
  migration of old rows. (owner: a separate log table; proposed: the rest)
- Snapshots are taken at submit, approve, publish, and each allowed edit of a
  live posting. Draft saves are not versioned. A save that changes nothing
  creates no snapshot and does not change `rev`. (proposed)
- Retention: snapshots are deleted after a period. The period is a legal
  question (backlog entry 21). Snapshots may hold contact data. (open)
- Columns of `jobs.job_posting_log` for submit (owner, 2026-12-20): `id`
  (identity, gives the order), `job_posting_id` (foreign key, same module),
  `kind`, `from_status`, `to_status`, `rev` and `created_at`, with an index
  on `(job_posting_id, id)`. The actor (entry 12, no foreign key per 0017)
  and the reason (entry 73: `reason text`, required for kind `rejected`) are
  added with the code that writes them. Submit
  sets `updated_at`, leaves `rev` alone and records it. It locks the posting
  row first, so any later edit must take the same lock, or the check and the
  move could see different content.
- The state change and its history row commit in one transaction, through
  `TxProvider` (`transactions.md`). (proposed)

## Why not version every edit
- Volume is not the main problem. PostgreSQL compresses and moves large text
  out of the row once a row passes about 2 kB, so a snapshot may cost a few
  kB (our estimate, not measured). The problem is a row per save that nobody
  reads. One abuser editing 1000 times a day adds a few MB a day.
- WordPress keeps unlimited revisions by default, and a cap set later does
  not remove the existing pile. So the cap is decided on day one.
- Google's API guidance (AIP-162) lets the API choose when to create a
  revision: on every change, on important state changes, or on request. It
  says nothing about retention. We choose important state changes.
- Fowler's Audit Log is cheap to write but hard to query, and the tighter it
  is tied to regular processing the less useful it is. Our admin review
  compares content with the last approved snapshot, so we need structured
  snapshots, not free text. His Temporal Object is for cases where the
  business refers to explicit versions, such as contract amendments, which
  does not fit us.
- Sources: https://google.aip.dev/162,
  https://martinfowler.com/eaaDev/AuditLog.html,
  https://martinfowler.com/eaaDev/TemporalObject.html and the PostgreSQL TOAST
  page https://www.postgresql.org/docs/current/storage-toast.html (read
  through a search summary).

## Constraints
- `status` stays a column with a `CHECK` on the allowed values. A second
  `CHECK` requires the dates on `published`:
  `status <> 'published' OR (published_at IS NOT NULL AND expires_at IS NOT
  NULL)`. (owner: the column; proposed: the checks)
- `public_id` stays unique on its own. A key of `public_id` plus status adds
  nothing, because the single column is already unique. That shape only
  makes sense with two rows per posting (a draft and a live one), which we
  avoid (see "Rejected"). (proposed)
- A transition is one statement:
  `UPDATE ... WHERE id = $1 AND status = $expected`, and where a person saw
  the content, also `AND rev = $seen`. The use case checks the rows
  affected, so two clicks cannot publish twice. (proposed)
- A partial index on `expires_at` for published postings serves the expiry
  job. Standard PostgreSQL, not checked in this session. (proposed)
- Caps on drafts and on published postings are per-employer settings with
  defaults, counted in the use case. A burst of parallel requests can
  overshoot slightly, which is acceptable for an abuse limit. Placeholders,
  not researched: 20 drafts, 200 published. (owner: the idea of a high cap
  on published postings, about 200; the numbers are open)

## Approval bound to a revision
(owner's idea, agreed)
- The admin screen loads `rev = 3`. If the employer saves in between, `rev`
  becomes 4, and `approve(rev = 3)` fails with a conflict. The admin reloads
  and reviews what is actually there.
- The write also checks `status = 'pending_review'`, so two admins cannot
  both approve.
- `rev` should not change on a save that changes nothing. Compare content
  hashes before bumping.
- The API exposes it as a body field, and a stale value is a 409
  (`job-posting-api.md`, "Approve and reject"). It is not an `ETag`: submit
  changes the status without changing `rev`, so `rev` does not change with
  every response. (owner, 2026-12-21)

## Edit rules by state
Proposed, except where marked open.

| State | Employer edits | Why |
|-------|----------------|-----|
| `draft` | Everything, in place, no history | Cheap, nothing is promised yet |
| `pending_review` | Only after withdrawing back to draft (open: or allow edits, with the revision check) | The reviewer needs a fixed text |
| `approved` | An edit returns it to draft | Approval applies to exactly the reviewed content |
| `published` | Non-frozen fields, within the cap, each with a snapshot | See below |
| closed, expired, removed | None. Publishing again starts a new run | Keeps each run's history clean |

Lock or allow edits during review: the revision check is needed either way.
Locking keeps one simple invariant, that what the admin sees is what gets
approved. Allowing edits lets an employer fix a typo without losing the
queue place, at the cost of more handling and wasted review work.

## Bait and switch
Competitor evidence is thin (see `research/market.md`, "Edits and
moderation"): one board lets published edits through without re-moderation
and acts after the fact.
- Freeze the identity fields while a posting is published: title, hiring
  company and the type of location are the likely ones. A change means closing
  and publishing a new posting, which costs a credit. Which fields count is
  open, because the posting's field list is not decided (backlog entry 26).
  The apply link is a likely candidate, since a swapped link is a fraud
  vector in the "link out" apply flow.
- Cap the content edits per run, where a run is one paid publication and
  renewals extend the same run (open: the value N, whether renewals reset it).
  Start by flagging a posting for an admin at N edits, and turn the flag into
  a refusal later if needed. The history lets us count edits without a schema
  change.
- Over the cap, refuse the save with a message. An admin may grant an
  exception (open: who, and how it is recorded). (proposed)
- Optionally, treat a large rewrite of the description as several edits,
  using a text similarity measure. An untested heuristic. (open)
- Terms: one posting is one position. Google forbids misrepresenting jobs and
  fake jobs (`research/seo.md`).
- None of this stops a patient abuser who changes one description slowly.
  The controls that matter most are verified employers, takedowns and the
  history as evidence.

## Google constraints
- `datePosted` must not change when the posting has not changed. Keep
  `first_published_at` apart from the last edit time.
- The Indexing API default quota is 200 publish and delete requests a day for
  the whole project. Edits must not notify Google one by one, or one abuser
  burns the quota. Notify in batches, and rely on sitemaps for the rest
  (backlog entry 31). Details and sources: `research/seo.md`.

## Rejected
- Version every save: a row per save nobody reads, and the volume risk.
- Full Temporal Object: more than the need.
- Two rows per posting, a draft beside the live one, as Sanity does with
  separate draft and published documents. It needs a stable posting ID and a
  partial unique index, and a pending-change concept. Not needed while edits
  of a live posting are applied at once or refused.
- Queueing over-cap edits for review: needs that pending-change concept.
  Refusing with an admin exception is simpler. It can be added later if
  employers ask.

## Later
Ideas that came up and are not decided. Nothing here is planned.
- Employer-facing revert: restoring a snapshot as a new draft. Cheap once
  snapshots exist.
- Queued edits (a pending change beside the live posting).
- The similarity check on descriptions.
- Edits during review, with the revision check.

## Open questions
1. The posting's field list and description format (entry 26). The frozen
   fields, the snapshot schema and the Google markup depend on it.
2. Which fields are frozen once published.
3. The edit cap: value, flag or refuse, reset on renewal. Who grants an
   exception.
4. Lock or allow edits during review.
5. Retention of snapshots and the contact data in them (entry 21).
6. Draft deletion: hard delete when never submitted, or keep a record.
7. The numbers for the draft and published caps.

## Not verified
- Compressed snapshot sizes.
- Competitor edit policies beyond one board.
- Whether the Indexing API quota can be raised.
- The Strapi and Contentful draft models. Strapi was seen only through
  third-party write-ups, and Contentful not at all.
- Polish rules on how long posting history may be kept.
