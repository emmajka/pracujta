package middleware

import (
	"context"
	"net/http"
	"time"
)

// RequestDeadline ends the request context after d. The handler decides how
// to answer, unlike chi's Timeout, which writes its own status afterwards.
func RequestDeadline(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
