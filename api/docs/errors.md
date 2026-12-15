# Errors

- Scope: api

Where errors live in `api/`, how they cross layers, and the one shared
technical error. The short rules are in `api/CLAUDE.md`. Which status code
each error returns is in `http.md`.

## Where errors live
- Errors live in `domain` by default. A module's own business errors stay
  in its `domain`.
- Driven adapters translate outside errors (such as a database's "no rows")
  into domain errors, and driving adapters map domain errors to responses.
- An error that exists only for a port's contract may live in that port's
  package. This should be rare.
- `platform/errs` is only for technical errors that two or more modules
  share, one file per error.

## `errs.ErrUnavailable`
- One exception to the rules above: `errs.ErrUnavailable`, in
  `platform/errs`, says a dependency could not be reached. It is technical
  and cross-cutting, so every module shares it.
- A driven adapter or platform helper returns `errs.Unavailable(reason, err)`
  only when the connection failed and so nothing was changed. A call that
  timed out after the request was sent may have changed something and never
  carries it. The handler checks it with `errors.Is`.
- `errs.Unavailable` prints only the reason, so the reason must be safe to
  log: no user, database name, password, URL or token. The cause stays in the
  chain for `errors.Is`, `errors.As` and a debugger, and is never printed.
- Any other failure stays a plain wrapped error. The repo does not log.
- A repo passes every database error through `pg.WrapError`, which marks a
  failed connection as unavailable.
