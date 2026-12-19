# Spec: Post under an employer

- Status: approved
- Scope: api/jobs
- Backlog: entry 49
- Serves: J1 step 1; epic requirement 1
- Design: `design/employers.md` ("How a posting refers to an employer")

## Goal
A posting holds an employer, not a typed company name. Create takes the
employer's public ID, and the read returns `employer {id, name}`. Built after
`specs/register-an-employer.md` (entry 76).

## Out of scope
- Entries 77 (employer from the member), 78 ("on behalf of"), 71 (no rule).

## Done when
Step 1
- [ ] `TestNewDraft_RejectsEmployerID` (table): given a missing or blank value,
  when built, then `required`. 65 runes: `too_long`. A line break or control
  character: `invalid_characters`. No employer found: `unknown_value`.
- [ ] `TestCreateJobPosting_StoresEmployerUUID`: given a reader that finds the
  employer, when created, then the posting holds its UUID and the reader got
  the trimmed public ID.
- [ ] `TestCreateJobPosting_UnknownEmployer`: given `ErrEmployerNotFound`, when
  created, then 422 `unknown_value`, nothing saved. Other reader errors return.
- [ ] `TestCreateJobPosting_SkipsLookupForInvalidEmployerID`: given a control
  character in `employerId`, when created, then 422 and no reader call.
- [ ] `TestCreateJobPosting_LooksUpEmployerOutsideTransaction`: given a fake
  transaction provider that fails a reader call made inside a transaction,
  when created, then it passes.
- [ ] `TestEmployerReader_*` (adapter, unit): given found, `ErrNotFound` or
  another error from `employers`, then the employer, the port's error, a wrap.
- [ ] `TestJobPostingRepo_Create_StoresEmployerID` (integration): given a
  draft, when saved, then the row has `employer_id` and no `company_name`.
- [ ] `TestCreateJobPosting_Returns422ForEmployerID` and
  `_Returns400ForCompanyName` (rest): the old field is unknown.
- [ ] `TestJobs_CreateWithEmployerOverHTTP` (integration; `pgtest.Run` takes
  both migration dirs): given an employer, a draft gives 201, unknown gives 422.
Step 2
- [ ] `TestGetJobPosting_ReturnsEmployer`: given a stored posting, when read,
  then the reader gets its UUID after the transaction ended, and the posting
  holds `{PublicID, Name}`. A reader `ErrNotFound` gives an error (500).
- [ ] `TestGetJobPosting_Returns200WithEmployer` (rest): `employer {id, name}`
  with the public ID, no UUID and no `companyName` key.
- [ ] `TestJobs_ReadWithEmployerOverHTTP` (integration): given a created
  draft, when read, then the registered name.
- [ ] Closing: the designs and the epic say what is built, `platform/publicid`
  is re-read (`jobs.job_postings` is touched), entry 49 moves to Done.
- [ ] The checks in `api/CLAUDE.md` pass (`make check`, integration tests).

## Steps
One commit each.
1. Create: `employerId` replaces `companyName` (domain, use case, port,
   adapter, request, migration edited in place per 0015, `pgtest`, wiring).
2. Read: `employer {id, name}`, then the closing of the spec.

## Notes
- A domain function checks `employerId` (like `skill.Codes`), before the lookup
  and in `NewDraft`. Tests naming `companyName` change (`jobs` and repo tests).
