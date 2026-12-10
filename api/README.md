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
(`POST /api/v1/jobs`). The rest of the list above is planned.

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
   itself, so `make run` loads it into the environment first.
   ```bash
   make run
   ```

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

### Add migrations for a new module
1. Create `internal/<module>/migrations/`. Start its first migration with
   `CREATE SCHEMA <module>;`.
2. Copy the `migrate-jobs` service in `docker-compose.yml` as
   `migrate-<module>`. Change the migrations volume, and change the `-table`
   value to `goose_<module>_version`.

### Rules
- Never run `goose down`. Migrations have no Down block, so goose marks the
  migration as pending without undoing it. The next `up` then fails because
  the objects already exist.
- Never edit or renumber a migration that has been applied. Write a new one.
- A migration must work with the previous app version, because old and new
  code run side by side during a rollout. Drop old columns in a later release.
- If two branches add the same number, goose stops with `duplicate version`.
  If a lower number is merged after a higher one was applied, goose stops
  with `missing migrations`. Renumber the unapplied file in both cases.
- Each migration runs in a transaction. A migration that must run outside
  one, such as `CREATE INDEX CONCURRENTLY`, needs `-- +goose NO TRANSACTION`.
