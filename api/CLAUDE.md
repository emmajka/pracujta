# api: Go backend

<!-- Keep this file to short rules that must hold every time. Guides with
detail go in docs/. See "Where does it go" in ../docs/README.md. -->

Modular monolith. Every module must stay extractable into its own service.
Stack: Go (version in `go.mod`), `net/http` with chi, PostgreSQL through pgx
(no ORM), goose for migrations (see `README.md`).

## Module rules (per 0001)
- A module exposes a small public interface.
- Before adding a module, follow "Add a module" in `README.md`.
- Each module owns its tables and migrations, in its own Postgres schema.
  Never read or write another module's tables.
- Cross-module effects go through interfaces or events. A module that needs
  another's data defines an outbound port, and a small adapter in it calls
  the other module's public face, which `cmd/server` passes in. Never share
  another module's data through a shared package.

## Structure (per 0019)
- Group code by module first. A module has four layers: `domain`
  (entities and rules, no I/O), `port`, `app` and `adapter`.
- `port` holds `in` (inbound ports: interfaces the use cases implement) and
  `out` (outbound ports: interfaces the use cases need). `app` holds
  `usecase` (use case implementations) and `service`.
- A service holds work that several use cases share, such as reading a
  complete posting from its repos, and no business rule (those stay in
  `domain`). It uses outbound ports, and only use cases use it. Its interface
  lives in its own package, its struct is unexported, and its constructor
  returns the interface. Name it for what it does, such as `JobPostingReader`.
- Adapters either implement an outbound port (database, email, another
  module) or call an inbound port (HTTP). An adapter never imports `app`.
- Dependencies point inward: `domain` imports only the standard library,
  `shared` and its own subpackages, ports import `domain`, `service` imports
  outbound ports and `domain`, `usecase` imports `service`, ports and
  `domain`, adapters import ports, `domain`, `shared` and `platform`.
- `domain` has subpackages for groups that stand on their own.
  `domain/pay` holds the amounts, currencies and periods of a contract
  option's pay. `domain/location` holds the places, work models, hybrid
  attendance and locations of a posting. `domain/skill` holds the skill codes
  of a posting. `domain/category` holds the category codes of a posting.
- A port needed by several use cases is defined once. Do not add a port
  before it is needed.
- Errors live in `domain` by default, and adapters translate them. Return
  `errs.Unavailable` only when a connection failed, so nothing changed, with
  a reason that is safe to log. Before adding, translating or wrapping an
  error, read `api/docs/errors.md`.
- An error message names only the step at its own level, such as `execute` or
  `read rows`. The caller adds what it was doing.
- `cmd/server` builds one database pool with `pg.NewPool`, wraps it with
  `pg.NewDB` once for each module and passes that to the module's public
  face. A module never builds infrastructure itself.
- Several writes that must succeed or fail together run in
  `out.TxProvider.InTx` (per 0010). Read `docs/design/transactions.md` first.
- SQL statements carry as little logic as possible (owner): no `NULLIF`,
  `CASE` or similar. The application decides what to store, `NULL` included.
- Thin modules may stay flat (a single `app` package) and split into the
  structure above when their logic grows.
- Driving adapters (such as `rest`) live in `adapter/in`, driven ones (such
  as `postgres`) in `adapter/out`. One package per technology and direction.
  Never name a package `http`, because it clashes with `net/http`.
- A module keeps its layers under its own `internal/` folder. The package
  above it is the module's public face. The compiler then blocks imports of
  one module's layers by another module.
- A module owns its handlers. `cmd/server` owns the paths: it creates the
  router, registers each handler under its method and path, and wires the
  modules together.
- depguard in `.golangci.yml` checks the layer rules above in non-test files.

## HTTP (per 0004)
Before writing or changing a handler, a route or middleware, read
`api/docs/http.md`. It holds routing, middleware and the status codes.
- Each top-level path segment belongs to exactly one module's handlers, so a
  module can later move to its own service behind a path-based route. Never
  register one module's handler under another module's segment. Use query
  parameters instead, such as `GET /jobs?companyId=...`.
- A handler only decodes the request, calls an inbound port, and maps the
  result or error to a response. No business logic. Validation rules live in
  `domain`. Request and response types live in the HTTP adapter, never the
  domain types. It writes responses with `platform/httpresponse`.
- Instants are stored as `timestamptz`, held as `time.Time` in the domain and
  written in responses as RFC 3339 in UTC through `httpresponse.Timestamp`,
  never formatted inline. Zones are the client's job.
- When a job posting validation rule or limit changes, name the frontend
  impact in the report.
- Authentication runs before the handler. The handler passes the caller's
  identity to the use case as an explicit input, and the use case decides
  whether the caller may act. Domain and `app` code never read identity from
  the request context.

## Shared code
- `internal/platform/<function>`: technical infrastructure only, such as the
  database, logging and the HTTP server. No business rules. Name packages by
  what they do, never `util`, `common` or `helpers`. It imports no module and
  no `shared` package except `shared/validation`.
- `internal/shared/<function>`: domain values that more than one module uses,
  such as the field error, the validation error, the codes and the text
  checks in `shared/validation`. Standard library only (depguard). Add one
  only when a second module truly needs the same value, with the owner's
  approval. Keep it tiny and free of I/O.

## Design
- Keep it simple.
- No speculative abstractions inside a module. Interfaces at module
  boundaries are allowed, because they enable later extraction.
- Prefer immutable data: value types, no shared mutable state without a
  clear reason. An entity that keeps growing, such as `domain.JobPosting`, is
  returned and passed as a pointer, and is not changed after it is built.
- A read use case that adds data from outside the entity, such as another
  module's data or a computed value, returns a `<Thing>View` in `domain` that
  holds the entity and the extra data, such as `JobPostingView`. It never
  writes that data into the entity afterwards.
- A set of values, such as the codes that exist or the ones already seen, is
  a `map[string]struct{}`, not a `map[string]bool` (owner). A bool adds a
  value that says nothing when the value is only presence. Test it with
  `_, ok := set[key]`. A map whose bool means something, such as a flag per
  key, stays a bool. No linter checks this.
- IDs are UUIDs, generated by the application through `platform/uuid`.
  Tables have no ID default. Each entity has its own ID type, such as
  `domain.JobPostingID`. The UUID never leaves the backend.
- A resource that is shown outside the backend also has a `public_id` (per
  0005), generated through `platform/publicid`. Its doc comment holds the
  format, the collision handling and the reasons.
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

## Migrations (per 0015)
- Migrations are plain SQL files in `internal/<module>/migrations/`, owned
  by that module, applied by goose and never from application code. No
  `-- +goose Down`, and never run `goose down`.
- Create one with `make migration name=<snake_case_name>` from `api/`.
  Until the first deploy, edit a migration in place and reset the local and
  test databases. After it, never edit or renumber an applied migration;
  fix a mistake with a new migration.
- After the first deploy, a migration must work with the previous app
  version. Drop old columns in a later release.
- A new table has `created_at timestamptz NOT NULL DEFAULT now()` and a
  nullable `updated_at timestamptz` with no default and no trigger. Only the
  application sets `updated_at` (owner). The append-only log
  `jobs.job_posting_log` has no `updated_at`, because its rows never change.
- Commands and details are in `README.md`.

## Configuration
- Settings that differ per deploy, and all secrets, come from environment
  variables. Behavior constants (timeouts, limits, routes) stay in code.
- Only `cmd/server` reads the environment, in `cmd/server/config.go`.
  Modules and platform packages receive plain values from it.
- Never commit real values. `.env` is git-ignored, and `.env.example` holds
  placeholders. To add a setting, follow "Add a setting" in `README.md`.

## Logging
- Log with the `slog` package functions, such as `slog.InfoContext(ctx, ...)`.
  Never use the `log` package.
- `cmd/server` builds the logger from `LOG_LEVEL` and `LOG_FORMAT` and sets
  it as the default once. Do not pass a logger around or store one in a
  struct or a context.
- sloglint in `.golangci.yml` checks the `Context` variants, constant
  messages and camelCase keys. An error's key is `"error"`. Add a key to
  `allowed-keys` only on purpose.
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
  `platform/pg`. Their doc comments say which must stay above which.

## Naming
- Name a dependency (a struct field, constructor parameter or wiring
  variable) after its type in lowerCamelCase, such as
  `jobPostingRepo out.JobPostingRepo`. Never use a bare role such as `repo`
  or a plural such as `uuids`.
- A name may shorten `Repository` to `Repo` and `Generator` to `Gen`, such as
  `uuidGen out.UUIDGenerator`. Any other abbreviation needs the owner's
  approval.
- Receivers stay short, as Go convention says (`h`, `u`).
- Inbound port interfaces end with `UseCase`, such as
  `CreateJobPostingUseCase`, in a file ending `_usecase.go`, and their
  implementations drop the suffix. Storage ports end with `Repo`. A port to
  another module ends with `Client`, such as `EmployerClient`. Other outbound
  ports are named for what they do.
- A repo method starts with `Get`, `Create`, `Update` or `Delete`, after what
  it does for the caller: a soft delete is `Delete`. Reading one row or many
  is `Get`, never `Find` or `List`.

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
- Two exceptions, for decision-critical code and for test markers, are in
  `api/docs/comments.md`.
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
  `make test-db-clean` removes it. Both may run without asking. Run the
  integration tests after a change to a repo, a migration, `platform/pg` or a
  module's wiring.
- Never edit the generated mocks. After a port changes, regenerate them with
  `make mocks`. `.claude/settings.json` blocks direct edits to them.
- A plan that adds a struct with methods says how it is tested. A plan for a
  change lists the test cases per unit and the existing tests it found, for
  the owner to approve.
- A new test must be able to fail (see "Checking a test" in the guide). Say
  that you saw it fail.
- Contract and end-to-end tests have no rules yet. Ask before choosing an
  approach.

## Conventions
- Before saying work is done, run `make check` from `api/`, and show the
  output. It compiles and lints the integration tests but does not run them.
- Do not document commands that do not exist yet. Add them when they exist.
- A struct that implements an interface from `port` or `service` has
  `var _ pkg.Interface = (*Type)(nil)` right above the struct (owner).
  Platform types are exempt, because depguard stops them importing ports. No
  linter checks this.
- In a Postgres repo (`adapter/out/postgres`, not its tests): when a list
  does not fit on one line (call arguments, parameters, an SQL column list),
  put each item on its own line, with a trailing comma in Go. Names that
  share a type are split too. A context and a query stay together on the
  first line. A list that fits stays on one line. No linter checks this.
- There, a query with more than 5 parameters uses `@name` placeholders and
  `pgx.StrictNamedArgs`, not `$1`.
- There, prefer one statement to write or delete a list of rows over one
  statement per row (owner). A single row, or a case that needs a result
  per row, may use a plain statement. Use `INSERT ... SELECT ... FROM
  unnest($2::type[], ...)` and build the positions in Go, so the SQL holds
  no logic. The one statement is also all-or-nothing outside a transaction.
