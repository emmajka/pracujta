# Spec: Register an employer

- Status: draft
- Scope: api/employers
- Backlog: entry 76
- Serves: roadmap "Employer account and verification" (first slice); J1 step 1
- Design: `design/employers.md` ("First slice", "Register an employer")

## Goal
A client can register an employer over HTTP and gets its public ID. Other
modules can read an employer by public ID or UUID through the module's public
face. `jobs` does not change here (entry 49).

## Out of scope
- Entries 49 (the posting side), 77 (members), 79 (rename), 2 (retry), 12.

## Done when
Step 1
- [ ] The `validation` tests pass unchanged in `internal/shared/validation`
  and `jobs` imports it. A scratch import of `platform` there fails the lint.
Step 2
- [ ] `TestNewEmployer_RejectsName`: given a missing, blank, 201-rune,
  multi-line, control-character or invisible-character name, then its code.
- [ ] `TestRegisterEmployer_SavesEmployer`: given a valid name, then the repo
  gets a UUID, a public ID and the name, and the use case returns them.
- [ ] `TestRegisterEmployer_RetriesTakenPublicID`: given two `ErrPublicIDTaken`,
  then the third try succeeds with three new IDs. After five, an error.
- [ ] `TestRegisterEmployer_DoesNotSaveInvalidName`: then a validation error.
- [ ] `TestEmployerRepo_Create` (integration): the row exists, two equal names
  are accepted, and a taken public ID gives `ErrPublicIDTaken` by the name
  `employers_public_id_key`.
- [ ] The doc comment of `platform/publicid` names both constraints and both
  retry loops. Re-read it and report what was checked.
Step 3
- [ ] `TestRegisterEmployer_Returns201`: then `id` and `name`, never the UUID.
- [ ] `TestRegisterEmployer_Returns422PerRule` (table): the codes of step 2.
- [ ] `TestRegisterEmployer_Returns400`: bad JSON, an unknown field, an empty
  body. A body over the limit gives 413.
- [ ] `TestRegisterEmployer_MapsErrors`: 503, 504 and 500 as for create.
- [ ] `TestEmployers_RegisterOverHTTP` (integration): the real handler and
  database give 201 and one row in `employers.employers`.
- [ ] `cmd/server` builds one pool and one `pg.NewDB` per module. Compose has
  `migrate-employers`. `README.md` "Add a module" and `api/CLAUDE.md` say so.
Step 4
- [ ] `TestReader_GetByPublicID` and `_GetByID` (integration): given a
  registered employer, then `ID`, `PublicID` and `Name`. Unknown: `ErrNotFound`.
- [ ] The checks in `api/CLAUDE.md` pass (`make check`, integration tests).

## Steps
One commit each.
1. Move `domain/validation` to `internal/shared/validation`: imports, depguard
   (stdlib only), `api/CLAUDE.md` (layer, shared-code and subpackage rules),
   `design/categories.md`.
2. Domain, ports, register use case, migration, repo, mocks, depguard rules.
3. The endpoint, `employers.NewHandlers`, wiring, compose and the pool rule.
4. `employers.NewReader`: the public face for other modules.

## Notes
- Layers and names follow `jobs`. The 422 type and writer are small copies.
- Public face: `Employer{ID, PublicID, Name string}` and `ErrNotFound`.
