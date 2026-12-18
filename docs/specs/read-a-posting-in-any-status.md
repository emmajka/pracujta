# Spec: Read a posting in any status

- Status: approved
- Scope: api/jobs
- Backlog: entry 72
- Serves: J1 steps 1 to 3 (open a saved posting); epic requirements 1, 13
- Design: `design/job-posting-api.md` ("First visible slice")

## Goal
`GET /api/v1/jobs/{id}` returns a saved posting with every field that create
stores, in any status. `{id}` is the public ID, and an unknown one is 404.
Create keeps its short response.

## Out of scope
- Sign-in, the actor and the role check: entry 12. The route is open on
  localhost, the default bind, and gets no other guard here.
- Edit and list: entry 16. Public pages: entry 44. `rev` and `submitIssues`
  in the body: entry 71.

## Done when
- [x] `TestJobPostingRepo_GetByPublicID_ReturnsStoredFields`: given a posting
  with every scalar field, when read by public ID, then all come back.
- [x] `..._ReturnsZeroValuesForNulls`: given a title-only posting, then the
  optional fields are zero values. `..._ReturnsNotFoundForUnknownID`: given no
  such ID, then `domain.ErrJobPostingNotFound`.
- [x] `GetByJobPostingID_ReturnsRowsInPositionOrder` of the location, contract
  option, skill and category repos: given rows stored (street, hybrid range,
  pay or none), then the same order and values; given none, then none.
- [x] `TestFormatMinorUnits`: 2000050 gives "20000.50" and 5 gives "0.05".
- [x] `TestGetJobPosting_ReturnsPostingWithChildRows`: given the repos return
  a posting and rows, then the posting carries all of them.
- [x] `TestGetJobPosting_NotFoundSkipsChildRows`: given an unknown ID, then
  not found, and no child repo is called. A failing child repo gives its error.
- [ ] `TestHandler_GetJobPosting_Returns200WithEveryField` and `..._WithNulls`:
  given a full posting, then codes and two-decimal money strings; given a
  title-only one, then every key is present, unset ones `null`, lists `[]`.
- [ ] `..._Returns404ForUnknownID` and `..._MapsErrorsToStatus`: 503, 504 and
  500, and a canceled request writes nothing.
- [ ] `TestHandlers_GetJobPosting_ReturnsWhatCreateStored`: given a create
  with every field, when read, then the body equals the request.
- [ ] The checks in `api/CLAUDE.md` pass: `make check`, `make test-integration`.

## Steps
One commit each.
1. `domain.ErrJobPostingNotFound`, ports and Postgres read methods for the
   posting and its four child tables, with mocks and integration tests.
2. Money formatting in `pay`, the inbound port and the use case.
3. The response type, the handler, `jobs.Handlers.GetJobPosting` and the route
   in `cmd/server/routes.go`.
   Closing: update the docs, entry 72 to Done, delete this spec.

## Notes
- Five queries: the posting by public ID, then one per child table by the
  internal ID, `ORDER BY position`. Consistent now: create commits all rows at
  once and no edit exists. Repos fill domain types directly (rows were
  validated at write).
- No format check on the ID (`platform/publicid`: the format may change).
- `routes()` has no test (entry 17): check the route by hand.
- Frontend impact: a new GET; every key always present; money is a two-decimal
  string; places, skills, categories are codes only (51, 64, 68); create same.
