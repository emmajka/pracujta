# Spec: Submit a posting

- Status: approved
- Scope: api/jobs
- Backlog: entry 71
- Serves: J1 step 2; epic requirements 1, 2 and 12
- Design: `design/job-posting-fields.md` ("Draft and submit"),
  `design/job-posting-api.md` ("Submit"), `design/job-posting-storage.md`

## Goal
`POST /api/v1/jobs/{id}/submit` moves a complete draft to `pending_review`
and writes one lifecycle log row, in one transaction. An incomplete draft
stays a draft and gets a 422 with a `{field, code: required}` for each
missing field.

## Out of scope
- Approve, reject, `rev` in the API and a log snapshot (73). Publish (74).
  Edit and `submitIssues` on the read (16). The actor and who may submit
  (12): the log has no actor column yet. Automatic approval (82).
- Known limits: no re-check of codes against the lists (84) or of the
  employer (79). A submitted posting cannot return to draft until reject (73).

## Done when
Step 1, domain
- [x] `TestJobPosting_ValidateForSubmit_Complete`: given the eight fields, then
  no issue, also with no pay, a hybrid site without days or only a remote row.
- [x] `..._Missing`: given only a title and an employer, then `required` for
  exactly the eight fields of the design table, as a set.
- [x] `..._OneMissing` (a table, a case per field): given a complete posting
  without that field, then only that field is reported.
- [x] `TestJobPosting_Submit` (a table): a complete draft becomes
  `pending_review`. An incomplete one stays a draft and returns the issues
  as a validation error. A pending one changes nothing and says it was
  already pending. Any other status gives `ErrInvalidTransition`.
Step 2, storage (edit 00001, new 00009 for the log)
- [x] `TestJobPostingRepo_Create_StoresPendingReview`,
  `..._RejectsUnknownStatus` and `..._StartsRevAtOne`: the `status` CHECK and
  `rev`.
- [x] `..._UpdateToPendingReview_*`: a draft moves, `updated_at` is set, `rev`
  stays and it returns true. A pending one returns false.
- [x] `..._GetByPublicIDForUpdate_WaitsForTheLock` and
  `..._GetByPublicID_ReturnsPendingReview`.
- [x] `TestJobPostingLogRepo_Create_*`: kind, statuses, `rev` and time stored,
  read back in order.
Step 3, use case
- [x] `TestSubmitJobPosting` (a table, repos mocked, `GetForUpdate` only in
  `InTx`): a complete draft gives pending and one log row. An incomplete one
  gives a validation error, no write. A pending one gives its status, no write.
  An invalid transition passes through. An unknown ID gives not found.
- [x] `..._Integration_*`: a failing log insert rolls the status back. Two
  submits at once, or a retry, give one log row. A draft with every field
  submits and another draft is left alone. A title-only one gets `required`
  for the eight fields. An unknown ID gives not found. Rows are read back.
Step 4, endpoint
- [ ] `TestSubmitJobPosting_Handler` (a table): 200 `{"status"}`, 404, 409
  `{"errors":[{"code":"invalid_status"}]}`, and 422 with `{errors: [{field,
  code}]}`, as for create. A request body is ignored. `invalid_status` is a
  `platform/httpresponse` helper, listed in `api/docs/http.md`. The 409 is
  tested with a mock: no stored status gives it before entry 82 or 73.
- [ ] The checks in `api/CLAUDE.md` pass: `make check`, `make test-integration`.

## Steps
One commit each, in the order above. Step 3 also adds `app/service` (0019):
`JobPostingReader` for get and submit, with `TestJobPostingReader_*`.

## Notes
- This spec is over the 60 lines of `specs/README.md` (owner, 2026-12-20).
- `ValidateForSubmit` is pure, has no status check, and reports only `required`.
  The target status is `pending_review` until entry 82.
- A refused submit is logged at info with the ID and status. No test checks it.
- One `InTx`: lock the row `FOR UPDATE`, load the child rows, check, update
  `WHERE status = 'draft'`, add the log row. The client sends no `rev`
  (owner). Submit sets `updated_at` and leaves `rev` alone.
- Log table `jobs.job_posting_log` (columns in the storage design),
  append-only, no snapshot (owner). A later edit must lock the same row (16).
