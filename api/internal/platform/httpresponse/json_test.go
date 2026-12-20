package httpresponse_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/platform/httpresponse"
)

func TestJSON_WritesStatusHeaderAndBody(t *testing.T) {
	t.Parallel()

	// Given
	rec := httptest.NewRecorder()
	body := map[string]string{"id": "abc"}

	// When
	httpresponse.JSON(t.Context(), rec, http.StatusCreated, body)

	// Then
	assert.Equal(t, 201, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"id":"abc"}`, rec.Body.String())
}

func TestJSON_KeepsStatusWhenBodyCannotBeEncoded(t *testing.T) {
	t.Parallel()

	// Given
	rec := httptest.NewRecorder()

	// When
	httpresponse.JSON(t.Context(), rec, http.StatusCreated, make(chan int))

	// Then
	assert.Equal(t, 201, rec.Code)
	assert.Empty(t, rec.Body.String())
}
