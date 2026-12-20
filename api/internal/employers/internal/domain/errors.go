package domain

import "errors"

// ErrEmployerNotFound means no employer has the ID.
var ErrEmployerNotFound = errors.New("employer not found")
