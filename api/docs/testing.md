# Testing

- Scope: api

How to write tests in `api/`: unit tests, and tests of database adapters
against a real PostgreSQL. The short rules are in `api/CLAUDE.md` and the
decisions are 0007 and 0009. When test files exist, follow them. If a test
file and this guide disagree, the guide wins and the file is fixed.

## Where tests live
| Kind | Where | Why |
|---|---|---|
| Unit | next to the code, `x_test.go` | The Go convention. |
| Adapter, real database | next to the adapter, `x_integration_test.go` | It needs the module's `internal` packages, which a root test directory cannot import. |
| Use case, real database | next to the use case, `x_integration_test.go` | It needs the module's `internal` packages. It uses the real repos and a mock for another module's client. |
| Module wiring (public face to database) | next to the public face: `internal/jobs/jobs_test.go`, and `jobs_integration_test.go` with a real database | It moves with the module. It calls the handlers directly, so routes and middleware are not covered. |
| System black box (routes, contract, end to end) | not decided yet (backlog entry 17) | No rules yet. |

## What to test
- For each unit: the normal path, each error it can return or translate, and
  its edge cases (empty, zero, nil, minimum and maximum, duplicates, and
  non-ASCII text, using single characters such as `ł`, never Polish words).
- Do not test generated code (the mocks), plain types and constants,
  third-party behavior, private details, log output or error wording.
- Compare wire and database values (codes, statuses) with literal strings,
  not the constants, so changing a value fails a test.
- A rule is tested where it lives, so domain rules are tested in domain
  tests. A higher layer tests one case that shows the result or error comes
  through.
- A use case integration test covers only what the use case owns: commit and
  rollback across repos, locking and concurrency, and the rows read back. It
  does not repeat domain validation or an adapter's SQL. The module tests keep
  the HTTP path.
- Two tests that fail for the same defect are redundant. Before adding a
  test, read the test file and extend its table.

## Design for tests
- A struct receives what it needs from outside (I/O, randomness, time, other
  modules) through its constructor. Ask of each dependency: would a unit test
  need to replace it? If yes, it is an interface in the struct's own package.
  If not (a pure function, a domain type, config, `*slog.Logger`), it stays
  concrete and is used for real. `CreateJobPosting` calls `domain.NewDraft`
  directly and mocks its ports.
- Prefer a standard interface (`io.Writer`, `http.Handler`) or a function type
  to a new interface.
- A struct gets an interface of its own only when another package needs to
  mock it, and only then. `CreateJobPosting` implements
  `in.CreateJobPostingUseCase` because the handler mocks it. Go's
  [code review comments](https://go.dev/wiki/CodeReviewComments) say the same:
  an interface belongs to its consumer, is not defined on the implementor's
  side for mocking, and is not defined before it is used.
- Adapters and the composition root are where abstraction ends: the Postgres
  repo holds a `*pg.DB` and `jobs.NewModule` takes one. Code that only talks
  to an external system stays thin. Its logic is tested against the real system
  (backlog entry 17), not by mocking the driver.

## Structure
- `t.Parallel()` is the first statement of a test. If the file has a setup
  struct, its constructor is the next line. Then comes a blank line. Neither
  is one of the sections below.
- `// Given` is the scenario: test data and mock expectations, and per-row
  setup in a table loop. `// When` is one call to the unit. `// Then` is the
  assertions. Leave out an empty section.
- A test checks one behavior, with one `When`. In a table test the row data
  is the `Given`, so the loop body starts at `// When` unless a row needs
  setup.
- Name the result of the call `actual` and the expected value `expected`. In
  a table, the row fields are `expected`, `expectedTitle`, `expectedErr` and
  so on.
- Build an expected value (a struct, a slice, a helper call) in `// Given` as
  `expected`, so it is independent of the result and a mock expectation can
  share it. A literal, a constant or a table field goes straight into the
  assertion, such as `assert.Equal(t, tt.expected, actual)`.
- The tests of `x.go` live in `x_test.go`, in the external test package (such
  as `package usecase_test`). Never split them into several files, whatever
  their size. The exceptions are `x_integration_test.go` for the tests of the
  same unit against a real database (see Integration tests), and
  `x_internal_test.go` below.
- A file without logic has no test file. Neither has a file with only
  unexported helpers that an exported unit in another file uses, unless a
  helper has validation rules of its own.
- An unexported helper with validation rules of its own, such as `newApply`,
  is tested directly in `x_internal_test.go`, in the package under test
  (`package domain`, not `domain_test`). Use no other unexported name there,
  and compare codes and values with literals.
- A package may have one `export_test.go` in the package itself (`package
  pg`, not `pg_test`). It holds only exported aliases or one-line wrappers of
  unexported names that an external test needs, with no logic and no tests.
  Each export needs the owner's approval, and its doc comment names the test
  that needs it. The `testpackage` linter rejects a test file in the package
  under test unless its name ends in `export_test.go` or `internal_test.go`.

## Names
- Name a test `Test<Unit>_<Behavior>`. The unit is the function or the use
  case type. The behavior is a short phrase for the outcome, with the
  condition when it matters, such as
  `TestCreateJobPosting_RetriesWithNewIDsWhenPublicIDTaken`.
- A type with several methods uses `Test<Type>_<Method>_<Behavior>`. A use
  case has one method, so its type names the test. A handler type uses the
  long form too, because it gains a method for every route.
- A table test of a function's normal results is `Test<Func>`. Its validation
  failures are `Test<Func>_Rejects`. Other failures are named by behavior.
- A subtest name is a short phrase with no slashes. It names the case, not
  the input. The runner turns spaces into underscores.
- `-run` is an unanchored regular expression. Anchor it, such as
  `-run '^TestNewDraft_Rejects$/201_runes'`, when names share a prefix.

## Tables
- Use a table when cases differ only in data: a `tests` slice, the loop
  variable `tt` and a `name` per row.
- Test success and failure in separate functions. One table may mix both only
  when it is a small boundary table, such as the retry limit of the public ID.
- Add the input to an assertion message when it is short, such as
  `assert.Equal(t, tt.expected, actual, "NewDraft(%q)", tt.title)`.
  Otherwise the row name must say what the input is.

## Errors and assertions
- Check an error by identity or type with `require.ErrorIs` or
  `require.ErrorAs`, never by its text. Only the test of an `Error()` method
  compares text.
- Use `require` when a failure would make the next line panic or mislead, and
  `assert` for the rest. Testify takes the expected value first, and
  `testifylint` checks it.

## Mocks
- Match exact arguments, except for the context and arguments that do not
  matter. Match the context with `mock.MatchedBy` when it is the behavior,
  such as a value the code adds to it. State the count with `Once()` or
  `Times(n)`. Do not use `Maybe()`.
- Assert call order with `NotBefore`, and only when the order is the behavior.
- A mock `TxProvider` must run its callback with `RunAndReturn`, or the code
  inside the transaction never runs. Put `RunAndReturn` before `Once()`,
  because `Once()` returns the plain `*mock.Call`, which has no typed
  `RunAndReturn`.
- `Times(0)` means any number of times, not none. Add the expectation only
  when the count is above zero.

## Setup
- A setup constructor may take the one collaborator that the tests vary, such
  as a mock built in `// Given` (see `internal/jobs/jobs_integration_test.go`).
- A test file that needs mocks has one private struct named `<unit>Test`
  (`createJobPostingTest`). It holds one field per mock, named `<name>Mock`
  (`uuidGenMock`), then a blank line, then the unit under test as `target`.
  It has no context. gofmt aligns the two groups separately. The literal that
  the constructor returns has the same layout.
- A constructor `new<Unit>TestSetup(t)` builds the mocks and the unit and
  returns the struct. Call it on the line after `t.Parallel()`, before
  `// Given`, and name the result `ts`. In a table test, call it the same way
  inside each subtest.
- Mocks check their expectations when the test ends, so a mock that a test
  does not use is harmless.

## Handlers
- Call the handler method directly with `httptest.NewRequestWithContext` and
  `httptest.NewRecorder`, and mock the `port/in` interface. Routing, methods
  and middleware belong to the wiring tests (backlog entry 17).
- For each route, test the success response, how the request maps to the
  command, each rejected request, each use case error and the status it maps
  to, and that no error text reaches the response.
- Compare statuses with literal numbers and JSON bodies with `assert.JSONEq`
  and literal strings. Check `Content-Type` on JSON responses, error
  responses included, and assert an error by its `code`. Do not assert log
  output.
- A request body that is a boundary, such as a size limit, is built in the
  test from the limit's literal value, never from the constant in the code.
- A source file with only unexported helpers has no test file. Test it
  through the exported handler that uses it.

## Mock imports
- Import a `mocks` package with an alias: the path from `port/` or under
  `adapter/`, joined and in lowercase, plus `Mocks`. `port/out/mocks` is
  `portoutMocks`, and `port/in/mocks` is `portinMocks`.
- The mock types carry the interface name, so `portoutMocks.UUIDGenerator` and
  `portoutMocks.NewUUIDGenerator(t)`.

## Helpers
- A helper takes `*testing.T`, calls `t.Helper()` first, builds things and
  does not assert outcomes. `thelper` checks the first part.
- Use `t.Context()`, not `context.Background()`.
- Extract a constant or helper only at four or more occurrences in the same
  test file. An occurrence is a place in a test body where the same snippet is
  written. A table row is not one. Occurrences in other files do not count.
- At four or more, extract a constant for the same value, or a helper with at
  most two parameters. Inline a helper again if it needs flags.
- A short local function that builds table values, such as `link(value)`, is
  not a helper in this sense and needs no minimum count.
- Never extract assertions, mock expectations or the value a test is about.
  The setup struct has its own rule and is exempt from the count.
- A test file never uses another file's helpers or constants. No
  `helpers_test.go`, no `testutil` package and no shared fixtures.
- Name a file's helpers and constants after its unit
  (`createJobPostingDraft`). All test files of a package share one namespace,
  so generic names collide.

## Fuzz tests
- Fuzz a unit only when all three hold: it takes arbitrary external input
  (text, bytes, numbers as strings); a property holds for every input and can
  be stated without repeating the code (it never panics, an accepted value
  never contains X, `parse(format(x)) == x`, two implementations agree); and
  a bug would hurt (security, money, personal data) or the input space is
  large and irregular (Unicode, parsers).
- Do not fuzz trivial constructors, inputs a table can list, units that do
  I/O or need mocks, or a property that only copies the code.
- Name a fuzz test `Fuzz<Unit>`. Check invariants only. Seeds go in code.
- Go stores a failing input in `testdata/fuzz/<Name>/`. Commit it as a
  regression test.
- Plain `go test` runs only the seeds and the stored inputs, so it stays fast.
  Run `go test -fuzz` by hand for longer.

## Parallel tests
- Call `t.Parallel()` first in every test function and every table subtest.
  Each iteration has its own `tt` (Go 1.22 and later), so no copy is needed.
- Parallel tests share no mutable state. Build the mocks, the use case and the
  test data inside the test or the subtest, never in a package-level variable.
- `t.Setenv` and `t.Chdir` panic in a parallel test, and `slog.SetDefault`
  changes the whole process. A test that needs one of them skips
  `t.Parallel()` and carries `//nolint:paralleltest // <reason>` above the
  function.
- `t.Parallel()` panics inside a `synctest.Test` bubble. Call it before
  `synctest.Test`.
- Fuzz targets are exempt. `-race` can detect data races, not every kind of
  shared state, so keep tests independent.
- The `paralleltest` and `tparallel` linters check that the calls exist.

## Determinism and data
- No sleeps, real time, network (unit tests only, see Integration tests) or
  global state, and no dependence on test order, because the tests run
  shuffled. Use `testing/synctest` for code that depends on time, and the
  generator ports for random values.
- Test data is invented. Never use real candidate data (names, emails, phone
  numbers, CVs): it is personal data under GDPR.

## Integration tests
For a database adapter, per 0009, and for a use case. They test what a mock
cannot show: the SQL, the constraint names the code relies on, the migrations
and the database's own rules.
- What to test: each method stores what it should, text that must come back
  unchanged, each constraint it translates into an error (and one that it must
  not translate, checked by constraint name), a `CHECK` rule, a context that
  ended (never reported as unavailable), and a race the code relies on, such
  as two creates of the same public ID. Never business logic, which belongs
  in a use case unit test.
- File: `x_integration_test.go` beside `x.go`, in the external package, and
  its first line is `//go:build integration`. A case that needs no database,
  such as a dead pool, stays in `x_test.go` so `go test` runs it.
- Run: `make test-integration`. `go test ./...` and `make test` do not compile
  these files. `make check` vets and lints them with the tag but does not run
  them. A missing database fails the run, it never skips.
- Database: one per test, cloned from a template that holds the migrations
  (pgdbtemplate), through `platform/pg/pgtest`. A package whose tests need
  one calls `pgtest.Run` from its `TestMain` with its migrations directory (a
  platform package keeps a small one in `testdata/migrations/`), and with
  another module's when its tests read that module's tables,
  and a setup constructor named after the unit calls `pgtest.NewPool(t)`. The
  pool and the database go away with the test. Never the development
  database. The URL comes from `TEST_DATABASE_URL`, default the compose
  service `postgres-test`. A test of `pg.NewPool` itself uses
  `pgtest.AdminURL()` instead.
- A killed run (such as the IDE stop button) leaves its databases behind. They
  are harmless, and `make test-db-clean` removes them.
- Tests may use `t.Parallel()`, because each has its own database.
- Compare stored values with literal strings, as for the wire values. Check
  the count of rows when a case must store nothing.
- A test whose result depends on which of two constraints PostgreSQL reports
  first asserts only what holds either way.

## Checking a test
- A new test must be able to fail. For each test that protects a rule, break
  the code once in a copy under the session scratchpad, never in the repo, and
  see the test fail. A bug fix starts with a failing test that reproduces it.
- Show the output of `go test -race -shuffle=on ./...`. Report the branches of
  the changed code that stay untested: run
  `go test -coverprofile=coverage.out ./...`, then
  `go tool cover -func=coverage.out` (`coverage.out` is git-ignored). There is
  no coverage target.
