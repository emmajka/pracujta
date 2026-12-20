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
  (12): the log column stays empty. Automatic approval (82).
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
- [ ] `TestMigration_Status`: the `status` CHECK accepts `pending_review`,
  refuses an unknown value, and `rev` starts at 1.
- [ ] `TestJobPostingRepo_MarkSubmitted`: given a draft, the status changes,
  `updated_at` is set, `rev` stays and it returns true. Given a pending
  posting, it returns false.
- [ ] `..._GetForUpdate`: a second transaction waits. `..._GetByPublicID`: a
  pending posting reads back as `pending_review`.
- [ ] `TestJobPostingLogRepo_Add`: stores kind, from and to status, `rev` and
  the time, with an empty actor, read back in order. No update or delete.
Step 3, use case
- [ ] `TestSubmitJobPosting` (a table, repos mocked): a complete draft gives
  pending and one log row. An incomplete one gives a validation error and no
  write. A pending one gives its status and no write. An invalid transition
  passes through. An unknown ID gives not found. Decide here (owner): a typed
  transition error with from and to, and where its refusal is logged.
- [ ] `..._Integration`: a failing log insert rolls the status back. Two
  submits at once both succeed, with one log row.
- [ ] `..._CreateThenSubmit`: a draft created with every field through the
  create use case submits to pending. One with only a title and an employer
  gets `required` for the eight fields. Both run on rows read back.
Step 4, endpoint
- [ ] `TestSubmitJobPosting_Handler` (a table): 200 `{"status"}`, 404, 409
  `{"errors":[{"code":"invalid_status"}]}`, and 422 with `{errors: [{field,
  code}]}`, as for create. A request body is ignored. `invalid_status` is a
  `platform/httpresponse` helper, listed in `api/docs/http.md`.
- [ ] The checks in `api/CLAUDE.md` pass: `make check`, `make test-integration`.

## Steps
One commit each, in the order above. Step 3 also extracts the loader of
`GetJobPosting` that submit shares, with its tests green and no new behavior.

## Notes
- This spec is over the 60 lines of `specs/README.md` (owner, 2026-12-20).
- `ValidateForSubmit` is pure, has no status check, and reports only `required`.
  The target status is `pending_review` until entry 82.
- One `InTx`: lock the row `FOR UPDATE`, load the child rows, check, update
  `WHERE status = 'draft'`, add the log row. The client sends no `rev`
  (owner). Submit sets `updated_at` and leaves `rev` alone.
- Log table `jobs.job_posting_log` (columns in the storage design),
  append-only, no snapshot (owner). A later edit must lock the same row (16).
