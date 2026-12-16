# Spec: Store the locations of a draft

- Status: approved
- Scope: api/jobs
- Backlog: entry 47
- Serves: J1 step 1; epic requirements 1 and 20
- Design: `design/locations.md` ("The model", "Who checks what"),
  `design/job-posting-fields.md` ("Locations and remote areas"),
  `design/transactions.md` ("The design", "Insert conflicts")

## Goal
The create request takes locations, and a draft and its location rows are
saved together or not at all.

## Out of scope
- At least one site or remote area at submit (entry 16).
- Seeding `jobs.locations` (entry 51), so real codes stay unknown.
- Returning locations in the response, and idempotency (entries 2 and 60).

## Done when
- [x] `TestJobPostingRepo_Create_JoinsTransaction`: given `InTx` that fails
  after `Create`, then no posting is stored.
- [ ] `TestJobPostingLocationRepo_Create_StoresRows`: given office, hybrid
  and remote rows and `ł` in a street, then positions from 0, absent as NULL.
- [ ] `TestJobPostingLocationRepo_Create_Rejects`: given, inside `InTx`, a
  repeated option with no street, an unknown code, work model or hybrid
  period, then an error and no rows.
- [ ] `TestJobPostingLocationRepo_Create_StoresNothingWhenContextEnds`
- [ ] `TestJobPostingLocationRepo_Create_SendsNothingForAnEmptyList`: given
  a database that is down, then no error.
- [ ] `TestJobPostingLocationRepo_Create_ReturnsUnavailableWhenDatabaseIsDown`
- [ ] `TestCreateJobPosting_SavesLocationsInTheTransaction`: given locations,
  then both repos get the transaction's context.
- [ ] `TestCreateJobPosting_ReturnsLocationSaveError`: given a failed
  location save, then that error and no posting.
- [ ] `TestCreateJobPosting_RetriesInANewTransaction`: given a taken public
  ID, then each attempt has its own `InTx`.
- [ ] `TestHandler_CreateJobPosting_MapsLocationsToCommand`: given full,
  minimal and absent locations, then the matching command.
- [ ] `TestHandler_CreateJobPosting_RejectsInvalidBody`: new rows for an
  unknown field in a location or its attendance, then 400.
- [ ] `TestHandlers_CreateJobPosting_Returns201AndStoresLocations`: given
  seeded places, then 201 and the rows.
- [ ] `TestHandlers_CreateJobPosting_StoresNothingWhenALocationFails`: given
  a test constraint that refuses the second row, then 500 and no rows.
- [ ] The checks in the component's `CLAUDE.md` pass.

## Steps
One commit each.
1. `cmd/server` builds `pg.DB`, `NewHandlers` takes it, both repos use it.
2. Migration, `JobPostingLocationRepo`, and both writes in `InTx`.
3. The `locations` request field.

## Notes
- One repo per table (owner). The port is `out.JobPostingLocationRepo`.
- Always use `InTx` (owner). One `INSERT` per row: an empty list sends none.
- Existing use case tests gain a `TxProvider` mock and the new repo mock.
- At close, update the "not stored" and "not used yet" claims in the four
  designs, the epic, `docs/README.md` and `api/docs/testing.md`, and number
  the `design/locations.md` example from 0.
