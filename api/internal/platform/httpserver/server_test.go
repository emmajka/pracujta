package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/httpserver"
)

func TestNew_RecoversFromAPanickingHandler(t *testing.T) {
	t.Parallel()

	// Given
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	srv := httpserver.New(":0", next)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// When
	srv.Handler.ServeHTTP(recorder, request)

	// Then
	assert.Equal(t, 500, recorder.Code)
}

func TestNew_GivesEachRequestATenSecondDeadline(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Given
		var actual time.Time
		var hasDeadline bool
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			actual, hasDeadline = r.Context().Deadline()
		})
		srv := httpserver.New(":0", next)
		expected := time.Now().Add(10 * time.Second)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		// When
		srv.Handler.ServeHTTP(httptest.NewRecorder(), request)

		// Then
		require.True(t, hasDeadline)
		assert.True(t, expected.Equal(actual), "deadline %v, expected %v", actual, expected)
	})
}

func TestNew_WriteTimeoutStaysAboveReadTimeoutPlusTheRequestDeadline(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Given
		var deadline time.Time
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { deadline, _ = r.Context().Deadline() })
		srv := httpserver.New(":0", next)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		// When
		srv.Handler.ServeHTTP(httptest.NewRecorder(), request)

		// Then
		requestDeadline := time.Until(deadline)
		assert.Greater(t, srv.WriteTimeout, srv.ReadTimeout+requestDeadline)
	})
}

func TestNew_SetsEveryTimeout(t *testing.T) {
	t.Parallel()

	// When
	actual := httpserver.New(":0", http.NotFoundHandler())

	// Then
	assert.Positive(t, actual.ReadHeaderTimeout, "ReadHeaderTimeout")
	assert.Positive(t, actual.ReadTimeout, "ReadTimeout")
	assert.Positive(t, actual.WriteTimeout, "WriteTimeout")
	assert.Positive(t, actual.IdleTimeout, "IdleTimeout")
}
