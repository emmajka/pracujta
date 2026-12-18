# Database transactions

- Status: built
- Scope: api

Per 0010. The code is `api/internal/platform/pg/db.go`, and the port is
`out.TxProvider` in the jobs module. The create use case calls `InTx`, with
or without locations or contract options (owner), so a posting, its location
rows and its contract option rows are saved together. It was built once,
removed on 2026-12-09 (per 0008) and brought back on 2026-12-14.

Use it when a use case needs several writes to succeed or fail together. A
likely next case is idempotency (`idempotency.md`), where the key claim and
the posting insert must commit together.

## The design
- The use case depends on a small port, `out.TxProvider`, with two methods:
  `InTx(ctx, fn func(ctx) error) error` and `InReadTx`, with the same
  signature. `InTx` commits when `fn` returns nil and rolls back otherwise.
- `platform/pg.DB` implements it. It holds the pool and a per-instance
  context key. `InTx` begins a transaction, puts it in the context under that
  key, and calls `fn` with the new context.
- A repo takes part when it gets its connection from `DB.Executor(ctx)`
  and is called with that context: the transaction if the context has one,
  else the pool. Called outside `InTx`, each statement runs alone.
- The closure parameter must be named `ctx`, so it shadows the outer one.
  Using the outer context inside `fn` sends the repo to the pool, outside the
  transaction, with no error.
- `InReadTx` is for reads that must agree with each other, such as a posting
  and its child rows. It runs `fn` in a read-only `REPEATABLE READ`
  transaction, so every statement sees one snapshot and `fn` cannot write. A
  plain transaction is not enough: the default level, `READ COMMITTED`, takes
  a new snapshot for each statement. It nests like `InTx`, so a call inside
  either returns `ErrNestedTx`. A transaction owns one connection and runs one
  statement at a time, so the reads inside it run one after another.
- If a statement fails and `fn` still returns nil, `InTx` returns
  `pgx.ErrTxCommitRollback`, and nothing is saved.
- A nested `InTx` on the same `DB` returns `ErrNestedTx`. Without the
  guard, the inner call would start a second transaction on a second
  connection: its commit is independent, and two connections per request can
  deadlock a small pool.
- Each module has its own `DB`. The context key is per instance, so one
  module's repos never join another module's transaction. A shared instance
  would let a called module's repos join the caller's transaction, fail with
  `ErrNestedTx` if the called module uses `InTx` itself, and poison the
  caller's transaction when one of its statements fails.
- `Begin` failing to connect returns an unavailable error through
  `pg.WrapError` (see `api/CLAUDE.md`), so a handler answers 503.

## Which context is used where
- `Begin(ctx)` and `Commit(ctx)` use the request context. `fn` gets a child of
  it that carries the transaction. A child shares its parent's deadline and
  cancellation, so `Commit` with either would behave the same.
- If the deadline ends during `COMMIT`, the outcome is unknown: the server
  may have committed. `InTx` returns the error, a handler maps it to 504, and
  idempotency is what makes the retry safe. pgx closes the connection when
  `Commit` fails, so no transaction stays open (read in pgx v5.13.0).
- Committing with a detached context was rejected: the commit could outlive
  the request, and the client would see a 504 for work that succeeds later.
- The rollback runs in a deferred call with a context that ignores
  cancellation (`context.WithoutCancel`) and a 5 second timeout. After a
  successful commit it does nothing, and it also runs on a panic.

## Insert conflicts
`JobPostingRepo.Create` is a plain `INSERT`. It detects a public ID collision
by the error: code 23505 and the constraint name `job_postings_public_id_key`.
A failed statement aborts the surrounding transaction in PostgreSQL, so a
retry cannot continue in it. Keep the retry loop outside `InTx`, so each
attempt is a new transaction. Where one transaction must survive a collision,
as in `idempotency.md`, use a savepoint around the insert, or
`ON CONFLICT (public_id) DO NOTHING` and check `RowsAffected`. The conflict
target names one constraint, so any other violation still raises an error.

## Cross-module calls
A call to another module inside `InTx` takes a second pool connection when
that module has its own `DB`. Under load many requests could each hold
one connection and wait for a second. Finish the transaction first, or use
events, and add that as a rule when a module first does this.

## Tests
`db_test.go` and `db_integration_test.go` in `platform/pg` cover
commit, rollback after an error, a panic, a canceled context and an ignored
failed statement, nested and repeated calls, a second `DB`, statements
outside `InTx` and an unreachable database. For `InReadTx` they show that a
commit by another connection stays invisible and that a write is refused. For
use case tests with a mock `TxProvider`, see `api/docs/testing.md`.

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

## Sources
- pgx v5.13.0 `tx.go` (`Commit` and `Rollback`), read from the module cache.
- Three Dots Labs on transactions in layered Go code, found through search
  and not read: https://threedots.tech/post/database-transactions-in-go/
- Go documentation on transactions, found through search and not read:
  https://go.dev/doc/database/execute-transactions
