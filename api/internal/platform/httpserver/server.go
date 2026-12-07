package httpserver

import (
	"net/http"
	"time"

	"pracujta/internal/platform/httpserver/middleware"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	requestTimeout    = 10 * time.Second
)

// writeTimeout starts after the headers are read, so it must stay above
// readTimeout plus requestTimeout.
const writeTimeout = 30 * time.Second

// idleTimeout is set on purpose: zero would fall back to readTimeout.
const idleTimeout = 120 * time.Second

// New builds the server and wraps h in the middleware that every route shares.
func New(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           middleware.PanicRecovery(middleware.RequestDeadline(requestTimeout)(h)),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}
