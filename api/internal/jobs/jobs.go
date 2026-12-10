package jobs

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/port/out"
	"pracujta/internal/jobs/internal/app/usecase"
)

// Handlers are the module's endpoints. cmd/server registers each one under
// its method and path.
type Handlers struct {
	CreateJobPosting http.HandlerFunc
}

func NewHandlers(pool *pgxpool.Pool, uuidGen out.UUIDGenerator, publicIDGen out.PublicIDGenerator) Handlers {
	jobPostingRepo := postgres.NewJobPostingRepo(pool)
	createJobPosting := usecase.NewCreateJobPosting(jobPostingRepo, uuidGen, publicIDGen)
	handler := rest.NewHandler(createJobPosting)

	return Handlers{
		CreateJobPosting: handler.CreateJobPosting,
	}
}
