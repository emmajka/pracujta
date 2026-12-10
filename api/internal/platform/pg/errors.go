package pg

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"pracujta/internal/platform/errs"
)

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
	if connErr, ok := errors.AsType[*pgconn.ConnectError](err); ok {
		// The reason leaves out the database user and name that connErr prints.
		return errs.Unavailable(connErr.Unwrap().Error(), err)
	}

	return err
}
