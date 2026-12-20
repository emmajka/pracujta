package employers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

func TestHandlers_RegisterEmployer_Returns503WhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := employers.NewHandlers(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/employers",
		strings.NewReader(`{"name":"Acme"}`))
	recorder := httptest.NewRecorder()

	// When
	target.RegisterEmployer(recorder, request)

	// Then
	assert.Equal(t, 503, recorder.Code)
}

func TestHandlers_RegisterEmployer_Returns422ForInvalidUTF8(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	target := employers.NewHandlers(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/employers",
		strings.NewReader("{\"name\":\"Acme\xffCorp\"}"))
	recorder := httptest.NewRecorder()

	// When
	target.RegisterEmployer(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"name","code":"invalid_characters"}]}`, recorder.Body.String())
}
