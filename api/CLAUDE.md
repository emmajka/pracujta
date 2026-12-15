# api: Go backend

<!-- Keep this file to short rules that must hold every time. Guides with
detail go in docs/. See "Where does it go" in ../docs/README.md. -->

Modular monolith. Every module must stay extractable into its own service.
Stack: Go (version in `go.mod`), `net/http` with chi, PostgreSQL through pgx
(no ORM), goose for migrations (see `README.md`).

## Module rules (per 0001)
- A module exposes a small public interface.
- Never import another module's internals, and never read or write another
  module's tables.
- Each module owns its tables and migrations, in its own Postgres schema.
- Cross-module effects go through interfaces or events.

## Structure (per 0003)
- Group code by module first. A module has three layers: `domain`
  (entities and rules, no I/O), `app` and `adapter`.
- `app` has three packages: `usecase` (use case implementations), `port/in`
  (inbound ports: interfaces the use cases implement) and `port/out`
  (outbound ports: interfaces the use cases need).
- Adapters either implement an outbound port (database, email, another
  module) or call an inbound port (HTTP). An adapter never imports `usecase`.
- Dependencies point inward: `domain` imports nothing, ports import
  `domain`, `usecase` imports ports and `domain`, adapters import ports,
  `domain` and `platform`.
- A port needed by several use cases is defined once. Do not add a port
  before it is needed.
- Errors live in `domain` by default. Driven adapters translate outside
  errors (such as a database's "no rows") into domain errors, and driving
  adapters map domain errors to responses. An error that exists only for a
  port's contract may live in that port's package. This should be rare.
- One exception to the rule above: `errs.ErrUnavailable`, in `platform/errs`,
  says a dependency could not be reached. It is technical and cross-cutting,
  so every module shares it. A driven adapter or platform helper returns
  `errs.Unavailable(reason, err)` only when the connection failed and so
  nothing was changed. A call that timed out after the request was sent may
  have changed something and never carries it. The handler checks it with
  `errors.Is`.
- `errs.Unavailable` prints only the reason, so the reason must be safe to
  log: no user, database name, password, URL or token. The cause stays in the
  chain for `errors.Is`, `errors.As` and a debugger, and is never printed.
  Any other failure stays a plain wrapped error. The repo does not log. A repo
  passes every database error through `pg.WrapError`, which marks a failed
  connection as unavailable.
- `platform/errs` is only for technical errors that two or more modules
  share, one file per error. A module's own business errors stay in its
  `domain`.
- `cmd/server` builds each database pool with `pg.NewPool` and passes it to
  the module's public face. A module never builds infrastructure itself. A
  second module that needs its own pool gets its own, built the same way.
- A use case that needs several writes to succeed or fail together runs them
  in `out.TxProvider.InTx` (per 0010). Repos take part when they get their
  connection from `pg.DB.Executor(ctx)` and are called with the `ctx`
  that the callback gets. A nested `InTx` fails with `pg.ErrNestedTx`.
- Nothing uses a transaction yet: repos use the pool directly. The design is
  in `docs/design/transactions.md`.
- SQL statements carry as little logic as possible (owner): no `NULLIF`,
  `CASE` or similar. The application decides what to store, `NULL` included.
- Thin modules may stay flat (a single `app` package) and split into the
  structure above when their logic grows.
- Adapters are grouped by direction. Driving adapters (such as `rest`)
  live in `adapter/in` and call inbound ports. Driven adapters (such as
  `postgres` or `email`) live in `adapter/out` and implement outbound
  ports. One package per technology and direction. Never name a package
  `http`, because it clashes with `net/http`.
- Inbound port interfaces end with `UseCase`, such as
  `CreateJobPostingUseCase`, in a file ending `_usecase.go`. Their
  implementations in `usecase` do not repeat the suffix. Outbound ports are
  named for what they do. Storage ports end with `Repo`.
- A module keeps its layers under its own `internal/` folder. The package
  above it is the module's public face. The compiler then blocks imports of
  one module's layers by another module.
- A module owns its handlers. `cmd/server` owns the paths: it creates the
  router, registers each handler under its method and path, and wires the
  modules together.
- depguard in `.golangci.yml` checks the layer rules above in non-test
  files. A new module adds its paths to the `layer-` rules there.

## HTTP (per 0004)
- Route with chi v5. Handlers are plain `http.Handler`s.
- A module's public face returns its handlers as a struct of
  `http.HandlerFunc` fields. chi stays out of its public API. A handler
  reads path parameters with `r.PathValue`, and its doc comment names them,
  because the path is defined in `cmd/server`.
- `cmd/server` creates the router in `routes.go`, registers each handler
  under its method and path, and starts the server. All paths start with
  `/api/v1`.
- Each top-level path segment belongs to exactly one module's handlers, so a
  module can later move to its own service behind a path-based route. Never
  register one module's handler under another module's segment. Use query
  parameters instead, such as `GET /jobs?companyId=...`.
- Handlers contain only handler logic. Middleware that applies to a single
  endpoint lives in `platform/httpserver/middleware` and is applied in
  `cmd/server` when the route is registered, such as `api.With(...)`.
- A handler only decodes the request, calls an inbound port, and maps the
  result or error to a response. No business logic.
- Request and response types live in the HTTP adapter, never the domain
  types.
- Validation rules live in `domain`. The HTTP layer only decodes and maps.
- When a job posting validation rule or limit changes, name the frontend
  impact in the report.
- Malformed requests return 400, a body over the limit 413, and a broken
  domain rule 422 with a list of `{field, code}`. `errs.ErrUnavailable` returns
  503, because nothing was saved. A deadline returns 504, and the
  outcome is unknown. Any other error returns 500.
- `platform/httpserver` builds the server and runs it with graceful
  shutdown. Middleware for every route lives in
  `platform/httpserver/middleware`.
- Authentication runs before the handler. The handler passes the caller's
  identity to the use case as an explicit input, and the use case decides
  whether the caller may act. Domain and `app` code never read identity from
  the request context.
- No OpenAPI tooling yet. Huma on chi is planned once contract tests or the
  frontend need an API contract.

## Shared code
- `internal/platform/<function>`: technical infrastructure only, such as the
  database, logging and the HTTP server. No business rules. It never
  imports a module. Name packages by what they do, never `util`, `common`
  or `helpers`.
- Shared domain values: none until a second module truly needs the same one.
  Creating one needs the owner's approval. Keep it tiny and free of I/O.
- Never share another module's data through a shared package. The consuming
  module defines an outbound port. A small adapter in that module implements
  it by calling the other module's public face, which `cmd/server` passes in
  when it wires the modules.

## Design
- Keep it simple. Keep each module's public API minimal.
- No speculative abstractions inside a module. Interfaces at module
  boundaries are allowed, because they enable later extraction.
- Prefer immutable data: value types, no shared mutable state without a
  clear reason. An entity that keeps growing, such as `domain.JobPosting`, is
  returned and passed as a pointer, and is not changed after it is built.
- IDs are UUIDs, generated by the application through `platform/uuid`.
  Tables have no ID default. Each entity has its own ID type, such as
  `domain.JobPostingID`. The UUID never leaves the backend.
- A resource that is shown outside the backend also has a `public_id` (per
  0005): 10 random characters of lowercase Crockford base32, generated through
  `platform/publicid`. It is `UNIQUE`, never changes and is the `id` in API
  responses. The database does not check its format. On a collision the repo
  returns `out.ErrPublicIDTaken`, and the use case retries with new IDs, up
  to 5 attempts.
- Safety check for public IDs: this is system-critical code. When a change
  touches a `public_id` column or constraint, a table that has one (such as
  `jobs.job_postings`), or anything that creates, stores, parses or exposes
  public IDs, re-read `platform/publicid` first. Check that its code and doc
  comment still agree with the change: format, length, constraint name,
  collision handling and the numbers. Update what differs, and tell the
  owner what you checked. The same applies in reverse: a change to
  `platform/publicid` needs a check of the migrations, `api/CLAUDE.md` and
  every place that uses a public ID.

## Dependencies
- Do not add any library, framework, tool or Go dependency (including
  `go get`) without asking first. Prefer the standard library.

## Migrations
- Migrations are plain SQL files in `internal/<module>/migrations/`, owned
  by that module. No Go migrations. Forward-only: no `-- +goose Down`.
- Create one with `make migration name=<snake_case_name>` from `api/`. It
  adds the next five-digit number and the `-- +goose Up` line. Never
  renumber a migration that has been applied.
- goose applies them as a separate step, never from application code. Locally
  the `migrate-<module>` compose service runs it.
- Never run `goose down`. Without a Down section it marks the migration as
  pending without undoing it. Fix mistakes with a new migration.
- A migration must work with the previous app version, because old and new
  code run side by side during a rollout. Drop old columns in a later release.
- A new table has `created_at timestamptz NOT NULL DEFAULT now()` and a
  nullable `updated_at timestamptz` with no default and no trigger. Only the
  application sets `updated_at` (owner).
- A module's version table is `public.goose_<module>_version`. The module's
  first migration creates the module's schema.
- Operating instructions: `README.md`.

## Configuration
- Settings that differ per deploy, and all secrets, come from environment
  variables. Behavior constants (timeouts, limits, routes) stay in code.
- Only `cmd/server` reads the environment, in `cmd/server/config.go`, with
  `caarlos0/env` struct tags. Modules and platform packages never read it.
  They receive plain values from `cmd/server`.
- A new variable goes into the config struct and into `.env.example`. A
  required one uses `required,notEmpty`. An optional one has an `envDefault`.
- Never commit real values. `.env` is git-ignored and `.env.example` holds
  placeholders. The server does not load `.env`, so set the variables in the
  shell or the IDE run configuration.

## Logging
- Log with the `slog` package functions, such as `slog.InfoContext(ctx, ...)`.
  Use the `Context` variant when a context is available. Never use the `log`
  package.
- `cmd/server` builds the logger from `LOG_LEVEL` and `LOG_FORMAT` and sets
  it as the default once. Do not pass a logger around or store one in a
  struct or a context.
- A message is a constant string. Details go into attributes with camelCase
  keys, such as `"error", err`.
- The key for an error is always `"error"`. Keys must be listed under
  `allowed-keys` in `.golangci.yml`. Add a new key there only on purpose.
- Never log personal data, credentials or connection strings. Candidate data
  is personal data under GDPR.
- Never log the `Detail` of a database error (`pgconn.PgError.Detail`). It
  can contain data values. Log the error itself: its text has the SQLSTATE
  and the constraint name, but not the `Detail`.

## Timeouts
- Code on the request path uses the request context, never
  `context.Background()`. `platform/httpserver` sets a deadline on every
  request.
- Every outbound call has its own timeout. Never use `http.DefaultClient`.
- Timeout values are constants in code, in `platform/httpserver` and
  `platform/pg`. `writeTimeout` must stay above `readTimeout` plus the
  request deadline, and `statementTimeout` above the request deadline.

## Naming
- Name a dependency (a struct field, constructor parameter or wiring
  variable) after its type in lowerCamelCase, such as
  `jobPostingRepo out.JobPostingRepo`. Never use a bare role such as `repo`
  or a plural such as `uuids`.
- A name may shorten `Repository` to `Repo` and `Generator` to `Gen`, such as
  `uuidGen out.UUIDGenerator`. Any other abbreviation needs the owner's
  approval.
- Receivers stay short, as Go convention says (`h`, `u`).

## Code documentation
- The default is no comment. Add one only when a reader could not learn the
  point from names, types and code: the reason for a choice, a non-obvious
  behavior or constraint, units, or a side effect.
- Never restate the name or signature. If deleting a comment loses nothing,
  delete it. This includes constructors, plain types and self-explanatory
  interfaces.
- No package comments. The package name and the decision records say what a
  package is for.
- Never claim behavior the code does not have yet, planned features included.
- A comment is at most 2 lines of at most 80 characters, in plain words. A
  doc comment starts with the name of the thing it describes.
- Exception: decision-critical code, such as an ID format or a security
  choice, may carry a longer doc comment on its main type. It gives the
  rationale and the rejected alternatives. Lines stay within 80 characters.
  The owner decides what counts as decision-critical.
- Exception: in tests, keep the `// Given`, `// When` and `// Then` markers
  (see `api/docs/testing.md`). They show structure and explain nothing.
- When a change touches a commented element, update or delete its comment.
- Before saying work is done, re-read every comment you added or changed.
  Delete each one that a new teammate would not miss.

## Testing (per 0007 and 0009)
Before writing or changing a test, read `api/docs/testing.md`. It holds the
rules for test types and places, structure, names, tables, mocks, helpers and
integration tests.
- Never change a test's expectation, delete a test or skip one without the
  owner's approval. A changed expectation is a changed contract.
- `make test-integration` starts the test database in Docker, and
  `make test-db-clean` removes it, so ask before running either. Run the
  integration tests after a change to a repo, a migration, `platform/pg` or a
  module's wiring.
- Never edit the generated mocks. After a port changes, regenerate them with
  `make mocks`. A new module adds one entry to `.mockery.yml`.
- A plan that adds a struct with methods says how it is tested. A plan for a
  change lists the test cases per unit and the existing tests it found, for
  the owner to approve.
- A new test must be able to fail (see "Checking a test" in the guide). Say
  that you saw it fail.
- Contract and end-to-end tests have no rules yet. Ask before choosing an
  approach.

## Conventions
- Before saying work is done, run `make check` from `api/`, and show the
  output. It runs `go build ./...`, `go vet -tags integration ./...`,
  `golangci-lint run` and `go test -race -shuffle=on ./...`. It compiles and
  lints the integration tests but does not run them.
- Put a blank line before `return` and before branch statements (`break`,
  `continue`, `goto`, `fallthrough`), unless the statement is alone in its
  block. The `nlreturn` linter checks this.
- Do not document commands that do not exist yet. Add them when they exist.
