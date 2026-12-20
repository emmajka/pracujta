//go:build integration

package employers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, "migrations"))
}

type employersTest struct {
	pool *pgxpool.Pool

	target employers.Handlers
}

func newEmployersTestSetup(t *testing.T) employersTest {
	t.Helper()

	pool := pgtest.NewPool(t)

	return employersTest{
		pool: pool,

		target: employers.NewHandlers(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()),
	}
}

func TestHandlers_RegisterEmployer_Returns201AndStoresEmployer(t *testing.T) {
	t.Parallel()
	ts := newEmployersTestSetup(t)

	// Given
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/employers",
		strings.NewReader(`{"name":"  Ł & Co "}`))
	recorder := httptest.NewRecorder()

	// When
	ts.target.RegisterEmployer(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
	var body struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, "Ł & Co", body.Name)
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM employers.employers").Scan(&count))
	require.Equal(t, 1, count)
	var publicID, name string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT public_id, name FROM employers.employers").Scan(&publicID, &name))
	assert.Equal(t, body.ID, publicID)
	assert.Equal(t, "Ł & Co", name)
}
