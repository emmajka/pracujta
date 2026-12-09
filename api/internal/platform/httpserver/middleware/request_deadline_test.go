package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/httpserver/middleware"
)

func TestRequestDeadline_SetsTheDeadlineOnTheRequestContext(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Given
		var actual time.Time
		var hasDeadline bool
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			actual, hasDeadline = r.Context().Deadline()
		})
		expected := time.Now().Add(5 * time.Second)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		// When
		middleware.RequestDeadline(5*time.Second)(next).ServeHTTP(httptest.NewRecorder(), request)

		// Then
		require.True(t, hasDeadline)
		assert.True(t, expected.Equal(actual), "deadline %v, expected %v", actual, expected)
	})
}

func TestRequestDeadline_EndsTheContextWithDeadlineExceeded(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Given
		var actual error
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
			actual = r.Context().Err()
		})
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		// When
		middleware.RequestDeadline(5*time.Second)(next).ServeHTTP(httptest.NewRecorder(), request)

		// Then
		require.ErrorIs(t, actual, context.DeadlineExceeded)
	})
}

func TestRequestDeadline_LeavesTheResponseToTheHandler(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Given
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		recorder := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

		// When
		middleware.RequestDeadline(5*time.Second)(next).ServeHTTP(recorder, request)

		// Then
		assert.Equal(t, 200, recorder.Code)
		assert.Empty(t, recorder.Body.String())
	})
}

func TestRequestDeadline_CancelsTheContextWhenTheHandlerReturns(t *testing.T) {
	t.Parallel()

	// Given
	var handlerCtx context.Context
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { handlerCtx = r.Context() })
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// When
	middleware.RequestDeadline(time.Hour)(next).ServeHTTP(httptest.NewRecorder(), request)

	// Then
	require.ErrorIs(t, handlerCtx.Err(), context.Canceled)
}

func TestRequestDeadline_PassesParentCancellationToTheHandler(t *testing.T) {
	t.Parallel()

	// Given
	var actual error
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { actual = r.Context().Err() })
	parent, cancel := context.WithCancel(t.Context())
	cancel()
	request := httptest.NewRequestWithContext(parent, http.MethodGet, "/", nil)

	// When
	middleware.RequestDeadline(time.Hour)(next).ServeHTTP(httptest.NewRecorder(), request)

	// Then
	require.ErrorIs(t, actual, context.Canceled)
}

func TestRequestDeadline_KeepsTheRequest(t *testing.T) {
	t.Parallel()

	// Given
	var actual *http.Request
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { actual = r })
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/jobs/1", nil)
	request.Header.Set("X-Test", "yes")

	// When
	middleware.RequestDeadline(time.Hour)(next).ServeHTTP(httptest.NewRecorder(), request)

	// Then
	require.NotNil(t, actual)
	assert.Equal(t, "PUT", actual.Method)
	assert.Equal(t, "/jobs/1", actual.URL.Path)
	assert.Equal(t, "yes", actual.Header.Get("X-Test"))
}
