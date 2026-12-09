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
| `make test` | Runs the tests with `-race` and `-shuffle=on`. |
| `make vet` | Runs `go vet`. |
| `make lint` | Runs `golangci-lint`. |
| `make check` | Builds, vets, lints and tests, in that order. |
| `make mocks` | Regenerates the mocks, see Mocks. |
| `make migration name=<name>` | Creates a migration, see Database migrations. |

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
