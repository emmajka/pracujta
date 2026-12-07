// Package jobs manages job postings.
package jobs

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/usecase"
)

// Routes returns the module's HTTP routes, to be mounted at /jobs.
func Routes(pool *pgxpool.Pool) http.Handler {
	repo := postgres.NewJobPostingRepo(pool)
	create := usecase.NewCreateJobPosting(repo)

	return rest.Routes(create)
}
