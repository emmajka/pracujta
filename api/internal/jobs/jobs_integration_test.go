//go:build integration

package jobs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/employers"
	"pracujta/internal/jobs"
	"pracujta/internal/jobs/internal/port/out"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

func TestMain(m *testing.M) {
	os.Exit(pgtest.Run(m, "migrations", "../employers/migrations"))
}

type jobsTest struct {
	pool *pgxpool.Pool

	target jobs.Module
}

func newJobsTestSetup(t *testing.T, publicIDGen out.PublicIDGenerator) jobsTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	bridge := employers.NewModule(pg.NewDB(pool), uuid.NewGenerator(), publicid.NewGenerator()).Bridge

	return jobsTest{
		pool: pool,

		target: jobs.NewModule(pg.NewDB(pool), jobs.NewEmployerClient(bridge), uuid.NewGenerator(), publicIDGen),
	}
}

func jobsStoreEmployer(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(t.Context(), "INSERT INTO employers.employers (id, public_id, name) "+
		"VALUES ('0190a000-0000-7000-8000-00000000e001', 'cccccccccc', 'Acme ł')")
	require.NoError(t, err)
}

func jobsCreateRequest(ctx context.Context, body string) *http.Request {
	return httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/jobs", strings.NewReader(body))
}

func jobsCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_postings").Scan(&count))

	return count
}

func TestModule_CreateJobPosting_Returns201AndStoresPosting(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc"}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
	var body struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, "Go developer", body.Title)
	assert.Equal(t, "draft", body.Status)
	require.Equal(t, 1, jobsCount(t, ts.pool))
	var id, publicID, title, status string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT id::text, public_id, title, status FROM jobs.job_postings").Scan(&id, &publicID, &title, &status))
	assert.Equal(t, body.ID, publicID)
	assert.Equal(t, "Go developer", title)
	assert.Equal(t, "draft", status)
	assert.NotContains(t, recorder.Body.String(), id)
}

func TestModule_CreateJobPosting_Returns201AndStoresScalarFields(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","employerId":"cccccccccc",`+
		`"description":"First line\nł","apply":{"type":"email","value":"jobs@example.com"},"workTime":"full_time",`+
		`"seniority":"lead"}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	var description, applyType, applyValue, workTime, seniority string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT description, apply_type, apply_value, work_time, seniority FROM jobs.job_postings").
		Scan(&description, &applyType, &applyValue, &workTime, &seniority))
	assert.Equal(t, "First line\nł", description)
	assert.Equal(t, "email", applyType)
	assert.Equal(t, "jobs@example.com", applyValue)
	assert.Equal(t, "full_time", workTime)
	assert.Equal(t, "lead", seniority)
}

func TestModule_CreateJobPosting_Returns422AndStoresNothingWhenTitleIsEmpty(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	request := jobsCreateRequest(t.Context(), `{"title":"","employerId":"cccccccccc"}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"title","code":"required"}]}`, recorder.Body.String())
	assert.Zero(t, jobsCount(t, ts.pool))
}

func TestModule_CreateJobPosting_RetriesWhenPublicIDIsTaken(t *testing.T) {
	t.Parallel()

	// Given
	publicIDGenMock := portoutMocks.NewPublicIDGenerator(t)
	publicIDGenMock.EXPECT().NewPublicID().Return("aaaaaaaaaa").Once()
	publicIDGenMock.EXPECT().NewPublicID().Return("bbbbbbbbbb").Once()
	ts := newJobsTestSetup(t, publicIDGenMock)
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000001', 'aaaaaaaaaa', 'Seeded', "+
		"'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc"}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	assert.JSONEq(t, `{"id":"bbbbbbbbbb","title":"Go developer","status":"draft"}`, recorder.Body.String())
	assert.Equal(t, 2, jobsCount(t, ts.pool))
	var title string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT title FROM jobs.job_postings WHERE public_id = 'bbbbbbbbbb'").Scan(&title))
	assert.Equal(t, "Go developer", title)
}

func TestModule_CreateJobPosting_StoresNothingWhenRequestContextIsCanceled(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	request := jobsCreateRequest(ctx, `{"title":"Go developer","employerId":"cccccccccc"}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Empty(t, recorder.Body.String())
	assert.Zero(t, jobsCount(t, ts.pool))
}

func TestModule_CreateJobPosting_Returns201AndStoresLocations(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) "+
		"VALUES ('gn-9002', 'city'), ('PL', 'country')")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","locations":[`+
		`{"code":"gn-9002","workModel":"office","streetAddress":"ł Street 1"},`+
		`{"code":"gn-9002","workModel":"hybrid",`+
		`"hybridAttendance":{"minDays":1,"maxDays":2,"period":"week"}},`+
		`{"code":"PL","workModel":"remote"}]}`)
	recorder := httptest.NewRecorder()
	type row struct {
		Position      int
		Code          string
		WorkModel     string
		StreetAddress *string
		MinDays       *int
		MaxDays       *int
		Period        *string
	}
	expected := []row{
		{0, "gn-9002", "office", new("ł Street 1"), nil, nil, nil},
		{1, "gn-9002", "hybrid", nil, new(1), new(2), new("week")},
		{2, "PL", "remote", nil, nil, nil, nil},
	}

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	rows, err := ts.pool.Query(t.Context(), `SELECT position, location_code, work_model, street_address,
		hybrid_min_days, hybrid_max_days, hybrid_period
		FROM jobs.job_posting_locations ORDER BY position`)
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestModule_CreateJobPosting_StoresNothingWhenALocationFails(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) "+
		"VALUES ('PL', 'country'), ('RO', 'country')")
	require.NoError(t, err)
	// Only a constraint added here can fail a row that the domain accepts.
	_, err = ts.pool.Exec(t.Context(), "ALTER TABLE jobs.job_posting_locations "+
		"ADD CONSTRAINT refuse_second_row CHECK (position < 1)")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","locations":[`+
		`{"code":"PL","workModel":"remote"},{"code":"RO","workModel":"remote"}]}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 500, recorder.Code)
	assert.Zero(t, jobsCount(t, ts.pool))
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_locations").Scan(&count))
	assert.Zero(t, count)
}

func TestModule_CreateJobPosting_Returns201AndStoresContractOptions(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","contractOptions":[`+
		`{"type":"employment","pay":{"min":"20000.50","max":"25000","currency":"PLN","period":"month","basis":"gross"}},`+
		`{"type":"b2b"}]}`)
	recorder := httptest.NewRecorder()
	type row struct {
		Position     int
		ContractType string
		PayMin       *int64
		PayMax       *int64
		PayCurrency  *string
		PayPeriod    *string
		PayBasis     *string
	}
	expected := []row{
		{0, "employment", new(int64(2000050)), new(int64(2500000)), new("PLN"), new("month"), new("gross")},
		{1, "b2b", nil, nil, nil, nil, nil},
	}

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	rows, err := ts.pool.Query(t.Context(), `SELECT position, contract_type,
		pay_min, pay_max, pay_currency, pay_period, pay_basis
		FROM jobs.job_posting_contract_options ORDER BY position`)
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestModule_CreateJobPosting_StoresNothingWhenAnOptionFails(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) VALUES ('PL', 'country')")
	require.NoError(t, err)
	// Only a constraint added here can fail a row that the domain accepts.
	_, err = ts.pool.Exec(t.Context(), "ALTER TABLE jobs.job_posting_contract_options "+
		"ADD CONSTRAINT refuse_second_row CHECK (position < 1)")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc",`+
		`"locations":[{"code":"PL","workModel":"remote"}],`+
		`"contractOptions":[{"type":"b2b"},{"type":"employment"}]}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 500, recorder.Code)
	assert.Zero(t, jobsCount(t, ts.pool))
	for _, table := range []string{"jobs.job_posting_locations", "jobs.job_posting_contract_options"} {
		var count int
		require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&count))
		assert.Zero(t, count, table)
	}
}

func TestModule_CreateJobPosting_Returns201AndStoresSkills(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('go'), ('java'), ('k8s')")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","skills":["java","go"]}`)
	recorder := httptest.NewRecorder()
	expected := []string{"java", "go"}

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	rows, err := ts.pool.Query(t.Context(), "SELECT skill_code FROM jobs.job_posting_skills ORDER BY position")
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestModule_CreateJobPosting_StoresNothingWhenASkillFails(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('go'), ('java')")
	require.NoError(t, err)
	// Only a constraint added here can fail a row that the domain accepts.
	_, err = ts.pool.Exec(t.Context(), "ALTER TABLE jobs.job_posting_skills "+
		"ADD CONSTRAINT refuse_second_row CHECK (position < 1)")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","skills":["go","java"]}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 500, recorder.Code)
	assert.Zero(t, jobsCount(t, ts.pool))
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_skills").Scan(&count))
	assert.Zero(t, count)
}

func TestModule_CreateJobPosting_Returns201AndStoresCategory(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES "+
		"('it', NULL), ('backend', 'it'), ('frontend', 'it')")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","categories":["backend"]}`)
	recorder := httptest.NewRecorder()
	expected := []string{"backend"}

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	rows, err := ts.pool.Query(t.Context(), "SELECT category_code FROM jobs.job_posting_categories ORDER BY position")
	require.NoError(t, err)
	actual, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestModule_CreateJobPosting_Returns422AndStoresNothingWhenACategoryIsNotALeaf(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES "+
		"('it', NULL), ('backend', 'it')")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","categories":["it"]}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"categories[0]","code":"not_allowed"}]}`, recorder.Body.String())
	assert.Zero(t, jobsCount(t, ts.pool))
}

func TestModule_CreateJobPosting_StoresNothingWhenACategoryFails(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES "+
		"('it', NULL), ('backend', 'it')")
	require.NoError(t, err)
	// Only a constraint added here can fail a row that the domain accepts.
	_, err = ts.pool.Exec(t.Context(), "ALTER TABLE jobs.job_posting_categories "+
		"ADD CONSTRAINT refuse_every_row CHECK (position < 0)")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","categories":["backend"]}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 500, recorder.Code)
	assert.Zero(t, jobsCount(t, ts.pool))
	var count int
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM jobs.job_posting_categories").Scan(&count))
	assert.Zero(t, count)
}

func TestModule_CreateJobPosting_Returns422AndStoresNothingWhenASkillIsUnknown(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('go')")
	require.NoError(t, err)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"cccccccccc","skills":["go","nope"]}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"skills[1]","code":"unknown_value"}]}`, recorder.Body.String())
	assert.Zero(t, jobsCount(t, ts.pool))
}

func TestModule_GetJobPosting_ReturnsWhatCreateStored(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) "+
		"VALUES ('gn-9002', 'city'), ('PL', 'country')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('go'), ('java')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES "+
		"('it', NULL), ('backend', 'it')")
	require.NoError(t, err)
	const requestBody = `{
		"title": "Go developer",
		"description": "First line\nł",
		"apply": {"type": "email", "value": "jobs@example.com"},
		"workTime": "full_time",
		"seniority": "lead",
		"locations": [
			{"code": "gn-9002", "workModel": "office", "streetAddress": "ł Street 1", "hybridAttendance": null},
			{
				"code": "gn-9002",
				"workModel": "hybrid",
				"streetAddress": null,
				"hybridAttendance": {"minDays": 1, "maxDays": 2, "period": "week"}
			},
			{"code": "PL", "workModel": "remote", "streetAddress": null, "hybridAttendance": null}
		],
		"contractOptions": [
			{
				"type": "employment",
				"pay": {"min": "20000.50", "max": "25000.00", "currency": "PLN", "period": "month", "basis": "gross"}
			},
			{"type": "b2b", "pay": null}
		],
		"skills": ["java", "go"],
		"categories": ["backend"]
	}`
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		strings.Replace(requestBody, `{`, `{"employerId": "cccccccccc",`, 1)))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/"+createdBody.ID, nil)
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()
	expected := strings.Replace(requestBody, `{`, `{"id": "`+createdBody.ID+`", "status": "draft", "rev": 1, "rejection": null,`+
		`"employer": {"id": "cccccccccc", "name": "Acme ł"},`, 1)

	// When
	ts.target.GetJobPosting(recorder, request)

	// Then
	require.Equal(t, 200, recorder.Code)
	assert.JSONEq(t, expected, recorder.Body.String())
}

func TestModule_GetJobPosting_Returns404ForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/abcdefghjk", nil)
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	ts.target.GetJobPosting(recorder, request)

	// Then
	assert.Equal(t, 404, recorder.Code)
}

func TestJobs_CreateWithEmployerOverHTTP(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":" cccccccccc "}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	require.Equal(t, 201, recorder.Code)
	require.Equal(t, 1, jobsCount(t, ts.pool))
	var employerID string
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT employer_id::text FROM jobs.job_postings").Scan(&employerID))
	assert.Equal(t, "0190a000-0000-7000-8000-00000000e001", employerID)
	assert.NotContains(t, recorder.Body.String(), employerID)
}

func TestJobs_CreateWithUnknownEmployerOverHTTP(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	request := jobsCreateRequest(t.Context(), `{"title":"Go developer","employerId":"zzzzzzzzzz"}`)
	recorder := httptest.NewRecorder()

	// When
	ts.target.CreateJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"employerId","code":"unknown_value"}]}`, recorder.Body.String())
	assert.Zero(t, jobsCount(t, ts.pool))
}

func TestJobs_ReadWithEmployerOverHTTP(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/"+createdBody.ID, nil)
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.GetJobPosting(recorder, request)

	// Then
	require.Equal(t, 200, recorder.Code)
	var body struct {
		Employer map[string]string `json:"employer"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, map[string]string{"id": "cccccccccc", "name": "Acme ł"}, body.Employer)
	assert.NotContains(t, recorder.Body.String(), "0190a000-0000-7000-8000-00000000e001")
}

func jobsSubmitRequest(ctx context.Context, id string) *http.Request {
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/jobs/"+id+"/submit", nil)
	request.SetPathValue("id", id)

	return request
}

func TestModule_SubmitJobPosting_Returns200AndStoresPendingReview(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.locations (code, type) VALUES ('gn-1', 'city')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.skills (code) VALUES ('go')")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), "INSERT INTO jobs.categories (code, parent_code) VALUES "+
		"('it', NULL), ('backend', 'it')")
	require.NoError(t, err)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(), `{
		"title": "Go developer",
		"employerId": "cccccccccc",
		"description": "Build the backend.",
		"apply": {"type": "link", "value": "https://example.com/jobs/1"},
		"workTime": "full_time",
		"seniority": "junior",
		"locations": [{"code": "gn-1", "workModel": "office"}],
		"contractOptions": [{"type": "b2b"}],
		"skills": ["go"],
		"categories": ["backend"]
	}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	recorder := httptest.NewRecorder()

	// When
	ts.target.SubmitJobPosting(recorder, jobsSubmitRequest(t.Context(), createdBody.ID))

	// Then
	assert.Equal(t, 200, recorder.Code)
	assert.JSONEq(t, `{"status":"pending_review"}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "pending_review", status)
	assert.Equal(t, 1, logRows)
}

func TestModule_SubmitJobPosting_Returns422AndKeepsTheDraftWhenFieldsAreMissing(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title": "Go developer", "employerId": "cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	recorder := httptest.NewRecorder()

	// When
	ts.target.SubmitJobPosting(recorder, jobsSubmitRequest(t.Context(), createdBody.ID))

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[
		{"field":"description","code":"required"},
		{"field":"apply","code":"required"},
		{"field":"workTime","code":"required"},
		{"field":"seniority","code":"required"},
		{"field":"locations","code":"required"},
		{"field":"contractOptions","code":"required"},
		{"field":"skills","code":"required"},
		{"field":"categories","code":"required"}
	]}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "draft", status)
	assert.Zero(t, logRows)
}

func TestModule_SubmitJobPosting_Returns404ForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	recorder := httptest.NewRecorder()

	// When
	ts.target.SubmitJobPosting(recorder, jobsSubmitRequest(t.Context(), "abcdefghjk"))

	// Then
	assert.Equal(t, 404, recorder.Code)
}

func TestModule_GetJobPosting_ReturnsRevAndRejectionOfTheLatestLogRow(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET rev = 3")
	require.NoError(t, err)
	_, err = ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_log
		(job_posting_id, kind, from_status, to_status, reason, rev)
		SELECT id, 'rejected', 'pending_review', 'draft', 'Too vague.', rev FROM jobs.job_postings`)
	require.NoError(t, err)
	read := func() map[string]json.RawMessage {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/"+createdBody.ID, nil)
		request.SetPathValue("id", createdBody.ID)
		recorder := httptest.NewRecorder()
		ts.target.GetJobPosting(recorder, request)
		require.Equal(t, 200, recorder.Code)
		var body map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

		return body
	}

	// When
	withRejection := read()
	_, err = ts.pool.Exec(t.Context(), `INSERT INTO jobs.job_posting_log
		(job_posting_id, kind, from_status, to_status, rev)
		SELECT id, 'submitted', 'draft', 'pending_review', rev FROM jobs.job_postings`)
	require.NoError(t, err)
	afterSubmit := read()

	// Then
	assert.JSONEq(t, `3`, string(withRejection["rev"]))
	var rejection struct {
		Reason     string `json:"reason"`
		RejectedAt string `json:"rejectedAt"`
	}
	require.NoError(t, json.Unmarshal(withRejection["rejection"], &rejection))
	assert.Equal(t, "Too vague.", rejection.Reason)
	assert.NotEmpty(t, rejection.RejectedAt)
	assert.JSONEq(t, `null`, string(afterSubmit["rejection"]))
}

func TestModule_ApproveJobPosting_Returns200AndStoresApproved(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET status = 'pending_review'")
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/api/v1/jobs/"+createdBody.ID+"/approve", strings.NewReader(`{"rev":1}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.ApproveJobPosting(recorder, request)

	// Then
	assert.Equal(t, 200, recorder.Code)
	assert.JSONEq(t, `{"status":"approved"}`, recorder.Body.String())
	var status, kind string
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT kind FROM jobs.job_posting_log").Scan(&kind))
	assert.Equal(t, "approved", status)
	assert.Equal(t, "approved", kind)
}

func TestModule_RejectJobPosting_Returns200AndTheReadShowsTheRejection(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET status = 'pending_review'")
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/"+createdBody.ID+"/reject",
		strings.NewReader(`{"rev":1,"reason":"Pay is missing."}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()
	read := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/jobs/"+createdBody.ID, nil)
	read.SetPathValue("id", createdBody.ID)
	readRecorder := httptest.NewRecorder()

	// When
	ts.target.RejectJobPosting(recorder, request)
	ts.target.GetJobPosting(readRecorder, read)

	// Then
	assert.Equal(t, 200, recorder.Code)
	assert.JSONEq(t, `{"status":"draft"}`, recorder.Body.String())
	require.Equal(t, 200, readRecorder.Code)
	var body struct {
		Status    string `json:"status"`
		Rev       int    `json:"rev"`
		Rejection struct {
			Reason string `json:"reason"`
		} `json:"rejection"`
	}
	require.NoError(t, json.Unmarshal(readRecorder.Body.Bytes(), &body))
	assert.Equal(t, "draft", body.Status)
	assert.Equal(t, 1, body.Rev)
	assert.Equal(t, "Pay is missing.", body.Rejection.Reason)
}

func TestModule_ApproveJobPosting_Returns409AndStoresNothingWhenRevisionIsStale(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET status = 'pending_review'")
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/api/v1/jobs/"+createdBody.ID+"/approve", strings.NewReader(`{"rev":2}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.ApproveJobPosting(recorder, request)

	// Then
	assert.Equal(t, 409, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"stale_revision"}]}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "pending_review", status)
	assert.Zero(t, logRows)
}

func TestModule_ApproveJobPosting_Returns409AndStoresNothingForADraft(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/api/v1/jobs/"+createdBody.ID+"/approve", strings.NewReader(`{"rev":1}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.ApproveJobPosting(recorder, request)

	// Then
	assert.Equal(t, 409, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"invalid_status"}]}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "draft", status)
	assert.Zero(t, logRows)
}

func TestModule_RejectJobPosting_Returns409AndStoresNothingForAnApprovedPosting(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET status = 'approved'")
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/"+createdBody.ID+"/reject",
		strings.NewReader(`{"rev":1,"reason":"Pay is missing."}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.RejectJobPosting(recorder, request)

	// Then
	assert.Equal(t, 409, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"invalid_status"}]}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "approved", status)
	assert.Zero(t, logRows)
}

func TestModule_ApproveJobPosting_Returns404ForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/approve",
		strings.NewReader(`{"rev":1}`))
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	ts.target.ApproveJobPosting(recorder, request)

	// Then
	assert.Equal(t, 404, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"not_found"}]}`, recorder.Body.String())
}

func TestModule_RejectJobPosting_Returns404ForUnknownID(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/jobs/abcdefghjk/reject",
		strings.NewReader(`{"rev":1,"reason":"Pay is missing."}`))
	request.SetPathValue("id", "abcdefghjk")
	recorder := httptest.NewRecorder()

	// When
	ts.target.RejectJobPosting(recorder, request)

	// Then
	assert.Equal(t, 404, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"not_found"}]}`, recorder.Body.String())
}

func TestModule_ApproveJobPosting_Returns422AndStoresNothingWhenRevIsMissing(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET status = 'pending_review'")
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/api/v1/jobs/"+createdBody.ID+"/approve", strings.NewReader(`{}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.ApproveJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"rev","code":"required"}]}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "pending_review", status)
	assert.Zero(t, logRows)
}

func TestModule_RejectJobPosting_Returns422AndStoresNothingWhenReasonIsMissing(t *testing.T) {
	t.Parallel()
	ts := newJobsTestSetup(t, publicid.NewGenerator())

	// Given
	jobsStoreEmployer(t, ts.pool)
	created := httptest.NewRecorder()
	ts.target.CreateJobPosting(created, jobsCreateRequest(t.Context(),
		`{"title":"Go developer","employerId":"cccccccccc"}`))
	require.Equal(t, 201, created.Code)
	var createdBody struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	_, err := ts.pool.Exec(t.Context(), "UPDATE jobs.job_postings SET status = 'pending_review'")
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/api/v1/jobs/"+createdBody.ID+"/reject", strings.NewReader(`{"rev":1}`))
	request.SetPathValue("id", createdBody.ID)
	recorder := httptest.NewRecorder()

	// When
	ts.target.RejectJobPosting(recorder, request)

	// Then
	assert.Equal(t, 422, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"field":"reason","code":"required"}]}`, recorder.Body.String())
	var status string
	var logRows int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT status FROM jobs.job_postings").Scan(&status))
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_posting_log").Scan(&logRows))
	assert.Equal(t, "pending_review", status)
	assert.Zero(t, logRows)
}
