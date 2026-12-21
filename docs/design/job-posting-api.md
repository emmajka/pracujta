# Job posting API

- Status: in progress
- Scope: api
- Date: 2026-12-12

How a posting moves through the HTTP API: create, edit, submit and the later
transitions. Part of the epic `../epics/job-posting-lifecycle.md`. Only create
and the read exist, and create stores a title, employer, description, how to
apply, work time, seniority, locations, contract options with pay, skills and
one category. Each item is marked `owner` (decided by the owner), `proposed` (a
recommendation, not confirmed) or `open`.

## Endpoints
All paths belong to the `jobs` module's segment (`api/CLAUDE.md`).

| Action | Request | Result |
|--------|---------|--------|
| Create a draft | `POST /api/v1/jobs` (built) | 201 with `id` (the public ID), `title` and `status`. Only the title and `employerId` are required. No `submitIssues` (owner, 2026-12-20). |
| Read a posting | `GET /api/v1/jobs/{id}` (built) | 200 with the posting in any status: the create request's fields plus `id` and `status`, with `employerId` read back as `employer {id, name}`. 404 for an unknown ID. See "First visible slice". |
| Edit a draft | open | A `PUT` that replaces the draft content fits RFC 9110. It needs authentication (backlog entry 16). |
| Submit | `POST /api/v1/jobs/{id}/submit` (built) | No body. 200 with the new status: `pending_review` until trust levels exist (entry 82). 404, 409 `invalid_status` and 422 with the missing fields. See "Submit". |
| Approve, reject | `POST /api/v1/jobs/{id}/approve` and `/reject` (proposed, entry 73) | 200 with the new status. |
| Publish | `POST /api/v1/jobs/{id}/publish` (proposed, entry 74) | Takes a `duration` code. 200 with the status `published`. |
| Later steps | `POST /api/v1/jobs/{id}/<verb>` (proposed) | Withdraw and close, each its own use case. The use case checks the caller's role (epic requirement 13). An admin module is undecided (backlog entry 29). |

## Create and edit
- Create makes a draft. Only the title and the employer are required. Every
  other field is optional and is checked when present. A field that is
  required at submit is reported at submit, not at create (epic requirement 1,
  `job-posting-fields.md`). (owner)
- The create request takes `title`, `employerId`, `description`, `apply`
  (`type`, `value`), `workTime`, `seniority`, `locations`, `contractOptions`,
  `skills` and `categories` (`job-posting-fields.md`).
  The names match the field paths in validation errors, such as `apply.type`.
  (owner)
- Neither create nor the read returns `submitIssues`. The 422 of submit tells
  the form what is missing, so the form needs no extra read. A later screen
  that opens a saved draft may add `submitIssues` to the read, from the same
  domain method that submit uses (backlog entry 16). (owner, 2026-12-20)
- The shape of the edit request is open, and so is the full response. In
  the create request, `null` means the same as leaving a field out. The edit
  request must decide whether `null` clears a field. (open)

## Submit
All of it is owner, 2026-12-20 (backlog entry 71).
- `POST /api/v1/jobs/{id}/submit` with no body. `{id}` is the public ID from
  the create response (per 0005).
- 200 with the new status. The target status is `pending_review` until entry
  82, which may let a trusted employer's posting go to `approved`. Checkout
  stays a separate call. A posting that is already `pending_review` also gets
  200 with its current status and no new log row, so a retry is safe.
- 404 for an unknown ID. 409 for any other status, with the body
  `{"errors":[{"code":"invalid_status"}]}` (per 0018). Frontend impact: a new
  answer that means the posting's status cannot be submitted, so the form
  must not retry. Only a mock tests it: it cannot occur until another
  status is stored (entries 73 and 82).
- 422 with `{errors: [{field, code}]}`, as create does, for each missing
  field, with the code `required` at the field's own path. The draft stays
  as saved. The fields are in `job-posting-fields.md` ("Draft and submit").
- A refused submit (409) is logged at info with the ID and the status.
- The client sends no `rev`. The use case locks the row, checks the content
  it read, and moves the status only from `draft`, in one transaction. How an
  admin names a revision, and 409 against 412, are decided with approval
  (entry 73, "Approval bound to a revision" in `job-posting-storage.md`).

## Why POST for submit (proposed)
- RFC 9110, section 9.3.3: POST asks the target resource to process the
  representation "according to the resource's own specific semantics".
  Creating a resource is one use among several, and the server sends 201 when
  it did create one. Submit appends a lifecycle log entry
  (`job-posting-storage.md`) but names no new resource, so it answers 200.
- Section 9.3.4: PUT creates or replaces the state of the target with the
  state in the request. A `PUT` of a status would suggest that the client may
  set any status. The server allows only certain transitions, each with its
  own rules, log entry and role.
- Section 9.2.2 defines PUT as idempotent, so clients may retry it
  automatically. Submit gets the same retry safety from the 200 rule above. It
  is idempotent by design, not by method.
- Google's AIP-136 treats an action that the standard methods do not fit as a
  custom method, and says its HTTP method must be GET or POST.
- Sources: https://www.rfc-editor.org/rfc/rfc9110.html and
  https://google.aip.dev/136, read on 2026-12-11.

## Save draft, and save and submit (owner)
- "Save draft" is create or edit. "Save and submit" is the same save followed
  by submit: two client calls and no combined endpoint.
- If the draft is incomplete, the save stays and submit answers 422 with the
  missing fields. The employer keeps what they typed and sees what is missing.
  The frontend shows that list and does not read the posting again. A 422 on
  create means nothing was saved, and a 422 on submit means it was saved but
  not submitted, so the form must tell the two calls apart. (owner,
  2026-12-20)
- The frontend also checks simple rules locally, for instant feedback.
- Not chosen: one request that checks completeness first and writes nothing
  when it fails. It needs a combined use case and one write over several
  tables (transactions), and it loses unsaved typing when it fails.

## Validation (owner)
- The backend validates in Go and is authoritative. The frontend has its own
  checks in JavaScript, for convenience only. The server's 422 wins. Nothing
  is shared between the two sides.
- Errors are `{field, code}`. A field inside a list is written like
  `contractOptions[0].pay.min`.
- A change to a job posting validation rule or limit names the frontend
  impact in the report (`api/CLAUDE.md`).

## Where atomicity is needed
- Not between save and submit. They are two calls, the ID comes from the
  first, and a refused submit is no reason to undo the save.
- Inside create: the posting, its location rows and its contract option rows
  commit together, so a posting never exists without its pay. Its skill rows
  and its category row commit with them.
- Inside submit: the posting row is locked, so the content cannot change
  between the check and the transition, and the status change and its log row
  commit together (`job-posting-storage.md`, `transactions.md`).
- Concurrent edits are handled by the `rev` check, and retries by the
  idempotent submit and the idempotency key (backlog entry 2), not by
  transactions.

## First visible slice (owner, 2026-12-18)
The first postings should be visible in a UI. The steps, each its own spec:
read a posting in any status (entry 72), submit with its rules, the status
set, `rev` and the lifecycle log (entry 71), approve and reject (entry 73),
and publish at price 0 (entry 74).
- Guard: localhost only. The server binds to 127.0.0.1 by default, and create,
  read, submit, approve and publish are open to any local caller. There is no
  actor, so the use case cannot check the admin role yet (epic requirement
  13). Before any deploy that opens `HTTP_HOST`, sign-in must guard them
  (entry 12). A public ID is not a secret (`platform/publicid`), so it is
  never the guard.
- Each transition is one statement that checks the expected status and
  revision, and writes its lifecycle log row in the same transaction. Submit
  always leads to `pending_review` until trust levels exist. Automatic
  approval, withdraw, close, expire and renew come later.
- Publish takes a `duration` from a code list (7, 14, 30 or 60 days, as in
  the epic's catalog) and spends nothing. Later the same call spends a
  credit. Publish does not touch search: the reconciliation job fills the
  index (backlog entries 27 and 40).
- Public pages for candidates wait for the search service (entry 44). The
  public detail page gets a path other than `GET /jobs/{id}`.
- The read body has the create request's names and nesting, plus `id` and
  `status`, and `employer: {id, name}` in place of `employerId`: the public ID
  and the current name. Every key is always present: an unset value is `null`
  and an empty list is `[]`. It carries codes, never labels, and money as a
  string with two decimals, such as `"20000.50"`. A hybrid site with no days has
  `hybridAttendance: null`, which means "to be agreed". Create keeps its
  short response. (owner)

## Open questions
1. The response shape of edit. Create keeps its short response (owner,
   2026-12-18).
2. How `rev` is exposed, and 409 or 412. Submit does not need it, so it
   waits for approval (backlog entry 73).
3. The edit endpoint (backlog entry 16).
4. The draft cap, and what happens above it (epic question 16).
5. The idempotency key of create (backlog entries 2 and 15).
6. Authentication, to know the caller (backlog entry 12).
7. The path of the public detail page, since `GET /jobs/{id}` shows any
   status.

## Related
`../epics/job-posting-lifecycle.md`, `job-posting-fields.md`,
`job-posting-storage.md`, backlog entries 2, 12, 15, 16, 27, 29, 47, 71 to
74 and 82.
