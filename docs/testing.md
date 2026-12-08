# Testing

How to write unit tests in `api/`. The short rules are in `api/CLAUDE.md` and
the decision is 0007. When test files exist, follow them. If a test file and
this guide disagree, the guide wins and the file is fixed.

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
- Two tests that fail for the same defect are redundant. Before adding a
  test, read the test file and extend its table.

## Structure
- `t.Parallel()` is the first statement of a test, then a blank line. It is
  not one of the sections below.
- `// Given` is the setup: test data, mock expectations and per-row setup in a
  table loop. `// When` is one call to the unit. `// Then` is the assertions.
  Leave out an empty section.
- A test checks one behavior, with one `When`. In a table test the row data
  is the `Given`, so the loop body starts at `// When` unless a row needs
  setup.

## Names
- Name a test `Test<Unit>_<Behavior>`. The unit is the function or the use
  case type. The behavior is a short phrase for the outcome, with the
  condition when it matters, such as
  `TestCreateJobPosting_RetriesWithNewIDsWhenPublicIDTaken`.
- A type with several methods uses `Test<Type>_<Method>_<Behavior>`. A use
  case has one method, so its type names the test.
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
  `assert.Equal(t, tt.want, got, "NewDraft(%q)", tt.title)`. Otherwise the row
  name must say what the input is.

## Errors and assertions
- Check an error by identity or type with `require.ErrorIs` or
  `require.ErrorAs`, never by its text. Only the test of an `Error()` method
  compares text.
- Use `require` when a failure would make the next line panic or mislead, and
  `assert` for the rest. Testify takes the expected value first.

## Mocks
- Match exact arguments, except for the context and arguments that do not
  matter. State the count with `Once()` or `Times(n)`. Do not use `Maybe()`.
- Assert call order with `NotBefore`, and only when the order is the behavior.
- A mock `TxProvider` must run its callback with `RunAndReturn`, or the code
  inside the transaction never runs. Put `RunAndReturn` before `Once()`,
  because `Once()` returns the plain `*mock.Call`, which has no typed
  `RunAndReturn`.
- `Times(0)` means any number of times, not none. Add the expectation only
  when the count is above zero.

## Helpers
- A helper takes `*testing.T`, calls `t.Helper()` first, builds things and
  does not assert outcomes. `thelper` checks the first part.
- Use `t.Context()`, not `context.Background()`.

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

## Determinism and data
- No sleeps, real time, network or global state, and no dependence on test
  order, because the tests run shuffled. Use `testing/synctest` for code that
  depends on time, and the generator ports for random values.
- Test data is invented. Never use real candidate data (names, emails, phone
  numbers, CVs): it is personal data under GDPR.

## Checking a test
- A new test must be able to fail. For each test that protects a rule, break
  the code once in a copy under the session scratchpad, never in the repo, and
  see the test fail. A bug fix starts with a failing test that reproduces it.
- Show the output of `go test -race -shuffle=on ./...`. Report the branches of
  the changed code that stay untested: run
  `go test -coverprofile=coverage.out ./...`, then
  `go tool cover -func=coverage.out` (`coverage.out` is git-ignored). There is
  no coverage target.
