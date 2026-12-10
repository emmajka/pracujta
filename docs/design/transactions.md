# Database transactions

- Status: not built
- Scope: api

Parked on 2026-12-09, per 0008. Nothing in the code opens a transaction now.
The tested design lived in the code until commit `489b1c9`: the files
`api/internal/platform/pg/db.go` and `tx_provider.go` in the jobs module's
`port/out` package. This file keeps the design and what we learned, so it can
come back without redoing the work.

Bring it back when a use case needs several writes to succeed or fail
together. The first likely case is idempotency (`idempotency.md`): the key
claim and the posting insert must commit together.

## The design that was built
- The use case depends on a small port, `out.TxProvider`, with one method:
  `InTx(ctx, fn func(ctx) error) error`. It commits when `fn` returns nil and
  rolls back otherwise.
- `platform/pg.Database` implemented it. It held the pool and a per-instance
  context key. `InTx` begins a transaction, puts it in the context under that
  key, and calls `fn` with the new context.
- A repo took part when it was called with that context. It got its
  connection from `Database.Executor(ctx)`: the transaction if the context
  had one, else the pool. Called outside `InTx`, each statement ran alone.
- The closure parameter must be named `ctx`, so it shadows the outer one.
  Using the outer context inside `fn` sends the repo to the pool, outside the
  transaction, with no error.
- A nested `InTx` on the same `Database` returned `ErrNestedTx`. Without the
  guard, the inner call would start a second transaction on a second
  connection: its commit is independent, and two connections per request can
  deadlock a small pool.
- Each module built its own `Database`. The context key was per instance, so
  one module's repos never joined another module's transaction. A shared
  instance would let a called module's repos join the caller's transaction,
  fail with `ErrNestedTx` if the called module uses `InTx` itself, and poison
  the caller's transaction when one of its statements fails.
- `Begin` failing with a `*pgconn.ConnectError` returned an unavailable error
  (see `api/CLAUDE.md`), so the handler answered 503. This mapping now lives
  in `pg.WrapError`.

## Which context is used where
- `Begin(ctx)` and `Commit(ctx)` use the request context. `fn` gets a child of
  it that carries the transaction. A child shares its parent's deadline and
  cancellation, so `Commit` with either would behave the same.
- If the deadline ends during `COMMIT`, the outcome is unknown: the server
  may have committed. `InTx` returns the error, the handler maps it to 504,
  and idempotency is what makes the retry safe. pgx closes the connection
  when `Commit` fails, so no transaction stays open (read in pgx v5.13.0).
- Committing with a detached context was rejected: the commit could outlive
  the request, and the client would see a 504 for work that succeeds later.
- The rollback runs in a deferred call with a context that ignores
  cancellation (`context.WithoutCancel`) and a 5 second timeout. After a
  successful commit it does nothing, and it also runs on a panic.

## Insert conflicts
`JobPostingRepo.Create` is a plain `INSERT`. It detects a public ID collision
by the error: code 23505 and the constraint name `job_postings_public_id_key`.
A failed statement aborts the surrounding transaction in PostgreSQL, so when
a use case calls `Create` inside `InTx`, a collision poisons the transaction
and the retry loop cannot continue in it. Use a savepoint around the insert,
or go back to `ON CONFLICT (public_id) DO NOTHING` and check `RowsAffected`.
The conflict target names one constraint, so any other violation still
raises an error.

## Cross-module calls
A call to another module inside `InTx` takes a second pool connection when
that module has its own `Database`. Under load many requests could each hold
one connection and wait for a second. Finish the transaction first, or use
events, and add that as a rule when the design returns.

## What was tested
Scratch tests against a throwaway PostgreSQL 19, discarded afterwards:
- Commit persists the writes.
- A returned error rolls back and comes back unchanged.
- A panic rolls back and propagates.
- A context cancelled inside `fn` rolls back and leaves no connection idle in
  a transaction.
- A nested `InTx` returns `ErrNestedTx`. Sequential `InTx` calls work.
- A second `Database` does not join the first one's transaction, and sees
  none of its uncommitted rows.
- A repo called outside `InTx` runs on the pool.
- An unreachable database gives an unavailable error, also when wrapped.
- Use case tests used a mock `TxProvider`, which must run the callback with
  `RunAndReturn` before `Once()`, or the code inside never runs.

## Not verified
- A context that ends between `fn` returning and `COMMIT` (read from the pgx
  source only), and a deadline that ends during `COMMIT`.
- PostgreSQL 18, and load behavior with the pool nearly exhausted.

## Alternatives that were rejected
- Repos created per transaction (`tx.JobPostings().Save`): it needs a
  generated factory per module and splits the code across several files.
- A transaction argument on every repo method, or an optional one: it puts
  database types into the ports and into every call.
- A rolled-back transaction per test: not usable for testing this code,
  because the nested guard and the commit are what is under test.

## How to bring it back
1. Add the `out.TxProvider` port and its mock (`make mocks`).
2. Add a `Database` to `platform/pg`: the pool, a per-instance key,
   `Executor(ctx)` and `InTx`. Decide again whether to build one per module.
3. Change each repo from the pool to `Executor(ctx)`: one line per method.
4. Wrap the writes in `InTx` in the use case and name the closure parameter
   `ctx`.
5. Write the rules back into `api/CLAUDE.md` and `api/docs/testing.md`.
6. Write a decision that supersedes 0008. Test it against a real database
   (backlog entry 17).

## Sources
- pgx v5.13.0 `tx.go` (`Commit` and `Rollback`), read from the module cache.
- Three Dots Labs on transactions in layered Go code, found through search
  and not read: https://threedots.tech/post/database-transactions-in-go/
- Go documentation on transactions, found through search and not read:
  https://go.dev/doc/database/execute-transactions
