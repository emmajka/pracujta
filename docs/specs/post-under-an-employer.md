# Spec: Post under an employer

- Status: draft
- Scope: api/jobs
- Backlog: entry 49
- Serves: J1 step 1; epic requirement 1
- Design: `design/employers.md` ("How a posting refers to an employer")

## Goal
A posting holds an employer, not a typed company name. Create takes the
employer's public ID and the read returns `employer {id, name}`. Built after
`specs/register-an-employer.md` (entry 76).

## Out of scope
- Entries 77 (employer from the member), 78 ("on behalf of"), 71 (no rule).

## Done when
Step 1
- [ ] `TestNewDraft_RejectsEmployerID` (table): given a missing, blank,
  65-rune or control-character value, then `required`, `required`, `too_long`
  and `invalid_characters`. Given no employer found, `unknown_value`.
- [ ] `TestCreateJobPosting_StoresEmployerUUID`: given a reader that returns an
  employer, then the saved posting holds its UUID, and the reader got the ID.
- [ ] `TestCreateJobPosting_UnknownEmployer`: given `ErrEmployerNotFound`, then
  a 422 `unknown_value` and nothing saved. Any other reader error is returned.
- [ ] `TestCreateJobPosting_SkipsLookupForInvalidEmployerID`: then no reader
  call, so a control character never reaches the database.
- [ ] `TestCreateJobPosting_LooksUpEmployerOutsideTransaction`: a fake
  transaction provider fails the reader call made while a transaction is open.
- [ ] `TestEmployerReader_*` (adapter, unit): found, `ErrNotFound` mapped to
  the port's error, other errors wrapped.
- [ ] `TestJobPostingRepo_Create_StoresEmployerID` (integration): the row has
  `employer_id` and the table has no `company_name`.
- [ ] `TestCreateJobPosting_Returns422ForEmployerID` and
  `_Returns400ForCompanyName` (rest): the old field is unknown.
- [ ] `TestJobs_CreateWithEmployerOverHTTP` (integration): register, create,
  201. An unknown `employerId` gives 422.
Step 2
- [ ] `TestGetJobPosting_ReturnsEmployer`: given a stored posting, then the
  reader gets its UUID after the read transaction ended, and the posting
  holds `{PublicID, Name}`. A reader `ErrNotFound` gives an error (500).
- [ ] `TestGetJobPosting_Returns200WithEmployer` (rest): `employer {id, name}`
  with the public ID, no UUID and no `companyName` key.
- [ ] `TestJobs_ReadWithEmployerOverHTTP` (integration): create, read, then the
  name registered.
- [ ] Closing: the designs and the epic say what is built, `platform/publicid`
  is re-read (`jobs.job_postings` is touched), entry 49 moves to Done.
- [ ] The checks in `api/CLAUDE.md` pass (`make check`, integration tests).

## Steps
One commit each.
1. Create: `employerId` replaces `companyName` (domain, use case, port,
   adapter, request, migration edited in place per 0015, wiring).
2. Read: `employer {id, name}`, then the closing of the spec.

## Notes
- Tests naming `companyName` change: `job_posting_test`, the use case and rest
  `create_job_posting_test`, `get_job_posting_test`, the repo and `jobs`
  integration tests.
- Frontend: `companyName` removed, `employerId` added, new endpoint.
