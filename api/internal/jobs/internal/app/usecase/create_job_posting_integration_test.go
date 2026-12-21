//go:build integration

package usecase_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
	portoutMocks "pracujta/internal/jobs/internal/port/out/mocks"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/pg/pgtest"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

type createJobPostingIntegrationTest struct {
	pool               *pgxpool.Pool
	employerClientMock *portoutMocks.EmployerClient

	target *usecase.CreateJobPosting

	command in.CreateJobPostingCommand
}

func newCreateJobPostingIntegrationSetup(
	t *testing.T,
	publicIDGen out.PublicIDGenerator,
) createJobPostingIntegrationTest {
	t.Helper()

	pool := pgtest.NewPool(t)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO jobs.locations (code, type) VALUES ('gn-1', 'city');
		INSERT INTO jobs.skills (code) VALUES ('go');
		INSERT INTO jobs.categories (code, parent_code) VALUES ('it', NULL), ('backend', 'it')`)
	require.NoError(t, err)

	employerClientMock := portoutMocks.NewEmployerClient(t)

	db := pg.NewDB(pool)

	return createJobPostingIntegrationTest{
		pool:               pool,
		employerClientMock: employerClientMock,

		target: usecase.NewCreateJobPosting(
			db,
			postgres.NewJobPostingRepo(db),
			postgres.NewJobPostingLocationRepo(db),
			postgres.NewJobPostingContractOptionRepo(db),
			postgres.NewJobPostingSkillRepo(db),
			postgres.NewJobPostingCategoryRepo(db),
			postgres.NewLocationRepo(db),
			postgres.NewSkillRepo(db),
			postgres.NewCategoryRepo(db),
			employerClientMock,
			uuid.NewGenerator(),
			publicIDGen,
		),

		command: in.CreateJobPostingCommand{
			Title:            "Go developer",
			EmployerPublicID: "cccccccccc",
			Description:      new("Build the backend."),
			Apply:            &domain.ApplyInput{Type: "link", Value: "https://example.com/jobs/1"},
			WorkTime:         new("full_time"),
			Seniority:        new("junior"),
			Locations:        []location.Input{{Code: "gn-1", WorkModel: "office"}},
			ContractOptions:  []domain.ContractOptionInput{{Type: "b2b"}},
			Skills:           []string{"go"},
			Categories:       []string{"backend"},
		},
	}
}

func TestCreateJobPosting_Integration_StoresEveryTableInOneCommit(t *testing.T) {
	t.Parallel()
	ts := newCreateJobPostingIntegrationSetup(t, publicid.NewGenerator())

	// Given
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("cccccccccc")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Once()

	// When
	actual, err := ts.target.Create(t.Context(), ts.command)

	// Then
	require.NoError(t, err)
	var publicID, employerID, status string
	var postings int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_postings").Scan(&postings))
	require.NoError(t, ts.pool.QueryRow(t.Context(),
		"SELECT public_id, employer_id::text, status FROM jobs.job_postings").Scan(&publicID, &employerID, &status))
	assert.Equal(t, 1, postings)
	assert.Equal(t, string(actual.PublicID), publicID)
	assert.Equal(t, "0190a000-0000-7000-8000-00000000e001", employerID)
	assert.Equal(t, "draft", status)
	childTables := []struct{ table, column, expected string }{
		{table: "jobs.job_posting_locations", column: "location_code", expected: "gn-1"},
		{table: "jobs.job_posting_contract_options", column: "contract_type", expected: "b2b"},
		{table: "jobs.job_posting_skills", column: "skill_code", expected: "go"},
		{table: "jobs.job_posting_categories", column: "category_code", expected: "backend"},
	}
	for _, child := range childTables {
		rows, err := ts.pool.Query(t.Context(),
			"SELECT p.public_id FROM "+child.table+" c JOIN jobs.job_postings p ON p.id = c.job_posting_id")
		require.NoError(t, err)
		owners, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)
		assert.Equal(t, []string{publicID}, owners, child.table)
		rows, err = ts.pool.Query(t.Context(), "SELECT "+child.column+" FROM "+child.table)
		require.NoError(t, err)
		values, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)
		assert.Equal(t, []string{child.expected}, values, child.table)
	}
}

func TestCreateJobPosting_Integration_StoresNothingWhenARepoFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		table string
	}{
		{name: "locations", table: "jobs.job_posting_locations"},
		{name: "contract options", table: "jobs.job_posting_contract_options"},
		{name: "skills", table: "jobs.job_posting_skills"},
		{name: "categories", table: "jobs.job_posting_categories"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newCreateJobPostingIntegrationSetup(t, publicid.NewGenerator())

			// Given
			ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("cccccccccc")).
				Return(domain.Employer{
					ID:       "0190a000-0000-7000-8000-00000000e001",
					PublicID: "cccccccccc",
					Name:     "Acme ł",
				}, nil).Once()
			// Only a constraint added here can fail a row that the domain accepts.
			_, err := ts.pool.Exec(t.Context(),
				"ALTER TABLE "+tt.table+" ADD CONSTRAINT refuse_every_row CHECK (false)")
			require.NoError(t, err)

			// When
			actual, err := ts.target.Create(t.Context(), ts.command)

			// Then
			var pgErr *pgconn.PgError
			require.ErrorAs(t, err, &pgErr)
			assert.Equal(t, "23514", pgErr.Code)
			assert.Equal(t, "refuse_every_row", pgErr.ConstraintName)
			assert.Nil(t, actual)
			allTables := []string{
				"jobs.job_postings",
				"jobs.job_posting_locations",
				"jobs.job_posting_contract_options",
				"jobs.job_posting_skills",
				"jobs.job_posting_categories",
			}
			for _, table := range allTables {
				var count int
				require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&count))
				assert.Zero(t, count, table)
			}
		})
	}
}

func TestCreateJobPosting_Integration_RetriesInANewTransactionWhenPublicIDIsTaken(t *testing.T) {
	t.Parallel()

	// Given
	publicIDGenMock := portoutMocks.NewPublicIDGenerator(t)
	publicIDGenMock.EXPECT().NewPublicID().Return("aaaaaaaaaa").Once()
	publicIDGenMock.EXPECT().NewPublicID().Return("bbbbbbbbbb").Once()
	ts := newCreateJobPostingIntegrationSetup(t, publicIDGenMock)
	ts.employerClientMock.EXPECT().GetByPublicID(mock.Anything, domain.EmployerPublicID("cccccccccc")).
		Return(domain.Employer{
			ID:       "0190a000-0000-7000-8000-00000000e001",
			PublicID: "cccccccccc",
			Name:     "Acme ł",
		}, nil).Once()
	_, err := ts.pool.Exec(t.Context(), "INSERT INTO jobs.job_postings (id, public_id, title, status, employer_id) "+
		"VALUES ('0190a000-0000-7000-8000-000000000001', 'aaaaaaaaaa', 'Seeded', "+
		"'draft', '0190a000-0000-7000-8000-00000000e001')")
	require.NoError(t, err)

	// When
	actual, err := ts.target.Create(t.Context(), ts.command)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.JobPostingPublicID("bbbbbbbbbb"), actual.PublicID)
	var postings int
	require.NoError(t, ts.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.job_postings").Scan(&postings))
	assert.Equal(t, 2, postings)
	childTables := []string{
		"jobs.job_posting_locations",
		"jobs.job_posting_contract_options",
		"jobs.job_posting_skills",
		"jobs.job_posting_categories",
	}
	for _, table := range childTables {
		rows, err := ts.pool.Query(t.Context(),
			"SELECT p.public_id FROM "+table+" c JOIN jobs.job_postings p ON p.id = c.job_posting_id")
		require.NoError(t, err)
		owners, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)
		assert.Equal(t, []string{"bbbbbbbbbb"}, owners, table)
	}
}
