# Spec: Check the places of a draft

- Status: approved
- Scope: api/jobs
- Backlog: entry 47 (slice 4, and the lookup of slice 2)
- Serves: J1 step 1; epic requirement 1
- Design: `design/locations.md` ("The model", "Who checks what")

## Goal
The use case takes the locations of a draft and checks that each place exists
and fits its work model. They are not stored or accepted over HTTP yet.

## Out of scope
- Storing the rows and the request field: the next spec.
- Seed loader, members, names, other `locations` columns (entry 51).
- Contract types and seniority (entry 47).

## Done when
Step 1, lookup:
- [x] `TestLocationRepo_GetTypesByCodes_ReturnsTypesOfKnownCodes`: given two
      stored places, when asked for them and an unknown code, then only the
      two are returned with their types.
- [x] `TestLocationRepo_GetTypesByCodes_ReturnsErrorWhenContextEnds`: given a
      canceled context, when asked, then an error, not "unavailable".
- [x] `TestLocationRepo_GetTypesByCodes_ReturnsUnavailableWhenDatabaseIsDown`:
      given no database, when asked, then `errs.ErrUnavailable`.
- [x] `TestLocationRepo_SchemaRejectsUnknownType`: given a type outside the
      four, when inserted, then the database refuses the row.
Step 2, use case:
- [ ] `TestCreateJobPosting_SavesDraftWithEveryField` (extended): given
      known places, when created, then the saved draft keeps their order.
- [ ] `TestCreateJobPosting_RejectsUnknownLocationWithoutSaving`: given an
      unknown code, when created, then an error on `locations[0].code`.
- [ ] `TestCreateJobPosting_LooksUpLocationsOnce`: given a taken public ID,
      when created, then one lookup serves both attempts.
- [ ] `TestCreateJobPosting_ReturnsLookupErrorWithoutSaving`: given a failed
      lookup, when created, then its error and nothing is saved.
- [ ] `make check` and `make test-integration` pass, after each step.

## Steps
One commit each.
1. Migration `00002`: `jobs.locations` (`code`, `type`, `created_at`,
   `updated_at`). The port `out.LocationRepo` and its Postgres repo.
2. The command takes locations. The use case looks up their types and passes
   them to `NewDraft`. `jobs.NewHandlers` wires the repo.

## Notes
- Follow `JobPostingRepo` and its tests.
- No locations means no lookup. The lookup runs before the retry loop.
- The existing test setup gains the new mock.
- The use case comment says locations are checked and not stored.
- For the next spec (owner, 2026-12-16): one request entry per work option,
  as the fields design shows, and three commits: the posting repo on `pg.DB`,
  the rows saved in one transaction, then the HTTP field.
