# Spec: Approve and reject a submitted posting

- Status: draft
- Scope: api/jobs
- Backlog: entry 73
- Serves: J1 step 3; epic requirements 12 and 16
- Design: `design/job-posting-api.md` ("Approve and reject")

## Goal
A pending posting is approved or rejected with the revision the admin read.
Reject returns it to draft with a reason the read shows. A table of moves
says which status each may leave.

## Out of scope
- Sign-in (12), publish (74), auto-approval (82), snapshot (86), queue (87).

## Done when
- [x] `TestTransitionOf`: given each move, when checked from every status,
  then only its sources pass, with target and kind; an unknown move panics.
- [x] `TestJobPosting_Approve`: given pending at rev 1, when Approve(1), then
  no error; given draft or approved, ErrInvalidTransition; rev 2, ErrStale.
- [x] `TestJobPosting_Reject`: given pending at rev 1, when Reject(1, text),
  then the cleaned text; given an empty, a 1001-rune and a direction-control
  reason, then required, too_long, invalid_characters at `reason`.
- [x] `TestJobPostingRepo_UpdateStatus`: given a row at `from`, when
  UpdateStatus, then true and updated_at set; given another status, false.
- [x] `TestJobPostingLogRepo`: given kind rejected, when Create with a reason,
  then it is stored, and none is refused by the `CHECK`; given two rows,
  GetLatest returns the newer, and nil for none.
- [x] `TestGetJobPosting_ReturnsRejectionWhenLatestRowIsARejection`: given
  a latest rejected row, Get returns rev and rejection; any other row, nil.
- [x] `TestApproveJobPosting` and `TestRejectJobPosting`: given each case
  above, when the use case runs, then the status and log row are stored, or
  nothing on an error.
- [x] `TestApproveJobPosting_Integration_TwoAtOnceOneSucceeds`: given two
  approves at once, then one succeeds, one invalid_status, one log row.
- [x] `TestRejectJobPosting_Integration_ApprovesAfterAResubmit`: given a
  rejected posting, when submitted and approved, then approved, rejection nil.
- [ ] `TestApproveJobPosting_Handler` and `TestRejectJobPosting_Handler`:
  given each case, when POST, then 200, 404, 422 (`rev`, `reason`), 409
  `invalid_status`, 409 `stale_revision` or 400 for a bad body.
- [ ] The checks in `api/CLAUDE.md` pass.

## Steps
One commit each.
1. The table of moves (submit, approve, reject: sources, target, log kind),
   status `approved`, log kinds. Submit uses it; its tests stay as they are.
2. Domain: `Rev`, `ErrStaleRevision`, `Approve` and `Reject`.
3. Storage: migrations in place (status and kind `CHECK`, `reason`), `rev`
   in the read, `UpdateStatus` for `UpdateToPendingReview`, `GetLatest`.
4. The read: `rev` and `rejection` in the use case and the response.
5. Approve and reject use cases; submit's takes target and kind from the table.
6. The endpoints, `routes.go`, `api/docs/http.md`, `api/README.md`.

## Notes
- Follow `submit_job_posting.go`: `InTx`, `GetByPublicIDForUpdate`, no lists.
- A domain method keeps its own rules (fields, `rev`, reason) and asks the
  table only for the status. Publish adds rows (entry 74).
- 422 before 409; 409 status first, then revision. Reason: 1000 runes, line
  breaks allowed, `validation.OptionalText`. Reset databases after step 3.
