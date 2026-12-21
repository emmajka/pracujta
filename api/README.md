# Pracujta API

Backend of Pracujta, a job board for the Polish market. It starts with IT jobs
and is designed to add other fields later, such as chemistry or medicine.
Planned model: employers pay to post jobs, and candidates apply to them.

The product must:
- show pay information on every job (what Polish rules require is unverified,
  see backlog entry 21)
- work in Polish and English, and in more languages later
- treat candidate data (CVs) as personal data under GDPR
- issue VAT invoices to business customers

Status: early. The API can create a job posting as a draft
(`POST /api/v1/jobs`), read one back (`GET /api/v1/jobs/{id}`), submit it for
review (`POST /api/v1/jobs/{id}/submit`), approve it (`.../approve`) or send
it back with a reason (`.../reject`), and register an employer
(`POST /api/v1/employers`). The rest of the list above is planned.

The working rules and the code structure are in `CLAUDE.md`. Decisions are in
`../docs/decisions/`.

## Run locally
Run the commands from `api/`.

1. Start PostgreSQL and apply the migrations:
   ```bash
   docker compose up -d
   ```
2. Copy `.env.example` to `.env`. Set `DATABASE_URL` to the local database
   from `docker-compose.yml`:
   ```
   DATABASE_URL=postgres://pracujta:pracujta@127.0.0.1:5432/pracujta?sslmode=disable
   ```
3. Start the server. Stop it with Ctrl+C. The server does not read `.env`
   itself, so `make run` loads it into the environment first. To start it
   from an IDE, set the variables in the IDE's run configuration.
   ```bash
   make run
   ```

## Add a setting
Settings that differ per deploy, and all secrets, come from environment
variables. The rules are in `CLAUDE.md`.
1. Add a field to the config struct in `cmd/server/config.go`, with a
   `caarlos0/env` struct tag. A required one uses `required,notEmpty`. An
   optional one has an `envDefault`.
2. Add the variable to `.env.example` with a placeholder and a comment, like
   the others.
3. Pass the value from `cmd/server` to the module or platform package that
   needs it.

## Commands
Run them from `api/`.

| Command | What it does |
|---|---|
| `make build` | Builds the server into `api/server`. |
| `make run` | Loads `.env` and starts the server. |
| `make test` | Runs the unit tests with `-race` and `-shuffle=on`. |
| `make test-integration` | Runs all tests, including the integration tests, see Integration tests. |
| `make test-db-clean` | Removes the test database container and its data, see Integration tests. |
| `make vet` | Runs `go vet`, also over the integration tests. |
| `make lint` | Runs `golangci-lint`, also over the integration tests. |
| `make check` | Builds, vets, lints and runs the unit tests, in that order. |
| `make mocks` | Regenerates the mocks, see Mocks. |
| `make migration name=<name>` | Creates a migration, see Database migrations. |

## Integration tests
Tests of the database adapters run against a real PostgreSQL, per 0009. They
carry the build tag `integration`, so `go test ./...` and `make test` skip
them, and `make check` only compiles and lints them.
```bash
make test-integration
```
The target starts a disposable PostgreSQL from `docker-compose.yml` (profile
`test`, port 5433) and runs every test. Each test gets its own database,
cloned from a template with the migrations. Pick the version with
`PG_TEST_VERSION=18 make test-integration` (the default is 19). Remove the test
database, and any databases that a killed run left behind, with
`make test-db-clean`.

To use another server, such as a service container in CI, set
`TEST_DATABASE_URL` to a superuser URL. The target then does not start
Docker. If your editor greys out the test files, add the build tag
`integration` to its settings.

## Mocks
mockery generates mocks of the ports, per 0007. After you change a port,
regenerate them from `api/` and commit the result:
```bash
make mocks
```
`make mocks` first deletes the old generated files. If generation fails, for
example because a port does not compile, the mocks stay deleted. Fix the error
and run it again, or restore them with `git restore`.

## Database migrations
Each module owns its migrations: plain SQL files in
`internal/<module>/migrations/`, applied by goose. A module's applied versions
are stored in `public.goose_<module>_version`.

### Apply
`docker compose up -d` applies pending migrations once the database is
healthy. To apply later ones:
```bash
docker compose run --rm migrate-jobs
docker compose run --rm migrate-employers
```

### Add a migration
1. Create the file:
   ```bash
   make migration name=add_employer_name
   ```
   The name is lowercase snake_case. The target writes
   `internal/jobs/migrations/<number>_<name>.sql` with the next five-digit
   number (`00001`, `00002`, ...), containing only `-- +goose Up`. For another
   module, add `MODULE=<module>`.
2. Write the SQL under the `-- +goose Up` line. Do not add a Down block.
3. Apply it with the command above.
4. Commit the file.

### Check what is applied
```bash
docker compose run --rm migrate-jobs -table=goose_jobs_version status
```

### Reset the local database
This deletes all local data, including the migration history:
```bash
docker compose down -v
docker compose up -d
```

### Rules
The rules for writing migrations are in `CLAUDE.md`. Also good to know:
- Per 0015, migrations have no Down block, so `goose down` marks the
  migration as pending without undoing it. The next `up` then fails because
  the objects already exist.
- If two branches add the same number, goose stops with `duplicate version`.
  If a lower number is merged after a higher one was applied, goose stops
  with `missing migrations`. Renumber the unapplied file in both cases.
- Each migration runs in a transaction. A migration that must run outside
  one, such as `CREATE INDEX CONCURRENTLY`, needs `-- +goose NO TRANSACTION`.

## Add a module
Run the steps from `api/`. The rules for modules and layers are in
`CLAUDE.md` (per 0001 and 0019).
1. Create `internal/<module>/` for the module's public face, and its layers
   under `internal/<module>/internal/`: `domain`, `port/in`, `port/out`,
   `app/usecase`, `app/service` and `adapter`. A thin module may start as one
   `app` package.
2. Create `internal/<module>/migrations/`. Start its first migration with
   `CREATE SCHEMA <module>;`.
3. Copy the `migrate-jobs` service in `docker-compose.yml` as
   `migrate-<module>`. Change the migrations volume, and change the `-table`
   value to `goose_<module>_version`.
4. In `cmd/server`, give the module its own `pg.NewDB` on the one shared pool
   (built once with `pg.NewPool`), pass that to the module's `NewModule`, and
   register the handlers of the `Module` it returns in `routes.go` under a
   top-level path segment of its own.
5. Add the module's `port` package to `.mockery.yml`, like the `jobs` entry,
   and run `make mocks`.
6. In the depguard rules of `.golangci.yml`, add the module's `domain` to
   `layer-domain` and `layer-port`, its `port/in`, `port/out` and `domain` to
   `layer-usecase`, and its `app/` to the deny list of `layer-adapter`.
7. A package with database tests calls `pgtest.Run` from its `TestMain`, with
   the module's migrations directory, and another module's too when its
   tests read that module's tables.
8. Run `make check`.
