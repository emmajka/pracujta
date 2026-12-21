package jobs_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/jobs"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

func TestModule_CreateJobPosting_Returns503WhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs",
		strings.NewReader(`{"title":"Go developer","employerId":"aaaaaaaaaa"}`))
	recorder := httptest.NewRecorder()

	// When
	target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 503, recorder.Code)
}

func TestModule_GetJobPosting_Returns503WhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/abcdefghjk", nil)
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	target.GetJobPosting(recorder, request)

	// Then
	assert.Equal(t, 503, recorder.Code)
}

func TestModule_SubmitJobPosting_Returns503WhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/submit", nil)
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	target.SubmitJobPosting(recorder, request)

	// Then
	assert.Equal(t, 503, recorder.Code)
}

func TestModule_ApproveJobPosting_Returns503WhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/approve",
		strings.NewReader(`{"rev":1}`))
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	target.ApproveJobPosting(recorder, request)

	// Then
	assert.Equal(t, 503, recorder.Code)
}

func TestModule_RejectJobPosting_Returns503WhenDatabaseIsDown(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/reject",
		strings.NewReader(`{"rev":1,"reason":"Pay is missing."}`))
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	target.RejectJobPosting(recorder, request)

	// Then
	assert.Equal(t, 503, recorder.Code)
}

func TestModule_CreateJobPosting_Returns422ForBadPay(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs", strings.NewReader(
		`{"title":"Go developer","contractOptions":[{"type":"b2b",`+
			`"pay":{"min":"0","max":"100","currency":"PLN","period":"month","basis":"net"}}]}`))
	recorder := httptest.NewRecorder()

	// When
	target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"employerId","code":"required"},`+
		`{"field":"contractOptions[0].pay.min","code":"out_of_range"}]}`, recorder.Body.String())
}

func TestModule_CreateJobPosting_Returns422ForInvalidUTF8(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicid.NewGenerator())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs",
		strings.NewReader("{\"title\":\"a\xffb\"}"))
	recorder := httptest.NewRecorder()

	// When
	target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"title","code":"invalid_characters"},`+
		`{"field":"employerId","code":"required"}]}`, recorder.Body.String())
}

func TestNewEmployerClient_ReadsThroughTheBridge(t *testing.T) {
	t.Parallel()

	// Given
	pool, err := pgxpool.New(t.Context(), "postgres://user@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge
	target := jobs.NewEmployerClient(bridge)

	// When
	_, actual := target.GetByPublicID(t.Context(), "aaaaaaaaaa")

	// Then
	require.ErrorIs(t, actual, errs.ErrUnavailable)
}
