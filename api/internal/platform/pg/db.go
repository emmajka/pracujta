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
// DB. That is a programming mistake.
var ErrNestedTx = errors.New("nested transaction")

// Executor runs statements on the pool or inside a transaction.
type Executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// txKey is not zero-sized, so every DB gets a distinct context key.
type txKey struct{ _ byte }

// DB runs statements and transactions. Build one per module: it ignores
// transactions that another DB put in the context.
type DB struct {
	pool *pgxpool.Pool
	key  *txKey
}

func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool, key: &txKey{}}
}

// Executor returns the transaction in ctx if there is one, otherwise the pool.
func (d *DB) Executor(ctx context.Context) Executor {
	if tx, ok := d.txFromCtx(ctx); ok {
		return tx
	}

	return d.pool
}

// InTx runs fn in a transaction. It commits when fn returns nil and rolls
// back when fn fails or panics. It returns ErrNestedTx inside a transaction.
func (d *DB) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return d.inTx(ctx, pgx.TxOptions{}, fn)
}

// InReadTx is InTx for reads that must agree with each other. It runs fn in a
// read-only REPEATABLE READ transaction, so every statement sees one snapshot.
func (d *DB) InReadTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return d.inTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

func (d *DB) inTx(ctx context.Context, options pgx.TxOptions, fn func(ctx context.Context) error) error {
	if _, ok := d.txFromCtx(ctx); ok {
		return ErrNestedTx
	}

	tx, err := d.pool.BeginTx(ctx, options)
	if err != nil {
		return WrapError(fmt.Errorf("begin transaction: %w", err))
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

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (d *DB) txToCtx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, d.key, tx)
}

func (d *DB) txFromCtx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(d.key).(pgx.Tx)

	return tx, ok
}
