package pg

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const rollbackTimeout = 5 * time.Second

// ErrNestedTx is returned when InTx runs inside a transaction of the same
// Database. That is a programming mistake.
var ErrNestedTx = errors.New("nested transaction")

// Executor runs statements on the pool or inside a transaction.
type Executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// unavailableError marks a failure to reach the database. Callers detect it
// by its Unavailable method, so they need no import of this package.
type unavailableError struct {
	err error
}

func (e *unavailableError) Error() string     { return e.err.Error() }
func (e *unavailableError) Unwrap() error     { return e.err }
func (e *unavailableError) Unavailable() bool { return true }

// txKey is not zero-sized, so every Database gets a distinct context key.
type txKey struct{ _ byte }

// Database runs statements and transactions. Build one per module: it ignores
// transactions that another Database put in the context.
type Database struct {
	pool *pgxpool.Pool
	key  *txKey
}

func NewDatabase(pool *pgxpool.Pool) *Database {
	return &Database{pool: pool, key: &txKey{}}
}

// Executor returns the transaction in ctx if there is one, otherwise the pool.
func (d *Database) Executor(ctx context.Context) Executor {
	if tx, ok := d.txFromCtx(ctx); ok {
		return tx
	}

	return d.pool
}

// InTx runs fn in a transaction. It commits when fn returns nil and rolls
// back when fn fails or panics. It returns ErrNestedTx inside a transaction.
func (d *Database) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := d.txFromCtx(ctx); ok {
		return ErrNestedTx
	}

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		err = fmt.Errorf("begin transaction: %w", err)
		if _, ok := errors.AsType[*pgconn.ConnectError](err); ok {
			return &unavailableError{err: err}
		}

		return err
	}

	defer func() {
		// The request may be cancelled already, but the rollback must still run.
		rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
		defer cancel()

		// After a successful commit this does nothing.
		_ = tx.Rollback(rollbackCtx)
	}()

	if err := fn(d.txToCtx(ctx, tx)); err != nil {
		return err
	}

	// FIXME: is correct ctx used?
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (d *Database) txToCtx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, d.key, tx)
}

func (d *Database) txFromCtx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(d.key).(pgx.Tx)

	return tx, ok
}
