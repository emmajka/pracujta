package jobs

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

// Handlers are the module's endpoints. cmd/server registers each one under
// its method and path.
type Handlers struct {
	CreateJobPosting http.HandlerFunc
}

func NewHandlers(pool *pgxpool.Pool, uuidGen *uuid.Generator, publicIDGen *publicid.Generator) Handlers {
	database := pg.NewDatabase(pool)
	jobPostingRepo := postgres.NewJobPostingRepo(database)
	createJobPosting := usecase.NewCreateJobPosting(database, jobPostingRepo, uuidGen, publicIDGen)
	handler := rest.NewHandler(createJobPosting)

	return Handlers{
		CreateJobPosting: handler.CreateJobPosting,
	}
}
