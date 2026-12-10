package pg

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// unavailableError marks a failure to reach the database. Callers detect it
// by its Unavailable method, so they need no import of this package.
type unavailableError struct {
	err error
}

func (e *unavailableError) Error() string     { return e.err.Error() }
func (e *unavailableError) Unwrap() error     { return e.err }
func (e *unavailableError) Unavailable() bool { return true }

// uniqueViolation is the PostgreSQL error code for a broken unique constraint.
const uniqueViolation = "23505"

// IsUniqueViolation reports whether err says that the unique constraint with
// this name was broken. A violation of any other constraint, or any other
// error, gives false.
func IsUniqueViolation(err error, constraint string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)

	return ok && pgErr.Code == uniqueViolation && pgErr.ConstraintName == constraint
}

// WrapError marks err as unavailable when the database could not be reached,
// so nothing was changed. Any other error comes back as it is.
func WrapError(err error) error {
	if _, ok := errors.AsType[*pgconn.ConnectError](err); ok {
		return &unavailableError{err: err}
	}

	return err
}
