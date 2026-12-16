# Spec: Store the scalar fields

- Status: approved
- Scope: api/jobs
- Backlog: entry 47 (slice 1, step 3)
- Serves: J1 step 1; epic requirement 1
- Design: `design/job-posting-fields.md` ("Fields the employer enters",
  "Checked by the domain", "Implementation notes");
  `design/job-posting-api.md` ("Create and edit")

## Goal
A create request may carry the company name, the description, how to apply
and the work time. The domain checks them as it does today, and they are
stored. An absent or blank field is stored as NULL. The response does not
change.

## Out of scope
- Work models and hybrid attendance: slice 4 replaces them (entry 47).
- Reading a posting back, and `submitIssues` in the response.
- Text lengths in the database: the domain checks them (entry 5).

## Done when
Step 1, storage:
- [x] `TestJobPostingRepo_Create_StoresScalarFields`: given a draft with
      all four fields, when created, then the row holds them as sent.
- [x] `TestJobPostingRepo_Create_StoresAbsentFieldsAsNull`: given a draft
      with the title only, when created, then the five columns are NULL.
- [x] `TestJobPostingRepo_Create_RejectsUnknownCodes`: given a work time
      or an apply type outside the code set, when created, then the
      database refuses the row.
Step 2, API:
- [ ] `TestHandler_CreateJobPosting_MapsScalarFieldsToCommand`: given the
      four fields in the JSON body, when posted, then the command carries
      them, and a field left out is nil.
- [ ] `TestHandlers_CreateJobPosting_Returns201AndStoresScalarFields`:
      given a request with the four fields, when posted, then 201 and the
      row holds them.
- [ ] `make check` and `make test-integration` pass.

## Steps
One commit each.
1. Add the nullable columns `company_name`, `description`, `apply_type`,
   `apply_value` and `work_time` to `00001_create_job_postings.sql` in
   place (per 0015), with CHECKs on the values of `work_time` and
   `apply_type`. The repo writes them, and an empty value as NULL.
2. The request fields `companyName`, `description`, `apply` (`type`,
   `value`) and `workTime`, mapped to the command. The use case comment
   "saves only the title for now" is updated.

## Notes
- The JSON names follow the domain's field errors (`apply.type`).
- Apply is two columns. No CHECK ties them together: the application
  validates that (owner, 2026-12-16).
- Edited in place (per 0015): reset the local database and run
  `make test-db-clean` after it.
- Follow the existing repo, handler and module tests; names per
  `api/docs/testing.md`.
- Closing: "Checked by the domain" says the API passes only the title.
  It is updated, and entry 47 marks step 3 done.
