package middleware_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/httpserver/middleware"
)

func TestPanicRecovery_PassesTheResponseThrough(t *testing.T) {
	t.Parallel()

	// Given
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Test", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/jobs", nil)

	// When
	middleware.PanicRecovery(next).ServeHTTP(recorder, request)

	// Then
	assert.Equal(t, 201, recorder.Code)
	assert.Equal(t, "yes", recorder.Header().Get("X-Test"))
	assert.Equal(t, "created", recorder.Body.String())
}

func TestPanicRecovery_AnswersInternalErrorWhenTheHandlerPanicsBeforeWriting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value any
	}{
		{name: "error value", value: fmt.Errorf("secret detail")},
		{name: "string value", value: "secret detail"},
		{name: "value that is not an error", value: 42},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(tt.value) })
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

			// When
			middleware.PanicRecovery(next).ServeHTTP(recorder, request)

			// Then
			assert.Equal(t, 500, recorder.Code)
			assert.NotContains(t, recorder.Body.String(), "secret detail")
		})
	}
}

func TestPanicRecovery_AnswersInternalErrorAsJSON(t *testing.T) {
	t.Parallel()

	// Given
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// When
	middleware.PanicRecovery(next).ServeHTTP(recorder, request)

	// Then
	assert.Equal(t, 500, recorder.Code)
	assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"errors":[{"code":"internal_error"}]}`, recorder.Body.String())
}

func TestPanicRecovery_AbortsTheConnectionWhenTheResponseHasStarted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		write func(w http.ResponseWriter)
	}{
		{name: "after a body write", write: func(w http.ResponseWriter) { _, _ = w.Write([]byte("partial")) }},
		{name: "after a status", write: func(w http.ResponseWriter) { w.WriteHeader(http.StatusAccepted) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				tt.write(w)
				panic("boom")
			})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

			// When
			recovered := servePanicking(middleware.PanicRecovery(next), recorder, request)

			// Then
			assert.Equal(t, http.ErrAbortHandler, recovered)
			assert.NotEqual(t, 500, recorder.Code)
		})
	}
}

func TestPanicRecovery_PassesAbortHandlerThrough(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value error
	}{
		{name: "direct", value: http.ErrAbortHandler},
		{name: "wrapped", value: fmt.Errorf("client gone: %w", http.ErrAbortHandler)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(tt.value) })
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

			// When
			recovered := servePanicking(middleware.PanicRecovery(next), recorder, request)

			// Then
			err, ok := recovered.(error)
			require.True(t, ok)
			require.ErrorIs(t, err, http.ErrAbortHandler)
			assert.Empty(t, recorder.Body.String())
			assert.NotEqual(t, 500, recorder.Code)
		})
	}
}

func TestPanicRecovery_KeepsTheResponseControllerWorking(t *testing.T) {
	t.Parallel()

	// Given
	var flushErr error
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		flushErr = http.NewResponseController(w).Flush()
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// When
	middleware.PanicRecovery(next).ServeHTTP(recorder, request)

	// Then
	require.NoError(t, flushErr)
	assert.True(t, recorder.Flushed)
}

// servePanicking returns what the handler panicked with, or nil.
func servePanicking(h http.Handler, w http.ResponseWriter, r *http.Request) (recovered any) {
	defer func() { recovered = recover() }()

	h.ServeHTTP(w, r)

	return nil
}
