package domain

import "errors"

// ErrJobPostingNotFound means no posting has the public ID.
var ErrJobPostingNotFound = errors.New("job posting not found")

// ErrInvalidTransition means the posting's status does not allow the move.
var ErrInvalidTransition = errors.New("invalid status transition")

// ErrEmployerNotFound means no employer has the ID.
var ErrEmployerNotFound = errors.New("employer not found")
