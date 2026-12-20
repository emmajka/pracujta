# Spec: Register an employer

- Status: approved
- Scope: api/employers
- Backlog: entry 76
- Serves: roadmap "Employer account and verification" (first slice); J1 step 1
- Design: `design/employers.md` ("First slice", "Register an employer")

## Goal
A client registers an employer over HTTP and gets its public ID. Other modules
read one through the module's public face. `jobs` changes in entry 49.

## Out of scope
- Entries 49 (the posting side), 77 (members), 79 (rename), 2 (retry), 12.

## Done when
Step 1
- [x] The `validation` tests pass unchanged in `internal/shared/validation`
  and `jobs` imports it. A scratch import of `platform` there fails the lint.
Step 2
- [x] `TestNewEmployer_RejectsName` (table): given a missing or blank name,
  when built, then `required`. 201 runes: `too_long`. A line break, control or
  zero-width character: `invalid_characters`.
- [x] `TestRegisterEmployer_SavesEmployer`: given a valid name, then the repo
  gets a UUID, a public ID and the name, and the use case returns them.
- [x] `TestRegisterEmployer_RetriesTakenPublicID`: given two `ErrPublicIDTaken`,
  then the third try succeeds with three new IDs. After five, an error.
- [x] `TestRegisterEmployer_DoesNotSaveInvalidName`: given a blank name, when
  registered, then a validation error and no repo call.
- [x] `TestEmployerRepo_Create` (integration): the row exists, two equal names
  are accepted, and a taken public ID gives `ErrPublicIDTaken` by the name
  `employers_public_id_key`.
- [x] The doc comment of `platform/publicid` names both constraints and both
  retry loops. Re-read it and report what was checked.
Step 3
- [x] `TestHandler_RegisterEmployer_Returns201WithPublicIDAndName`: given a
  valid body, when posted, then 201 with `id` and `name`, never the UUID.
- [x] `TestHandler_RegisterEmployer_Returns422PerRule` (table): step 2 codes.
- [x] `TestHandler_RegisterEmployer_Returns400`: bad JSON, unknown field, empty.
- [x] `TestHandler_RegisterEmployer_MapsErrors`: given unavailable, deadline or
  other use case errors, then 503, 504 and 500.
- [x] `TestModule_RegisterEmployer_Returns201AndStoresEmployer` (integration):
  given the real handler and database, when posted: 201, one `employers` row.
- [x] `cmd/server` builds one pool and one `pg.NewDB` per module. Compose has
  `migrate-employers`. `README.md` "Add a module" and `api/CLAUDE.md` say so.
Step 4
- [x] `TestBridge_GetByPublicID_ReturnsEmployer` and `_GetByID_ReturnsEmployer`
  (integration): `ID`, `PublicID`, `Name`. Unknown: `ErrNotFound`.
- [x] The checks in `api/CLAUDE.md` pass (`make check`, integration tests).

## Steps
One commit each.
1. Move `domain/validation` to `internal/shared/validation`: imports, depguard
   (stdlib only), the rules in `api/CLAUDE.md` and the path in `categories.md`.
2. Domain, ports, use case, migration, repo, mocks, depguard.
3. The endpoint (own 422 writer), `NewHandlers`, wiring, compose, pool rule.
4. `employers.Bridge`: the public face. `NewHandlers` became `NewModule`.

## Notes
- Follows `jobs`. Public face: `Employer{ID, PublicID, Name}`, `ErrNotFound`.
