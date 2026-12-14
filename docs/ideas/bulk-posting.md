# Bulk posting

- Status: idea
- Date: 2026-12-10
- Scope: global

A trusted employer tired of adding postings one by one may want to add or
publish many at once. Agencies are the likely users (`agency-accounts.md`).
Nothing is decided or built. We must come back to this and consider it while
the posting lifecycle API is designed (backlog entry 34). The choices touch
idempotency, caps, transactions and checkout, and are cheaper to keep open
now than to add later.

"Bulk" covers three steps with different needs:
- Create N drafts: not in the docs. The code has only the single create.
- Submit N: each posting takes its own review path, by trust level.
- Publish N: journey J6 in the epic. Open question 2 (all or nothing).

## Approaches
1. Client-side bulk, no bulk create endpoint. The frontend reads a table or
   CSV in the browser and calls the single create N times, one idempotency
   key per item. The server adds one batch concept: set checkout, "price and
   publish these postings" (J6). For: no new contract, per-item errors and
   idempotency as designed, no size or timeout limit. Against: N round
   trips, nothing for scripts or ATS tools, a closed tab leaves some drafts.
2. Synchronous `POST` of an array (about 50 items), optionally submitting.
   One result per item, committed per item. For: one call for any client.
   Against: a replay must return the same per-item results, a 504 leaves N
   unknown outcomes, it needs caps on size, items and drafts, and it needs
   transactions. Worth it only if a non-browser client appears. Past a few
   dozen items it turns into 3.
3. Asynchronous import job: `POST` a file or array, get 202 and an import ID,
   a worker creates the drafts, the client polls a per-row report. For: it
   handles hundreds, it is the pipeline that employer-authorized import and
   feeds would need, and it can pace Google notifications. Against: it needs
   background jobs (entry 30), new tables, a retention rule for uploaded
   files that may hold contact data, and it is the most work.

Leaning (proposed, not confirmed): 1 now, design 3 when import or feeds are
scheduled, 2 only for a non-browser client. This assumes N from 5 to 50. If
we expect hundreds, 3 moves up.

## What the current design forces
- Idempotency is per posting and its fingerprint is the title only
  (`../design/idempotency.md`). A batch needs a key per item or per batch.
- Per-item atomicity can use the transactions in `../design/transactions.md`.
- The draft cap (placeholder 20) must check count plus N, and trusted
  employers need a higher one (`../design/job-posting-storage.md`).
- The handler limits a body to 1 MiB and each request has a deadline. Errors
  need item paths, such as `items[3].title`.
- The Indexing API allows 200 publish and delete requests a day for the whole
  project, so bulk publish must not mean one call per posting (entry 31).
- Bulk is the easiest way to post many fakes. It needs verified or trusted
  status, which the code does not have yet. Duplicate detection is open.
- A set transition can be one `UPDATE ... WHERE id = ANY($1) AND status =
  expected`. The rows affected shows which items failed.
- "All or nothing" publishing (J6) cannot be one database transaction if
  credits live in another module. It would be decided at the order level and
  finished by retried, idempotent steps. This is our inference. See entry 29
  on module communication.

Open questions:
- What does the employer want most: less typing, or fewer clicks to publish?
- Expected N, and does it include agencies?
- Partial success or all or nothing, for create and for publish.
- Is there a non-browser client (ATS, scripts) at launch?
