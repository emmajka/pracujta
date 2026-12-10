package errs

import "errors"

// ErrUnavailable means a dependency could not be reached, so nothing was
// changed and a retry is safe. A handler answers 503.
var ErrUnavailable = errors.New("dependency unavailable")

type unavailableError struct {
	reason string
	cause  error
}

// Unavailable wraps cause with ErrUnavailable. Only reason is printed, so it
// must be safe to log. The cause stays in the chain for errors.Is and As.
func Unavailable(reason string, cause error) error {
	return &unavailableError{reason: reason, cause: cause}
}

func (e *unavailableError) Error() string {
	if e.reason == "" {
		return ErrUnavailable.Error()
	}

	return ErrUnavailable.Error() + ": " + e.reason
}

func (e *unavailableError) Unwrap() []error {
	return []error{ErrUnavailable, e.cause}
}
