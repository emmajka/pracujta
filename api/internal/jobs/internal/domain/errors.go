package domain

import "errors"

// ErrJobPostingNotFound means no posting has the public ID.
var ErrJobPostingNotFound = errors.New("job posting not found")

// ErrEmployerNotFound means no employer has the ID.
var ErrEmployerNotFound = errors.New("employer not found")
